// probe は、iphone-mcp に入れる前に PC で試すための小さな道具（2026-12-04〜）。
// 道具（MCP）を入れ直さずに、Claude が PC で何度でも動かして確かめる（結果はログで見る）。
//
//		probe.exe -conn auto|usb|network [-shots N] [-wda] [-mjpeg 秒] [-fps 数] [-scale 数] [-pair 場所]
//
//	 1. usbmux の一覧（USB / Network）
//	 2. 選んだ口で、トンネル（CoreDeviceProxy を使う userspace トンネル）を直接張る
//	    go-ios の TunnelManager は Network の端末を飛ばす（「張れない」とある）が、pymobiledevice3 は
//	    同じ CoreDeviceProxy で Wi-Fi でも張れた（2026-12-04）ので、TunnelManager を通さずに張る
//	 3. RSD の握手 → 画面を N 回撮って時間を測る
//	 4. -wda なら WDA を起こし、/status・/screenshot の時間、MJPEG（9100 番）の 1 秒あたりの枚数を測る。
//	    WDA は USE_IP をトンネルの住所にして起こし、家の Wi-Fi からは 8100・9100 番に届かないことも確かめる
//
// 端末の識別番号は出さない（公開 repo に入れないもの）。
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"sort"
	"strings"
	"time"

	ios "github.com/danielpaulus/go-ios/ios"
	"github.com/danielpaulus/go-ios/ios/installationproxy"
	"github.com/danielpaulus/go-ios/ios/instruments"
	"github.com/danielpaulus/go-ios/ios/testmanagerd"
	"github.com/danielpaulus/go-ios/ios/tunnel"
	"github.com/iwataka793/claude-hands/tools/iphone-mcp/apple"
	"github.com/iwataka793/claude-hands/tools/iphone-mcp/mjpeg"
	"github.com/iwataka793/claude-hands/tools/iphone-mcp/script"
)

var t0 = time.Now()

func say(f string, a ...any) {
	fmt.Printf("[%6.1fs] %s\n", time.Since(t0).Seconds(), fmt.Sprintf(f, a...))
}

func mask(s string) string {
	if len(s) < 6 {
		return "…"
	}
	return s[:4] + "…"
}

