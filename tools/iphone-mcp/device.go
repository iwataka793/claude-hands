package main

// iPhone とのつながりを 1 か所で持つ（トンネル・ログ・WebDriverAgent）。
// 一度つないだら切らずに持ち続け、スイッチがオフになったら全部切る。

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	ios "github.com/danielpaulus/go-ios/ios"
	"github.com/danielpaulus/go-ios/ios/forward"
	"github.com/danielpaulus/go-ios/ios/installationproxy"
	"github.com/danielpaulus/go-ios/ios/instruments"
	"github.com/danielpaulus/go-ios/ios/syslog"
	"github.com/danielpaulus/go-ios/ios/testmanagerd"
	"github.com/danielpaulus/go-ios/ios/tunnel"
)

const (
	wdaPort        = 8100
	tunnelBasePort = 60205 // go-ios のコマンド（既定 60105）とぶつからないように
	// holdPort は「いま iPhone を使っているのは自分」という札。Claude デスクトップがこのサーバーを
	// 2 つ同時に動かすことがあるので、つなぐのは札を取れた 1 つだけにする（PC の中だけで開く）。
	holdPort = 60204
	logKeep  = 30000 // ログを何行まで覚えておくか
)

type logLine struct {
	at   time.Time
	text string
}

type Phone struct {
	mu sync.Mutex

	pairDir string // トンネルの鍵（selfIdentity.plist など）を置く場所
	wdaTest string // WebDriverAgent のテスト本体の名前（go-ios は アプリ/PlugIns/<名前> を渡す。SideStore 向けは PlugIns の外に置くので ../WebDriverAgentRunner）

	device ios.DeviceEntry // usbmux 経由（USB か Wi-Fi。DeviceID がつないだ口）
	wifi   bool            // Wi-Fi（usbmux の Network）でつないでいる
	wifiTn *tunnel.Tunnel  // Wi-Fi のときのトンネル（TunnelManager を通さずに張ったもの）
	// lastWifi：最後に Wi-Fi でつながっていた時刻。ケーブルなしだと、iPhone の画面が消えると一覧から消えて
	// トンネルも切れる（2026-12-04 に確かめた）ので、そのあと見えないときは「画面が消えている」として待つ（lockwait.go）
	lastWifi time.Time
	rsd      ios.DeviceEntry // トンネル経由（iOS 17+ の開発者サービス用）
	hasRSD   bool

	cancel    context.CancelFunc
	wdaCancel context.CancelFunc
	tm        *tunnel.TunnelManager

	logMu sync.Mutex
	logs  []logLine

	wdaRunning bool
	wdaUsed    time.Time // 最後に WDA を使った時刻（しばらく使わなければ止める）
	wdaErr     string
	wdaBind    string // いま WDA が待っている口（status に出す）
	wdaTunnel  bool   // WDA がトンネルの口だけで待っている（家の Wi-Fi から届かない。動きを撮るのはこのときだけ）
	wdaGen     int    // WDA を起こした回の番号
	wdaBundle  string
	session    string
	http       *http.Client

	lcBundle string
	appNames map[string]string // bundle id → 名前（つないだあと最初に要ったとき読む）
	appExec  map[string]string // bundle id → 実行ファイルの名前（動いているものの一覧と合わせる）

	logDir string // ログを PC にも残す場所
	logF   *logFile

	hold       net.Listener // holdPort の札
	checked    time.Time    // 最後につながりを確かめた時刻
	unlockedAt time.Time    // 最後に「ロックが外れている」と確かめた時刻（lockwait.go）

	locMu sync.Mutex
	loc   *instruments.LocationSimulationService // 仮の位置（つないでいる間だけ効く）
}

func NewPhone(pairDir, wdaTest, logDir string) *Phone {
	return &Phone{pairDir: pairDir, wdaTest: wdaTest, logDir: logDir}
}

