package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// 窓の大きさ（画面の単位。拡大率は Windows 側で掛ける）。どれも 1280×800 の高さの 3 分の 2 まで
const (
	panelW = 360
	panelH = 368 // 最初の高さ。画面が中身の高さを知らせてきたら合わせる（Fit）
	askW   = 400
	askH   = 400 // 最初の高さ。中身に合わせる（FitAsk）
)

type App struct {
	ctx     context.Context
	mu      sync.Mutex
	ask     *pending
	others  int
	askAt   time.Time
	panel   bool // スイッチの窓を出している（頼みが終わったらそこへ戻る）
	shown   string
	fitH    int       // スイッチの窓の中身の高さ（画面から）
	askFit  int       // 頼みの窓の中身の高さ（画面から）
	frontAt time.Time // スイッチの窓がいちばん前だった、最後の時刻
	msg     string
	msgAt   time.Time
	tray    string // 通知領域に今出している色と文字
	quit    bool
}

func newApp() *App { return &App{} }

func (a *App) startup(ctx context.Context) { a.ctx = ctx }

func (a *App) domReady(ctx context.Context) {
	winPrepare()
	trayStart(trayHandlers{open: a.TogglePanel, allOff: func() { a.AllOff() }, quit: a.Quit})
	if !hasArg("/tray") && (os.Getenv("HANDS_SWITCH_TEST") == "" || os.Getenv("HANDS_SWITCH_PANEL") != "") {
		a.ShowPanel()
	}
	go a.loop()
	go a.remoteLoop()
}

func (a *App) beforeClose(ctx context.Context) bool {
	a.mu.Lock()
	q := a.quit
	a.mu.Unlock()
	if q {
		return false
	}
	a.HidePanel() // Alt+F4 などで閉じても、通知領域に残る
	return true
}

func hasArg(s string) bool {
	for _, x := range os.Args[1:] {
		if x == s {
			return true
		}
	}
	return false
}