func main() {
	conn := flag.String("conn", "auto", "auto|usb|network")
	shots := flag.Int("shots", 3, "画面を撮る回数")
	useWDA := flag.Bool("wda", false, "WDA も試す")
	mj := flag.Int("mjpeg", 10, "MJPEG を読む秒数（-wda のとき）")
	fps := flag.Int("fps", 30, "MJPEG の 1 秒あたりの枚数（WDA の設定）")
	scale := flag.Int("scale", 50, "MJPEG の大きさ（%）")
	quality := flag.Int("quality", 50, "MJPEG の画質（%）")
	pairDir := flag.String("pair", "", "（使わない。互換のため）")
	wdaTest := flag.String("wdatest", "../WebDriverAgentRunner", "WDA のテスト本体の名前")
	scriptF := flag.String("script", "", "-wda のとき、この JavaScript のファイルを台本として動かす（道具と同じ script パッケージ）")
	benchF := flag.Bool("bench", false, "-wda のとき、部品の取り出し・押す・待つの秒数を測る（設定アプリで）")
	watch := flag.Int("watch", 0, "トンネルを張ったまま見張る秒数")
	port := flag.Int("port", 60305, "トンネルの PC 側の口（道具の 60205 とぶつからないように）")
	appleF := flag.String("apple", "", "Apple のサービスの手当てを試す：lan（iPhone が LAN で返事をするかだけ見る）・fix（一覧が空で LAN にいるときだけ起動し直す）・force（空でなくても起動し直す。試験用）")
	flag.Parse()
	_ = pairDir
	if *appleF != "" {
		tryApple(*appleF)
		return
	}

	list, err := ios.ListDevices()
	if err != nil {
		say("一覧を取れない：%v", err)
		os.Exit(1)
	}
	var pick *ios.DeviceEntry
	for i, d := range list.DeviceList {
		ct := d.Properties.ConnectionType
		say("端末 %d：%s（%s）", i, ct, mask(d.Properties.SerialNumber))
		want := *conn == "auto" || strings.EqualFold(*conn, ct)
		if want && (pick == nil || (*conn == "auto" && ct == "USB")) {
			dd := list.DeviceList[i]
			pick = &dd
		}
	}
	if pick == nil {
		say("選べる端末がない（-conn %s）", *conn)
		os.Exit(1)
	}
	say("使う口：%s", pick.Properties.ConnectionType)
	// GetDevice は USB を優先して選ぶので、選んだ口の DeviceID をそのまま使う
	dev, err := ios.GetDevice(pick.Properties.SerialNumber)
	if err != nil {
		say("GetDevice：%v", err)
		os.Exit(1)
	}
	say("GetDevice の口：DeviceID %d（選んだのは %d）", dev.DeviceID, pick.DeviceID)
	dev.DeviceID = pick.DeviceID
	dev.Properties.ConnectionType = pick.Properties.ConnectionType

	ts := time.Now()
	tn, err := tunnel.ConnectUserSpaceTunnelLockdown(dev, *port)
	if err != nil {
		say("トンネルを張れない（%.1f 秒）：%v", time.Since(ts).Seconds(), err)
		os.Exit(2)
	}
	defer tn.Close()
	say("トンネル OK（%.1f 秒）住所 %s RSD %d", time.Since(ts).Seconds(), mask(tn.Address), tn.RsdPort)

	d := dev
	d.UserspaceTUN = true
	d.UserspaceTUNPort = *port
	d.UserspaceTUNHost = "127.0.0.1"
	rsdSvc, err := ios.NewWithAddrPortDevice(tn.Address, tn.RsdPort, d)
	if err != nil {
		say("RSD につなげない：%v", err)
		os.Exit(3)
	}
	provider, err := rsdSvc.Handshake()
	rsdSvc.Close()
	if err != nil {
		say("RSD の握手に失敗：%v", err)
		os.Exit(3)
	}
	rd, err := ios.GetDeviceWithAddress(dev.Properties.SerialNumber, tn.Address, provider)
	if err != nil {
		say("トンネル経由の端末を作れない：%v", err)
		os.Exit(3)
	}
	rd.UserspaceTUN, rd.UserspaceTUNPort, rd.UserspaceTUNHost = true, *port, "127.0.0.1"
	rd.DeviceID = pick.DeviceID
	say("RSD OK")

	for i := 0; i < *shots; i++ {
		ts := time.Now()
		svc, err := instruments.NewScreenshotService(rd)
		if err != nil {
			say("画面 %d：サービスを開けない：%v", i+1, err)
			continue
		}
		png, err := svc.TakeScreenshot()
		svc.Close()
		if err != nil {
			say("画面 %d：撮れない：%v", i+1, err)
			continue
		}
		say("画面 %d：%d KB・%.2f 秒", i+1, len(png)/1024, time.Since(ts).Seconds())
		if i == 0 {
			_ = os.WriteFile("probe-shot.png", png, 0o644)
		}
	}

	// -watch：トンネルを張ったまま、一覧に見えるか・画面が撮れるかを 5 秒ごとに記録する
	// （Wi-Fi だけのとき、画面が消えると一覧から消えたり戻ったりした。そのときトンネルも切れるのかを見る）
	if *watch > 0 {
		end := time.Now().Add(time.Duration(*watch) * time.Second)
		for time.Now().Before(end) {
			seen := "なし"
			if l, err := ios.ListDevices(); err == nil {
				for _, d := range l.DeviceList {
					if d.DeviceID == pick.DeviceID {
						seen = "見える"
					}
				}
			}
			ts := time.Now()
			res := ""
			if svc, err := instruments.NewScreenshotService(rd); err != nil {
				res = "開けない：" + err.Error()
			} else {
				png, err := svc.TakeScreenshot()
				svc.Close()
				if err != nil {
					res = "撮れない：" + err.Error()
				} else {
					res = fmt.Sprintf("%d KB", len(png)/1024)
				}
			}
			if len(res) > 120 {
				res = res[:120]
			}
			say("見張り：一覧 %s・画面 %s（%.1f 秒）", seen, res, time.Since(ts).Seconds())
			time.Sleep(5 * time.Second)
		}
	}

	if !*useWDA {
		say("おわり")
		return
	}
	doBench = *benchF
	scriptFile = *scriptF
	probeWDA(dev, rd, *wdaTest, *mj, *fps, *scale, *quality)
	say("おわり")
}