// WDAReady は WebDriverAgent が動いていてセッションがあるか（起こさずに見るだけ）。
func (p *Phone) WDAReady() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.wdaRunning && p.session != ""
}

// Connected はつながっているか（トンネルまで）。
func (p *Phone) Connected() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.hasRSD
}

// Disconnect は全部切る（スイッチがオフになったとき）。
func (p *Phone) Disconnect() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.dropLocked()
	if p.hold != nil {
		_ = p.hold.Close()
		p.hold = nil
	}
	slog.Info("disconnected")
}

// dropLocked はつながり（トンネル・ログ・WDA）を捨てる。札（hold）は持ったまま。
func (p *Phone) dropLocked() {
	go p.stopLocation()
	p.stopWDALocked()
	if p.cancel != nil {
		p.cancel()
	}
	if p.tm != nil {
		_ = p.tm.Close()
	}
	if p.wifiTn != nil {
		_ = p.wifiTn.Close()
	}
	p.cancel, p.wdaCancel, p.tm, p.wifiTn = nil, nil, nil, nil
	p.hasRSD, p.wdaRunning, p.session, p.wdaBundle = false, false, "", ""
	p.http = nil
	p.appNames, p.appExec = nil, nil
	p.logMu.Lock()
	p.logF.flush()
	p.logMu.Unlock()
}

// aliveLocked は、つながりがまだ生きているか（つないだ口に端末がいるか・トンネルの口が開いているか）。
// ロックや USB の抜き差しで切れたまま使い続けないように、道具を呼ぶたびに（3 秒おきに）見る。
// Wi-Fi でつないでいる間に USB がさされたら、USB でつなぎ直す（速い・画面が消えても切れない）。
func (p *Phone) aliveLocked() bool {
	if time.Since(p.checked) < 3*time.Second {
		return true
	}
	p.checked = time.Now()
	list, err := ios.ListDevices()
	if err != nil {
		return false
	}
	found := false
	for _, d := range list.DeviceList {
		if d.Properties.SerialNumber != p.device.Properties.SerialNumber {
			continue
		}
		if p.wifi && d.Properties.ConnectionType == "USB" {
			slog.Info("usb plugged in while on wifi, reconnecting over usb")
			return false
		}
		if d.DeviceID == p.device.DeviceID {
			found = true
		}
	}
	if !found {
		return false
	}
	if p.wifi {
		p.lastWifi = time.Now()
	}
	if p.rsd.UserspaceTUN && p.rsd.UserspaceTUNPort > 0 {
		c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", p.rsd.UserspaceTUNPort), time.Second)
		if err != nil {
			return false
		}
		c.Close()
	}
	return true
}