func (a *App) loop() {
	// 試験（HANDS_SWITCH_TEST）：5 秒で窓の様子を書き、12 秒で終わる（その間に頼みの時間切れも起きる）
	test := os.Getenv("HANDS_SWITCH_TEST")
	start, reported := time.Now(), false
	for {
		a.tick()
		if test != "" && !reported && time.Since(start) > 5*time.Second {
			a.mu.Lock()
			shown := a.shown
			a.mu.Unlock()
			winReport(test, shown)
			if os.Getenv("HANDS_SWITCH_PANEL") != "" { // 動かしたあと中身の高さが変わっても、その場所を守るか
				winTestMove(200, 60)
				a.Fit(a.panelHeight() + 40)
				winReport(test+".moved", shown)
			}
			reported = true
		}
		if test != "" && time.Since(start) > 12*time.Second {
			a.Quit() // quit を立ててから（立てないと閉じる前の確かめで隠すだけになる）
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func (a *App) tick() {
	if names := expireModes(); len(names) > 0 {
		a.say(strings.Join(names, "・") + "：30 分使わなかったのでオフにしました")
	}
	if winIsFront() {
		a.mu.Lock()
		a.frontAt = time.Now()
		a.mu.Unlock()
	}
	a.mu.Lock()
	if a.ask == nil {
		if p, others := nextRequest(); p != nil {
			a.ask, a.others, a.askAt, a.askFit = p, others, time.Now(), 0
			a.mu.Unlock()
			a.place()
			playSound()
			go a.remoteAsk(p)
			a.mu.Lock()
		}
	} else {
		if p := a.ask; !p.Notified && notifyNow(sessionLocked(), time.Since(a.askAt), inputIdle()) {
			p.Notified = true
			go a.remoteNotify(p)
		}
		a.others = countRequests()
		if time.Now().After(a.ask.Deadline) {
			p := a.ask
			a.ask = nil
			a.mu.Unlock()
			logAsk(p, "timeout")
			writeAnswer(p.Kind, "timeout")
			go a.remoteDone(p.ID, "timeout", "auto")
			a.place()
			a.mu.Lock()
		}
	}
	a.mu.Unlock()
	devs := devViews()
	allow := allowLeft() > 0
	t := strongest(devs, allow) + "|" + trayTip(devs, allow)
	if t != a.tray {
		a.tray = t
		traySet(trayTip(devs, allow), strongest(devs, allow))
	}
}

// place：今出すべき形（頼み・スイッチ・隠す）に窓を合わせる
func (a *App) place() {
	a.mu.Lock()
	want := "hide"
	switch {
	case a.ask != nil:
		want = "ask"
	case a.panel:
		want = "panel"
	}
	if want == a.shown {
		a.mu.Unlock()
		return
	}
	a.shown = want
	a.mu.Unlock()
	switch want {
	case "ask":
		// 真ん中・いちばん前。フォーカスは取らない（打っているキーが窓に入らないように）
		// 題名を変える：LIVE の窓は「claude-hands SWITCH」が見えている間だけ隠れる（頼みの窓のときは隠れない）
		runtime.WindowSetTitle(a.ctx, askTitle)
		winPlaceCenter(askW, askH)
		winTopmost(true)
		winShow(false)
	case "panel":
		runtime.WindowSetTitle(a.ctx, title)
		winTopmost(false)
		winPlacePanel(panelW, a.panelHeight())
		winShow(true)
	default:
		winTopmost(false)
		winHide()
	}
}

// ---- 画面から呼ぶもの ----

// State：画面が 0.5 秒ごとに読む
func (a *App) State() View {
	devs := devViews()
	v := View{Devs: devs, AllowSecs: int(allowLeft().Seconds()), Live: liveView(devs), Version: version, Auto: readAuto(), Phone: phoneView(), Docked: winDocked()}
	v.Last = v.Live.Last
	a.mu.Lock()
	v.Ask = askView(a.ask, a.others)
	if a.msg != "" && time.Since(a.msgAt) < 8*time.Second {
		v.Msg = a.msg
	}
	a.mu.Unlock()
	return v
}

func (a *App) say(s string) {
	a.mu.Lock()
	a.msg, a.msgAt = s, time.Now()
	a.mu.Unlock()
}

// ShowPanel：スイッチの窓を出す（通知領域を押した・ショートカットを開いた）
func (a *App) ShowPanel() {
	a.mu.Lock()
	a.panel = true
	a.shown = "" // 出し直す（隠れていた・後ろに回っていた）
	a.mu.Unlock()
	a.place()
}

func (a *App) panelHeight() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.fitH >= 200 && a.fitH <= 900 {
		return a.fitH
	}
	return panelH
}

// Fit：画面が中身の高さを知らせる。スイッチの窓を出しているなら、その高さにする（下の帯がいつも窓の下にぴったり）
func (a *App) Fit(h int) {
	a.mu.Lock()
	if h == a.fitH {
		a.mu.Unlock()
		return
	}
	a.fitH = h
	shown := a.shown
	a.mu.Unlock()
	if shown == "panel" {
		winPlacePanel(panelW, a.panelHeight())
	}
}

// FitAsk：頼みの窓の中身の高さ（説明の長さで変わる）。真ん中のまま高さだけ合わせる
func (a *App) FitAsk(h int) {
	if h < 240 || h > 640 {
		return
	}
	a.mu.Lock()
	same := h == a.askFit || a.shown != "ask"
	if !same {
		a.askFit = h
	}
	a.mu.Unlock()
	if !same {
		winPlaceCenter(askW, h)
	}
}

// TogglePanel：右下のアイコンを押した。見えていて前にあるなら隠す・後ろや隠れているなら前に出す
func (a *App) TogglePanel() {
	a.mu.Lock()
	hide := a.shown == "panel" && time.Since(a.frontAt) < 900*time.Millisecond // 押すと前の窓がタスクバーに移るので、直前まで前だったかを見る
	a.mu.Unlock()
	if hide {
		a.HidePanel()
	} else {
		a.ShowPanel()
	}
}

func (a *App) HidePanel() {
	a.mu.Lock()
	a.panel = false
	a.mu.Unlock()
	winForgetPlace() // 次に出すときは右下から
	a.place()
}

func (a *App) Minimise() { runtime.WindowMinimise(a.ctx) }

func (a *App) Quit() {
	a.mu.Lock()
	a.quit = true
	a.mu.Unlock()
	trayStop()
	runtime.Quit(a.ctx)
}

// SetMode：スイッチを切り替える（カオルが押した）
func (a *App) SetMode(key, mode string) string {
	if err := setMode(key, mode); err != nil {
		a.say(err.Error())
		return err.Error()
	}
	return ""
}

// setMode：mode.txt を書く。PC とブラウザは同じ常駐役（pc-agent.exe）なので、オンなら動かす（両方オフで常駐役は自分で終わる）
func setMode(key, mode string) error {
	d, ok := deviceOf(key)
	if !ok || (mode != "off" && mode != "view" && mode != "operate") {
		return errorf("知らない切り替え（%s・%s）", key, mode)
	}
	exe := filepath.Join(devkit(), "pc-agent", "pc-agent.exe")
	if key != "iphone" && mode != "off" {
		if _, err := os.Stat(exe); err != nil {
			return errorf("pc-agent.exe がありません。先に pc-setup.bat を実行してください")
		}
	}
	if err := writeMode(d.Dir, mode); err != nil {
		return errorf("切り替えられませんでした（%v）", err)
	}
	if key != "iphone" && mode != "off" && !agentRunning() {
		if err := startAgent(exe); err != nil {
			return errorf("常駐役を起動できませんでした（%v）", err)
		}
	}
	return nil
}

// SetAuto：AUTO（見張り）を入れる・切る
func (a *App) SetAuto(on bool) string {
	if err := writeAuto(on); err != nil {
		a.say("切り替えられませんでした（" + err.Error() + "）")
		return err.Error()
	}
	if on {
		a.say("AUTO（見張り）を入れました。動くのはスイッチが入っている間だけです")
	}
	return ""
}

// AllOff：全部オフ（AUTO も）
func (a *App) AllOff() string {
	for _, d := range devices() {
		if _, err := os.Stat(d.Dir); err == nil {
			_ = writeMode(d.Dir, "off")
		}
	}
	if readAuto() {
		_ = writeAuto(false)
	}
	a.say("全部のスイッチをオフにしました")
	return ""
}

// AllowNow：ALLOW を 10 分（UAC を通る。Claude には押せない）
func (a *App) AllowNow() {
	go func() {
		if ok, why := grantAllow(); !ok {
			a.say("許可しませんでした（" + why + "）")
		}
	}()
}

// AllowCancel：ALLOW を取り消す
func (a *App) AllowCancel() {
	if err := cancelAllow(); err != nil {
		a.say("取り消せませんでした（" + err.Error() + "）")
		return
	}
	a.say("ALLOW を取り消しました")
}

// Answer：頼みの窓の［DENY］［ALLOW］
func (a *App) Answer(kind string, allow bool) string {
	a.mu.Lock()
	p := a.ask
	if p == nil || p.Kind != kind {
		a.mu.Unlock()
		return ""
	}
	if time.Since(a.askAt) < time.Second {
		a.mu.Unlock()
		return "" // 出た直後の押しまちがいは受け付けない
	}
	a.ask = nil
	a.mu.Unlock()
	defer a.place()
	if !allow {
		logAsk(p, "deny")
		writeAnswer(kind, "deny")
		go a.remoteDone(p.ID, "deny", "pc")
		return "断りました"
	}
	go a.remoteDone(p.ID, "allow", "pc") // PC の画面で答えた（スマホの頼みの表示を消す）
	undo, err := raiseModes(kind, setMode)
	if err != nil {
		logAsk(p, "deny（"+err.Error()+"）")
		writeAnswer(kind, "deny")
		a.say(err.Error())
		return err.Error()
	}
	if kindHasAllow(kind) {
		logAsk(p, "allow")
		writeAnswer(kind, "allow")
		go func() {
			if ok, why := grantAllow(); !ok {
				undo()
				logAsk(p, "deny（"+why+"）")
				writeAnswer(kind, "deny")
				a.say("許可しませんでした（" + why + "）")
			}
		}()
		return "許可しました（UAC が出ます）"
	}
	logAsk(p, "allow")
	writeAnswer(kind, "allow")
	return "許可しました"
}