func probeWDA(dev, rd ios.DeviceEntry, test string, mjSec, fps, scale, quality int) {
	ic, err := installationproxy.New(dev)
	if err != nil {
		say("アプリの一覧：%v", err)
		return
	}
	apps, err := ic.BrowseUserApps()
	ic.Close()
	if err != nil {
		say("アプリの一覧：%v", err)
		return
	}
	bundle := ""
	for _, a := range apps {
		if strings.Contains(a.CFBundleIdentifier(), "WebDriverAgentRunner") {
			bundle = a.CFBundleIdentifier()
		}
	}
	if bundle == "" {
		say("WDA が入っていない")
		return
	}
	say("WDA あり")

	dial := func(port int) (net.Conn, error) {
		c, err := ios.ConnectTUNDevice(rd.Address, port, rd)
		if err != nil {
			return nil, err
		}
		return c, nil
	}
	hc := &http.Client{Timeout: 30 * time.Second, Transport: &http.Transport{
		DialContext:       func(ctx context.Context, n, a string) (net.Conn, error) { return dial(8100) },
		DisableKeepAlives: true,
	}}
	call := func(method, path string, body any) ([]byte, error) {
		var rdr io.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			rdr = bytes.NewReader(b)
		}
		req, _ := http.NewRequest(method, "http://wda"+path, rdr)
		req.Header.Set("Content-Type", "application/json")
		res, err := hc.Do(req)
		if err != nil {
			return nil, err
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode >= 300 {
			return b, fmt.Errorf("%d %.200s", res.StatusCode, b)
		}
		return b, nil
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ended := make(chan error, 1)
	ts := time.Now()
	go func() {
		_, err := testmanagerd.RunTestWithConfig(ctx, testmanagerd.TestConfig{
			BundleId:           bundle,
			TestRunnerBundleId: bundle,
			XctestConfigName:   test,
			Env:                map[string]any{"USE_IP": rd.Address},
			Device:             rd,
			Listener:           testmanagerd.NewTestListener(io.Discard, io.Discard, os.TempDir()),
		})
		ended <- err
	}()
	var st []byte
	for {
		st, err = call("GET", "/status", nil)
		if err == nil {
			break
		}
		select {
		case e := <-ended:
			say("WDA が止まった：%v", e)
			return
		case <-time.After(time.Second):
		}
		if time.Since(ts) > 60*time.Second {
			say("WDA が返事をしない（60 秒）：%v", err)
			return
		}
	}
	say("WDA OK（%.1f 秒）", time.Since(ts).Seconds())
	defer func() {
		_, err := call("GET", "/wda/shutdown", nil)
		say("WDA を止めた（%v）", err)
	}()

	var s struct {
		Value struct {
			IOS struct {
				IP string `json:"ip"`
			} `json:"ios"`
		} `json:"value"`
	}
	_ = json.Unmarshal(st, &s)
	wifiIP := s.Value.IOS.IP

	for i := 0; i < 3; i++ {
		ts := time.Now()
		b, err := call("GET", "/screenshot", nil)
		say("WDA の画面 %d：%d KB・%.2f 秒 %v", i+1, len(b)/1024, time.Since(ts).Seconds(), errText(err))
	}

	sb, err := call("POST", "/session", map[string]any{"capabilities": map[string]any{"alwaysMatch": map[string]any{}}})
	if err != nil {
		say("セッション：%v", err)
		return
	}
	var ss struct {
		SessionID string `json:"sessionId"`
		Value     struct {
			SessionID string `json:"sessionId"`
		} `json:"value"`
	}
	_ = json.Unmarshal(sb, &ss)
	sid := ss.SessionID
	if sid == "" {
		sid = ss.Value.SessionID
	}
	if scriptFile != "" {
		runScript(call, sid)
		_, _ = call("DELETE", "/session/"+sid, nil)
		return
	}
	if doBench {
		bench(call, sid)
		_, _ = call("DELETE", "/session/"+sid, nil)
		return
	}
	_, err = call("POST", "/session/"+sid+"/appium/settings", map[string]any{"settings": map[string]any{
		"mjpegServerFramerate":         fps,
		"mjpegScalingFactor":           scale,
		"mjpegServerScreenshotQuality": quality,
	}})
	say("MJPEG の設定（%d 枚/秒・%d%%・画質 %d）：%v", fps, scale, quality, errText(err))

	// 道具と同じ読み方（mjpeg パッケージ）で読んで、並べた絵 probe-sheet.jpg も作る
	c, err := dial(9100)
	if err != nil {
		say("MJPEG（9100）につなげない：%v", err)
	} else {
		_, _ = c.Write([]byte("GET / HTTP/1.0\r\nHost: wda\r\n\r\n"))
		_ = c.SetDeadline(time.Now().Add(time.Duration(mjSec+10) * time.Second))
		fs, err := mjpeg.Read(context.Background(), bufio.NewReaderSize(c, 1<<20), time.Duration(mjSec)*time.Second)
		c.Close()
		total := 0
		for _, f := range fs {
			total += len(f.JPG)
		}
		if len(fs) > 1 {
			sec := (fs[len(fs)-1].At - fs[0].At).Seconds()
			say("MJPEG：%d 枚・%.1f 秒・%.1f 枚/秒・1 枚 %d KB（%v）", len(fs), sec, float64(len(fs)-1)/sec, total/len(fs)/1024, errText(err))
			sheet, w, h, err := mjpeg.Sheet(mjpeg.Pick(fs, 8), 4, 2)
			if err == nil {
				_ = os.WriteFile("probe-sheet.jpg", sheet, 0o644)
				say("並べた絵：%dx%d・%d KB", w, h, len(sheet)/1024)
			} else {
				say("並べた絵を作れない：%v", err)
			}
		} else {
			say("MJPEG：%d 枚（%v）", len(fs), errText(err))
		}
	}

	// 家の Wi-Fi から届かないか（届いたら困る）
	if wifiIP != "" {
		for _, p := range []int{8100, 9100} {
			c, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", wifiIP, p), 3*time.Second)
			if err == nil {
				c.Close()
				say("注意：家の Wi-Fi から %d 番に届いた", p)
			} else {
				say("家の Wi-Fi から %d 番：届かない（よい）", p)
			}
		}
	} else {
		say("WDA が Wi-Fi の住所を返さなかった（届くかは試せない）")
	}
	_, _ = call("DELETE", "/session/"+sid, nil)
}

func errText(err error) string {
	if err == nil {
		return "OK"
	}
	return err.Error()
}

var doBench bool
var scriptFile string

type probeDriver struct {
	call func(method, path string, body any) ([]byte, error)
	sid  string
}

func (d probeDriver) WDA(ctx context.Context, method, path string, body any) ([]byte, error) {
	return d.call(method, strings.ReplaceAll(path, "{s}", d.sid), body)
}

// runScript：道具と同じ script パッケージで台本を動かし、1 手ごとの秒数を出す
func runScript(call func(method, path string, body any) ([]byte, error), sid string) {
	code, err := os.ReadFile(scriptFile)
	if err != nil {
		say("台本を読めない：%v", err)
		return
	}
	r := script.Run(context.Background(), probeDriver{call, sid}, string(code), script.Options{
		Timeout: 90 * time.Second,
		OnStep: func(st script.Step) {
			say("  手 %-30s %5d ミリ秒 %s", st.Name, st.Ms, st.Err)
		},
	})
	for _, o := range r.Out {
		say("log：%s", o)
	}
	say("台本 合わせて %d ミリ秒・%d 手・値 %s・エラー %v", r.Ms, len(r.Steps), r.Value, r.Err)
}

// bench：部品の取り出し方ごとの秒数（2026-12-05。台本を速くする作りを決めるため。とにかくログ）
func bench(call func(method, path string, body any) ([]byte, error), sid string) {
	S := "/session/" + sid
	timeIt := func(name string, n int, f func() (string, error)) {
		var ts []float64
		note := ""
		for i := 0; i < n; i++ {
			t := time.Now()
			r, err := f()
			ts = append(ts, time.Since(t).Seconds())
			if err != nil {
				note = "エラー：" + err.Error()
				break
			}
			note = r
		}
		sort.Float64s(ts)
		say("%-28s 中央 %.3f 秒（%d 回・最小 %.3f 最大 %.3f） %s", name, ts[len(ts)/2], len(ts), ts[0], ts[len(ts)-1], note)
	}
	ids := func(b []byte) []string {
		var v struct {
			Value []map[string]string `json:"value"`
		}
		_ = json.Unmarshal(b, &v)
		var out []string
		for _, e := range v.Value {
			id := e["ELEMENT"]
			if id == "" {
				id = e["element-6066-11e4-a52e-4f735466cecf"]
			}
			out = append(out, id)
		}
		return out
	}
	find := func(using, value string) ([]string, error) {
		b, err := call("POST", S+"/elements", map[string]any{"using": using, "value": value})
		if err != nil {
			return nil, err
		}
		return ids(b), nil
	}
	timeIt("設定アプリを開く", 1, func() (string, error) {
		_, err := call("POST", S+"/wda/apps/launch", map[string]any{"bundleId": "com.apple.Preferences"})
		return "", err
	})
	time.Sleep(1500 * time.Millisecond)
	timeIt("部品を丸ごと（XML）", 3, func() (string, error) {
		b, err := call("GET", "/source", nil)
		return fmt.Sprintf("%d KB", len(b)/1024), err
	})
	timeIt("部品を丸ごと（JSON）", 3, func() (string, error) {
		b, err := call("GET", "/source?format=json", nil)
		return fmt.Sprintf("%d KB", len(b)/1024), err
	})
	var cells []string
	src, _ := call("GET", "/source", nil)
	m := regexp.MustCompile(`<XCUIElementTypeCell [^>]*?label="([^"]+)"`).FindAllSubmatch(src, -1)
	target := ""
	if len(m) > 0 {
		target = string(m[len(m)/2][1])
	}
	say("いまの画面の Cell %d 個・ねらう文字の長さ %d", len(m), len([]rune(target)))
	tq := predQuote(target)
	timeIt("ねらう：predicate（Cell 全部）", 3, func() (string, error) {
		var err error
		cells, err = find("predicate string", "type == 'XCUIElementTypeCell'")
		return fmt.Sprintf("%d 個", len(cells)), err
	})
	timeIt("ねらう：predicate（文字・全部）", 3, func() (string, error) {
		r, err := find("predicate string", "label == '"+tq+"'")
		return fmt.Sprintf("%d 個", len(r)), err
	})
	timeIt("ねらう：predicate（文字・見える）", 3, func() (string, error) {
		r, err := find("predicate string", "label == '"+tq+"' AND visible == 1")
		return fmt.Sprintf("%d 個", len(r)), err
	})
	timeIt("ねらう：1 個だけ（/element）", 3, func() (string, error) {
		_, err := call("POST", S+"/element", map[string]any{"using": "predicate string", "value": "label == '" + tq + "'"})
		return "", err
	})
	timeIt("ねらう：class chain（Cell 文字）", 3, func() (string, error) {
		r, err := find("class chain", "**/XCUIElementTypeCell[`label == '"+tq+"'`]")
		return fmt.Sprintf("%d 個", len(r)), err
	})
	timeIt("ねらう：accessibility id", 3, func() (string, error) {
		r, err := find("accessibility id", target)
		return fmt.Sprintf("%d 個", len(r)), err
	})
	timeIt("ねらう：無い文字", 3, func() (string, error) {
		r, err := find("predicate string", "label == 'zzzz-無い'")
		return fmt.Sprintf("%d 個", len(r)), err
	})
	if len(cells) > 0 {
		timeIt("1 個の位置（rect）", 5, func() (string, error) {
			_, err := call("GET", S+"/element/"+cells[0]+"/rect", nil)
			return "", err
		})
		timeIt("1 個の文字（attribute label）", 5, func() (string, error) {
			_, err := call("GET", S+"/element/"+cells[0]+"/attribute/label", nil)
			return "", err
		})
	}
	timeIt("WDA の画面（screenshot）", 3, func() (string, error) {
		b, err := call("GET", "/screenshot", nil)
		return fmt.Sprintf("%d KB", len(b)/1024), err
	})
	// 押して移るまで：ねらった Cell → 画面が変わる（その文字の Cell が消える）まで → 戻る
	if target != "" {
		gen, _ := find("predicate string", "type == 'XCUIElementTypeCell' AND label == '"+tq+"' AND visible == 1")
		if len(gen) > 0 {
			t := time.Now()
			_, err := call("POST", S+"/element/"+gen[0]+"/click", nil)
			tClick := time.Since(t).Seconds()
			polls := 0
			for time.Since(t) < 5*time.Second {
				polls++
				r, _ := find("predicate string", "type == 'XCUIElementTypeCell' AND label == '"+tq+"' AND visible == 1")
				if len(r) == 0 {
					break
				}
			}
			say("押して前の画面が消えるまで %.2f 秒（押す %.2f 秒・確かめ %d 回） %v", time.Since(t).Seconds(), tClick, polls, errText(err))
			timeIt("移った先で丸ごと（XML）", 1, func() (string, error) {
				b, err := call("GET", "/source", nil)
				return fmt.Sprintf("%d KB", len(b)/1024), err
			})
			_, _ = call("POST", S+"/wda/dragfromtoforduration", map[string]any{"fromX": 1, "fromY": 422, "toX": 300, "toY": 422, "duration": 0.3})
		}
	}
	// WDA の設定でどれだけ縮むか（snapshotMaxDepth・reduceMotion）
	_, err := call("POST", S+"/appium/settings", map[string]any{"settings": map[string]any{"snapshotMaxDepth": 30}})
	say("snapshotMaxDepth=30：%v", errText(err))
	timeIt("ねらう：predicate（Cell・深さ 30）", 3, func() (string, error) {
		r, err := find("predicate string", "type == 'XCUIElementTypeCell'")
		return fmt.Sprintf("%d 個", len(r)), err
	})
	_, _ = call("POST", S+"/appium/settings", map[string]any{"settings": map[string]any{"snapshotMaxDepth": 50}})
	_, _ = call("POST", "/wda/homescreen", nil)
	say("ホームに戻した")
}

func predQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, `'`, `\'`)
}