// Ensure はつながっていなければつなぐ（USB の端末 → ログ → トンネル）。
func (p *Phone) Ensure(ctx context.Context) (err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	defer func() {
		// つなげなかったら、途中まで持ったもの（札・ログ読み）を手放す
		if err != nil && !p.hasRSD {
			if p.cancel != nil {
				p.cancel()
				p.cancel = nil
			}
			if p.tm != nil {
				_ = p.tm.Close()
				p.tm = nil
			}
			if p.wifiTn != nil {
				_ = p.wifiTn.Close()
				p.wifiTn = nil
			}
			if p.hold != nil {
				_ = p.hold.Close()
				p.hold = nil
			}
		}
	}()
	if p.hasRSD {
		if p.aliveLocked() {
			return nil
		}
		slog.Warn("connection lost, reconnecting")
		p.dropLocked()
	}
	if p.hold == nil {
		l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", holdPort))
		if err != nil {
			return fmt.Errorf("別の iPhone の道具（Claude のほかの会話など）が iPhone を使っています。そちらを使い終わるか、30 分たつか、スイッチをいったんオフにすると使えます")
		}
		p.hold = l
		slog.Info("hold", "pid", os.Getpid())
		if onHold != nil {
			onHold() // 台本（連動の口）が札を持った方に届くように（link.go）
		}
	}
	list, listErr := ios.ListDevices()
	pick, ok := pickDevice(list)
	why := ""
	if !ok { // サービスが止まっている（listErr）ときも、iPhone が LAN にいれば起動し直す
		pick, ok, why = p.relistLocked(ctx)
	}
	if !ok && listErr != nil {
		return fmt.Errorf("iPhone を探せません（Apple のドライバーがあるか）：%w", listErr)
	}
	if !ok && !p.lastWifi.IsZero() && time.Since(p.lastWifi) < wifiAsleepFor {
		return errWifiAsleep
	}
	if !ok {
		return fmt.Errorf("iPhone が見つかりません。%s", why)
	}
	udid := pick.Properties.SerialNumber
	dev, err := ios.GetDevice(udid)
	if err != nil {
		return fmt.Errorf("iPhone の情報を取れません：%w", err)
	}
	// GetDevice は一覧で先に見つかった口を返すので、選んだ口（USB を先に）に合わせる
	dev.DeviceID = pick.DeviceID
	dev.Properties.ConnectionType = pick.Properties.ConnectionType
	p.device = dev
	p.wifi = pick.Properties.ConnectionType == "Network"

	bg, cancel := context.WithCancel(context.Background())
	p.cancel = cancel

	// ログは usbmux の経路で取る（トンネルとは別。Wi-Fi でも同じ）
	go p.readLogs(bg, dev)

	var info tunnel.Tunnel
	if p.wifi {
		// go-ios の TunnelManager は Wi-Fi（Network）の端末を飛ばす（「張れない」とある）が、
		// USB と同じ CoreDeviceProxy で Wi-Fi でも張れた（2026-12-04。pymobiledevice3 と probe で確かめた）ので、直接張る
		t, err := tunnel.ConnectUserSpaceTunnelLockdown(dev, tunnelBasePort)
		if err != nil {
			return fmt.Errorf("Wi-Fi でトンネルを張れません（iPhone の画面をつけてください。だめなら USB で）：%w", err)
		}
		p.wifiTn = &t
		info = t
		info.UserspaceTUN, info.UserspaceTUNPort = true, tunnelBasePort
		return p.finishConnectLocked(udid, dev, info)
	}

	pm, err := tunnel.NewPairRecordManager(p.pairDir)
	if err != nil {
		return fmt.Errorf("トンネルの鍵の場所（%s）を使えません：%w", p.pairDir, err)
	}
	tm := tunnel.NewTunnelManagerForDevice(pm, true, udid, tunnelBasePort)
	p.tm = tm
	go func() {
		t := time.NewTicker(time.Second)
		defer t.Stop()
		for {
			select {
			case <-bg.Done():
				return
			case <-t.C:
				if err := tm.UpdateTunnels(bg); err != nil {
					slog.Warn("tunnel update", "error", err)
				}
			}
		}
	}()

	deadline := time.Now().Add(40 * time.Second)
	for {
		if err := tm.UpdateTunnels(bg); err != nil {
			slog.Warn("tunnel update", "error", err)
		}
		info, err = tm.FindTunnel(udid)
		if err == nil && info.Address != "" {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("トンネルを張れません（40 秒）：%v", err)
		}
		time.Sleep(time.Second)
	}
	return p.finishConnectLocked(udid, dev, info)
}

// finishConnectLocked：張ったトンネルの先（RSD）と握手して、トンネル経由の端末を持つ（USB・Wi-Fi 共通）
func (p *Phone) finishConnectLocked(udid string, dev ios.DeviceEntry, info tunnel.Tunnel) error {
	d := dev
	d.UserspaceTUN = info.UserspaceTUN
	d.UserspaceTUNPort = info.UserspaceTUNPort
	d.UserspaceTUNHost = ios.HttpApiHost()
	rsdSvc, err := ios.NewWithAddrPortDevice(info.Address, info.RsdPort, d)
	if err != nil {
		return fmt.Errorf("トンネルの先（RSD）につなげません：%w", err)
	}
	provider, err := rsdSvc.Handshake()
	rsdSvc.Close()
	if err != nil {
		return fmt.Errorf("RSD の握手に失敗：%w", err)
	}
	rd, err := ios.GetDeviceWithAddress(udid, info.Address, provider)
	if err != nil {
		return fmt.Errorf("トンネル経由の端末を作れません：%w", err)
	}
	rd.UserspaceTUN, rd.UserspaceTUNPort, rd.UserspaceTUNHost = d.UserspaceTUN, d.UserspaceTUNPort, d.UserspaceTUNHost
	rd.DeviceID = dev.DeviceID
	p.rsd = rd
	p.hasRSD = true
	if p.wifi {
		p.lastWifi = time.Now()
	} else {
		p.lastWifi = time.Time{}
	}
	slog.Info("connected", "tunnel", info.Address, "via", connName(p.wifi))
	return nil
}

// pickDevice：つなぐ口を選ぶ。USB を先に、無ければ Wi-Fi（Network）
func pickDevice(list ios.DeviceList) (ios.DeviceEntry, bool) {
	var nw *ios.DeviceEntry
	for i, d := range list.DeviceList {
		if d.Properties.ConnectionType == "USB" {
			return d, true
		}
		if nw == nil {
			nw = &list.DeviceList[i]
		}
	}
	if nw != nil {
		return *nw, true
	}
	return ios.DeviceEntry{}, false
}

func connName(wifi bool) string {
	if wifi {
		return "Wi-Fi"
	}
	return "USB"
}

func (p *Phone) readLogs(ctx context.Context, dev ios.DeviceEntry) {
	for ctx.Err() == nil {
		conn, err := syslog.New(dev)
		if err != nil {
			slog.Warn("syslog", "error", err)
			time.Sleep(2 * time.Second)
			continue
		}
		for ctx.Err() == nil {
			msg, err := conn.ReadLogMessage()
			if err != nil {
				slog.Warn("syslog read", "error", err)
				break
			}
			msg = strings.TrimRight(msg, "\x00\r\n")
			if msg == "" {
				continue
			}
			now := time.Now()
			p.logMu.Lock()
			if p.logF == nil && p.logDir != "" {
				p.logF = newLogFile(p.logDir)
			}
			p.logF.write(now, msg)
			p.logs = append(p.logs, logLine{at: now, text: msg})
			if len(p.logs) > logKeep {
				p.logs = append([]logLine(nil), p.logs[len(p.logs)-logKeep*2/3:]...)
			}
			p.logMu.Unlock()
		}
		conn.Close()
	}
}

// Logs は、ここ sinceSec 秒のログから正規表現に合う行を返す。waitSec > 0 なら、合う行が出るまで待つ。
func (p *Phone) Logs(ctx context.Context, pattern string, sinceSec, waitSec, max int) ([]string, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("正規表現が正しくありません：%w", err)
	}
	from := time.Now().Add(-time.Duration(sinceSec) * time.Second)
	until := time.Now().Add(time.Duration(waitSec) * time.Second)
	// 覚えている分より前を見たいときは、PC に残したファイルから探す
	var older []string
	p.logMu.Lock()
	oldest := time.Now()
	if len(p.logs) > 0 {
		oldest = p.logs[0].at
	}
	p.logF.flush()
	p.logMu.Unlock()
	if from.Before(oldest) && p.logDir != "" {
		older = searchLogFiles(p.logDir, re, from, oldest, max)
	}
	for {
		out := append([]string(nil), older...)
		p.logMu.Lock()
		for _, l := range p.logs {
			if l.at.Before(from) || !re.MatchString(l.text) {
				continue
			}
			out = append(out, l.at.Format("15:04:05.000")+" "+l.text)
		}
		p.logMu.Unlock()
		if len(out) > 0 || time.Now().After(until) || ctx.Err() != nil {
			if len(out) > max {
				out = out[len(out)-max:]
			}
			return out, nil
		}
		time.Sleep(300 * time.Millisecond)
	}
}