// tryApple：Apple のサービスの手当て（apple パッケージ）を、道具に入れる前に実機で試す
func tryApple(how string) {
	listed := func() bool { l, err := ios.ListDevices(); return err == nil && len(l.DeviceList) > 0 }
	say("はじめ：一覧に iPhone が出ている＝%v", listed())
	for i := 0; i < 3; i++ {
		ts := time.Now()
		say("LAN で返事＝%v（%.1f 秒）", apple.OnLAN(context.Background(), 3*time.Second), time.Since(ts).Seconds())
	}
	if how == "lan" {
		return
	}
	restarted := false
	r := &apple.Relister{
		OnLAN: func(c context.Context) bool { return apple.OnLAN(c, 3*time.Second) },
		Restart: func(c context.Context) error {
			open, err := apple.Restart(c)
			restarted = true
			say("起動し直した（前に窓が開いていた＝%v）：%v", open, err)
			return err
		},
		Listed: func() bool {
			if how == "force" && !restarted {
				return false // 出ていても、出ていないことにして起動し直しまで通す
			}
			return listed()
		},
		Every: time.Minute, Settle: 15 * time.Second, Wait: 25 * time.Second, Poll: 500 * time.Millisecond,
	}
	if how == "fix" && listed() {
		say("一覧に出ているので、何もしない")
		return
	}
	got, err := r.Try(context.Background())
	say("結果＝%d（2＝起動し直して直った・5＝自分で戻った・0＝返事なし） %v", got, err)
	time.Sleep(15 * time.Second) // 開いてすぐ閉じると AMPDevicesAgent が落ちる
	apple.CloseApp(context.Background())
	for i := 0; i < 5; i++ {
		time.Sleep(3 * time.Second)
		say("窓を閉じて %d 秒：一覧に出ている＝%v", (i+1)*3, listed())
	}
}