// findApps は WebDriverAgent と LiveContainer の bundle id を探す（一覧は外に出さない）。
func (p *Phone) findApps() error {
	conn, err := installationproxy.New(p.device)
	if err != nil {
		return err
	}
	defer conn.Close()
	apps, err := conn.BrowseUserApps()
	if err != nil {
		return err
	}
	for _, a := range apps {
		id := a.CFBundleIdentifier()
		if strings.Contains(id, "WebDriverAgentRunner") {
			p.wdaBundle = id
		}
		if strings.HasPrefix(id, "com.kdt.livecontainer") {
			p.lcBundle = id
		}
	}
	return nil
}

// LiveContainer の bundle id（見つからなければ空）。
func (p *Phone) LiveContainer() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.lcBundle == "" && p.hasRSD {
		_ = p.findApps()
	}
	return p.lcBundle
}

// EnsureWDA は WebDriverAgent を起動してセッションを作る（起動済みなら何もしない）。
func (p *Phone) EnsureWDA(ctx context.Context) error {
	if err := p.Ensure(ctx); err != nil {
		return err
	}
	p.mu.Lock()
	if p.wdaRunning && p.session != "" {
		if _, err := p.wdaCallLocked("GET", "/status", nil); err == nil {
			p.mu.Unlock()
			return nil
		}
		p.wdaRunning, p.session = false, ""
	}
	if p.wdaBundle == "" {
		if err := p.findApps(); err != nil {
			p.mu.Unlock()
			return fmt.Errorf("アプリの一覧を取れません：%w", err)
		}
		if p.wdaBundle == "" {
			p.mu.Unlock()
			return fmt.Errorf("WebDriverAgent が入っていません（SideStore で WebDriverAgentRunner-ss.ipa を入れる）")
		}
	}
	// WDA の待つ口（2026-11-29。WDA が家の Wi-Fi から届く件の直し）：
	// 既定は「トンネルの口だけ」＝ USE_IP に iPhone のトンネルの住所（rsd.Address。fd…::1）を入れ、PC からはトンネルの中を通ってつなぐ。
	// Wi-Fi の口では待たないので、家のほかの機器から 8100 番に届かない。トンネルの口で答えなければ（WDA が住所を受け付けない等）、
	// 前のやり方（全部の口・USB の経路）に戻して動かし、どちらで動いたかを status に出す（とにかくログ）
	tunnelOK := p.rsd.Address != "" && wdaBindMode() == "tunnel"
	p.mu.Unlock()
	started := false
	if tunnelOK {
		if err := p.startWDA(ctx, true, 25*time.Second); err == nil {
			started = true
		} else {
			slog.Warn("wda tunnel bind failed, falling back", "error", err)
			p.mu.Lock()
			p.stopWDALocked()
			p.mu.Unlock()
		}
	}
	if !started {
		if err := p.startWDA(ctx, false, 60*time.Second); err != nil {
			return err
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	r, err := p.wdaCallLocked("POST", "/session", map[string]any{"capabilities": map[string]any{"alwaysMatch": map[string]any{}, "firstMatch": []any{map[string]any{}}}})
	if err != nil {
		return fmt.Errorf("WebDriverAgent のセッションを作れません：%w", err)
	}
	var s struct {
		SessionID string `json:"sessionId"`
		Value     struct {
			SessionID string `json:"sessionId"`
		} `json:"value"`
	}
	_ = json.Unmarshal(r, &s)
	p.session = s.SessionID
	if p.session == "" {
		p.session = s.Value.SessionID
	}
	if p.session == "" {
		return fmt.Errorf("セッションの番号を取れません")
	}
	p.wdaUsed = time.Now()
	return nil
}

// startWDA：WDA を起動して /status が答えるまで待つ。tunnel なら USE_IP をトンネルの住所にして、トンネルの中を通ってつなぐ
func (p *Phone) startWDA(ctx context.Context, tunnel bool, wait time.Duration) error {
	p.mu.Lock()
	deviceID, rsd := p.device.DeviceID, p.rsd
	env := map[string]any{}
	if tunnel {
		env["USE_IP"] = rsd.Address
		p.http = &http.Client{
			Timeout: 90 * time.Second,
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
					return ios.ConnectTUNDevice(rsd.Address, wdaPort, rsd)
				},
				DisableKeepAlives: true,
			},
		}
		p.wdaBind = "トンネルの口だけ（" + rsd.Address + "。Wi-Fi からは届かない）"
		p.wdaTunnel = true
	} else {
		env = wdaEnv()
		// HTTP は USB の経路で直接 WDA（8100 番）へ。PC にポートを開けない
		p.http = &http.Client{
			Timeout: 90 * time.Second,
			Transport: &http.Transport{
				DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
					a, b := net.Pipe()
					go func() { _ = forward.StartNewProxyConnection(ctx, b, deviceID, wdaPort) }()
					return a, nil
				},
				DisableKeepAlives: true,
			},
		}
		p.wdaBind = wdaListen()
		p.wdaTunnel = false
	}
	p.wdaErr = ""
	bundle, test := p.wdaBundle, p.wdaTest
	if p.wdaCancel != nil {
		p.wdaCancel()
	}
	runCtx, wdaCancel := context.WithCancel(context.Background())
	p.wdaCancel = wdaCancel
	p.wdaGen++
	gen := p.wdaGen
	go func() {
		_, err := testmanagerd.RunTestWithConfig(runCtx, testmanagerd.TestConfig{
			BundleId:           bundle,
			TestRunnerBundleId: bundle,
			XctestConfigName:   test,
			Env:                env,
			Device:             rsd,
			Listener:           testmanagerd.NewTestListener(io.Discard, io.Discard, os.TempDir()),
		})
		p.mu.Lock()
		if gen == p.wdaGen { // 前の回の終わりが、あとから起こした回を「止まった」にしないように
			p.wdaRunning, p.session = false, ""
			if err != nil {
				p.wdaErr = err.Error()
			}
		}
		p.mu.Unlock()
		slog.Info("wda ended", "error", err, "tunnel", tunnel)
	}()
	p.wdaRunning = true
	p.mu.Unlock()

	deadline := time.Now().Add(wait)
	for {
		p.mu.Lock()
		_, err := p.wdaCallLocked("GET", "/status", nil)
		werr := p.wdaErr
		p.mu.Unlock()
		if err == nil {
			slog.Info("wda ready", "bind", p.wdaBind)
			return nil
		}
		if werr != "" {
			return fmt.Errorf("WebDriverAgent が起動できません：%s", werr)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("WebDriverAgent が返事をしません（%.0f 秒）", wait.Seconds())
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
	}
}

// wdaBindMode：tunnel（既定。トンネルの口だけで待つ）／all（前のやり方。全部の口）
func wdaBindMode() string {
	if env("IPHONE_MCP_WDA_IP", "-") != "-" {
		return "all" // 決めた住所を使う（前からの設定）
	}
	return strings.ToLower(env("IPHONE_MCP_WDA_BIND", "tunnel"))
}

func (p *Phone) wdaCallLocked(method, path string, body any) ([]byte, error) {
	if p.http == nil {
		return nil, fmt.Errorf("WebDriverAgent につながっていません")
	}
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, "http://wda"+path, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	res, err := p.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 300 {
		s := string(b)
		if len(s) > 400 {
			s = s[:400] + "…"
		}
		return b, fmt.Errorf("WDA %s %s：%d %s", method, path, res.StatusCode, s)
	}
	return b, nil
}

// wdaEnv：WebDriverAgent に渡す環境。IPHONE_MCP_WDA_IP を決めると、WDA はその口だけで待つ（USE_IP）。
// 2026-11-27：USE_IP=127.0.0.1 にすると WDA は iPhone の中の 127.0.0.1:8100 だけで待った（Wi-Fi から届かなくなった）が、
// PC から USB の経路（usbmux）でつないでも届かなかった（usbmux が iPhone の中のどの口につなぐかが分からない）。
// なので既定は決めない（全部の口）。そのかわり、使い終わったら /wda/shutdown で確かに止める（下の stopWDALocked）
func wdaEnv() map[string]any {
	ip := env("IPHONE_MCP_WDA_IP", "-")
	if ip == "-" {
		return map[string]any{}
	}
	return map[string]any{"USE_IP": ip}
}

func wdaListen() string {
	if ip, ok := wdaEnv()["USE_IP"]; ok {
		return fmt.Sprint(ip)
	}
	return "全部（Wi-Fi からも届く。使い終わったら止める）"
}

// stopWDALocked：iPhone の中の WDA を終わらせる。testmanagerd のつながりを切るだけでは WDA は動き続け、
// 8100 番で答え続けた（2026-11-27 に確かめた）ので、先に WDA 自身の /wda/shutdown を呼ぶ
func (p *Phone) stopWDALocked() {
	if p.wdaRunning && p.http != nil {
		c := *p.http
		c.Timeout = 5 * time.Second
		if req, err := http.NewRequest("GET", "http://wda/wda/shutdown", nil); err == nil {
			if r, err := c.Do(req); err == nil {
				_ = r.Body.Close()
				slog.Info("wda shutdown sent")
			} else {
				slog.Info("wda shutdown failed", "error", err)
			}
		}
	}
	if p.wdaCancel != nil {
		p.wdaCancel()
		p.wdaCancel = nil
	}
	p.wdaRunning, p.session = false, ""
}

// StopWDAIfIdle：WDA を idle のあいだ使っていなければ止める（動かしっぱなしにしない。つながり・ログはそのまま）
func (p *Phone) StopWDAIfIdle(idle time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.wdaRunning || p.wdaUsed.IsZero() || time.Since(p.wdaUsed) < idle {
		return
	}
	p.stopWDALocked()
	slog.Info("wda stopped (idle)", "idle", idle.String())
}

// WDA はセッション付きの呼び出し。path の {s} をセッション番号に置き換える。
func (p *Phone) WDA(ctx context.Context, method, path string, body any) ([]byte, error) {
	if err := p.ensureAwake(ctx, lockWaitMax); err != nil { // ロック中・Wi-Fi で画面が消えているなら待つ（lockwait.go）
		return nil, err
	}
	if err := p.EnsureWDA(ctx); err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.wdaUsed = time.Now()
	call := func(method, path string, body any) ([]byte, error) {
		return p.wdaCallLocked(method, strings.ReplaceAll(path, "{s}", p.session), body)
	}
	if err := humanOnly(call, method, path, body); err != nil { // カオルだけが押すボタン（humanonly.go）
		return nil, err
	}
	return call(method, path, body)
}

func (p *Phone) Status() map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.logMu.Lock()
	n := len(p.logs)
	p.logMu.Unlock()
	return map[string]any{
		"つながっている":        p.hasRSD,
		"つなぎ方":           connWay(p),
		"WebDriverAgent": p.wdaRunning && p.session != "",
		"WDA の最後のエラー":    p.wdaErr,
		"WDA の待つ口":       wdaBindNow(p),
		"覚えているログの行数":     n,
		"LiveContainer":  p.lcBundle != "",
	}
}

func connWay(p *Phone) string {
	if !p.hasRSD {
		return "-"
	}
	return connName(p.wifi)
}

func wdaBindNow(p *Phone) string {
	if p.wdaBind != "" {
		return p.wdaBind
	}
	if wdaBindMode() == "tunnel" {
		return "トンネルの口だけ（次に WDA を起こすとき。だめなら全部の口に戻す）"
	}
	return wdaListen()
}
