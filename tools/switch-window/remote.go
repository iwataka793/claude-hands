package main

// スマホ（HandsKey）とのやりとりのネットの部分と、窓とのつなぎ。中身の決まりは remote_core.go。
// 中継は ntfy.sh：q（PC→スマホ：頼み・終わり・様子。暗号）・a（スマホ→PC：返事・命令。暗号）・n（通知。ntfy のアプリで受ける。短い文だけ）

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type pairOffer struct {
	Pub  string
	Name string
	FP   string
	At   time.Time
}

type remoteState struct {
	mu     sync.Mutex
	seen   seenSet
	offer  *pairOffer
	conn   string // つながりの様子（窓に出す）
	lastID string // 最後に読んだ ntfy の番号（つなぎ直しで続きから読む）
}

var rs remoteState

var httpc = &http.Client{Timeout: 15 * time.Second}

func init() {
	agentUp = agentRunning
	phoneOn = func() bool { return phonePub() != "" && readRemoteConf().Code != "" }
}

// errSkip：中継の残りが少ない・上限なので送らなかった（記録は skipLog で間引く）
type errSkip string

func (e errSkip) Error() string { return string(e) }

func ntfyPost(topic, body string, hdr map[string]string, prio int) error {
	if why := budget.allow(prio, time.Now()); why != "" {
		return errSkip(why)
	}
	req, err := http.NewRequest("POST", ntfyBase+"/"+topic, strings.NewReader(body))
	if err != nil {
		return err
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	budget.observe(resp.StatusCode, rateHeader(resp.Header), resp.Header.Get("Retry-After"), time.Now())
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("ntfy %d", resp.StatusCode)
	}
	return nil
}

// askBudget：残りがまだ分からないとき（窓を開き直した直後など）だけ、中継に聞く。聞けなくても様子は送る
func askBudget() {
	if l, _ := budget.view(); l >= 0 {
		return
	}
	resp, err := (&http.Client{Timeout: 4 * time.Second}).Get(ntfyBase + "/v1/account")
	if err != nil {
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return
	}
	if b, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10)); err == nil {
		budget.learn(b)
	}
}

// sendPhone：暗号にして q に送る（スマホの承認アプリが読む）。頼み・終わり・結果など、操作に要るもの
func sendPhone(v any) { sendPhoneP(v, prioMust) }

// skipLog：送らなかった・送れなかったの記録を間引く（上限に当たると何十行も並んでいた。12-19）
var skipAt time.Time

func logSendErr(what string, err error) {
	if _, ok := err.(errSkip); ok || strings.Contains(err.Error(), "429") {
		rs.mu.Lock()
		quiet := time.Since(skipAt) < 10*time.Minute
		if !quiet {
			skipAt = time.Now()
		}
		rs.mu.Unlock()
		if quiet {
			return
		}
	}
	logPhone(what, map[string]any{"err": err.Error()})
}

func sendPhoneP(v any, prio int) {
	c := readRemoteConf()
	if c.Code == "" {
		return
	}
	s, err := seal(c.Code, v)
	if err != nil {
		return
	}
	if err := ntfyPost(topicOf(c.Code, "q"), s, nil, prio); err != nil {
		logSendErr("送れなかった", err)
	}
}

// notifyPhone：通知（n）。中身は短い文だけ（何を・誰の頼みか）。理由などは暗号の q にだけ載せる
func notifyPhone(title, msg string, prio string) {
	c := readRemoteConf()
	if c.Code == "" || phonePub() == "" {
		return
	}
	h := map[string]string{"Title": title, "Click": phoneClickURL(), "Tags": "key"}
	if prio != "" {
		h["Priority"] = prio
	}
	if err := ntfyPost(topicOf(c.Code, "n"), msg, h, prioNotify); err != nil {
		logSendErr("通知を送れなかった", err)
	}
}

// remoteLoop：a の話題を読み続ける（ntfy の JSON の流れ。つながらなければ間を空けてつなぎ直す）
func (a *App) remoteLoop() {
	wait := 5 * time.Second
	for {
		c := readRemoteConf()
		if c.Code == "" {
			rs.setConn("")
			time.Sleep(5 * time.Second)
			continue
		}
		err := a.remoteStream(c.Code)
		if err != nil {
			rs.setConn("つながらない（" + cut(err.Error(), 60) + "）")
			time.Sleep(wait)
			if wait < time.Minute {
				wait *= 2
			}
			continue
		}
		wait = 5 * time.Second
	}
}

func (s *remoteState) setConn(v string) {
	s.mu.Lock()
	s.conn = v
	s.mu.Unlock()
}

func (a *App) remoteStream(code string) error {
	rs.mu.Lock()
	since := rs.lastID
	rs.mu.Unlock()
	if since == "" {
		since = "2m"
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", ntfyBase+"/"+topicOf(code, "a")+"/json?since="+since, nil)
	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("ntfy %d", resp.StatusCode)
	}
	rs.setConn("つながっている")
	// 2 分なにも来なければ（ntfy は 45 秒ごとに keepalive を送る）切ってつなぎ直す。合言葉が変わったときも
	alive := make(chan struct{}, 1)
	go func() {
		t := time.NewTimer(2 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-alive:
				t.Reset(2 * time.Minute)
			case <-t.C:
				cancel()
				return
			case <-ctx.Done():
				return
			}
			if readRemoteConf().Code != code {
				cancel()
				return
			}
		}
	}()
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64<<10), 64<<10)
	for sc.Scan() {
		select {
		case alive <- struct{}{}:
		default:
		}
		var ev struct {
			ID      string `json:"id"`
			Event   string `json:"event"`
			Message string `json:"message"`
		}
		if json.Unmarshal(sc.Bytes(), &ev) != nil || ev.Event != "message" {
			continue
		}
		rs.mu.Lock()
		rs.lastID = ev.ID
		rs.mu.Unlock()
		a.fromPhone(code, ev.Message)
	}
	if err := sc.Err(); err != nil && ctx.Err() == nil {
		return err
	}
	return nil
}

// fromPhone：スマホから来た 1 通
func (a *App) fromPhone(code, body string) {
	pt, err := openBox(code, body)
	if err != nil {
		logPhone("読めない（合言葉が違う）", nil)
		return
	}
	var m phoneMsg
	if json.Unmarshal(pt, &m) != nil {
		return
	}
	now := time.Now()
	switch m.T {
	case "pair":
		// 自分の鍵で署名してあること（その鍵を持っている）を確かめてから、窓に「登録しますか？」を出す。決めるのはカオル（指紋を見比べて UAC）
		at := time.UnixMilli(m.At)
		if !sigOK(m.Pub, m) || now.Sub(at) > phoneMaxAge {
			logPhone("登録の頼みを捨てた（署名か時刻が合わない）", nil)
			return
		}
		fp := fingerprint(m.Pub)
		rs.mu.Lock()
		rs.offer = &pairOffer{Pub: m.Pub, Name: cut(m.Name, 30), FP: fp, At: now}
		rs.mu.Unlock()
		logPhone("登録の頼みが来た", map[string]any{"fp": fp})
		a.ShowPanel()
	case "answer":
		// 断るだけは署名なしでも受け付ける（害がない。スマホで Face ID を待たずに断れる）。許可は必ず署名
		if m.Answer == "deny" && m.Sig == "" && m.ID != "" {
			a.answerFromPhone(m)
			return
		}
		if why := checkSigned(phonePub(), m, now, &rs.seen); why != "" {
			logPhone("返事を捨てた（"+why+"）", map[string]any{"id": m.ID, "kind": m.Kind})
			sendPhone(map[string]any{"t": "result", "re": m.ID, "ok": false, "msg": "PC が受け付けなかった：" + why})
			return
		}
		a.answerFromPhone(m)
	case "cmd":
		a.cmdFromPhone(m, now)
	}
}

func (a *App) cmdFromPhone(m phoneMsg, now time.Time) {
	// 結果は様子と 1 通にまとめる（中継の通数を減らす。12-19）
	reply := func(ok bool, msg string) { a.sendStatusRes(m.N, &ok, msg) }
	signed := func() bool {
		if why := checkSigned(phonePub(), m, now, &rs.seen); why != "" {
			logPhone("命令を捨てた（"+why+"）", map[string]any{"cmd": m.Cmd, "arg": m.Arg})
			sendPhone(map[string]any{"t": "result", "re": m.N, "ok": false, "msg": "PC が受け付けなかった：" + why})
			return false
		}
		return true
	}
	switch m.Cmd {
	case "status": // 害がないので署名なしで受け付ける（合言葉で暗号にはなっている）
		a.sendStatusRes(m.N, nil, "")
	case "all-off":
		a.AllOff()
		logPhone("全部オフ（スマホ）", nil)
		reply(true, "全部オフにしました")
	case "allow-cancel":
		err := cancelAllow()
		logPhone("ALLOW を取り消し（スマホ）", nil)
		reply(err == nil, "ALLOW を取り消しました")
	case "mode":
		dev, mode, _ := strings.Cut(m.Arg, ":")
		if mode != "off" && !signed() {
			return
		}
		if err := setMode(dev, mode); err != nil {
			reply(false, err.Error())
			return
		}
		logPhone("スイッチ（スマホ）", map[string]any{"arg": m.Arg})
		reply(true, "切り替えました")
	case "claude-mode":
		if !signed() {
			return
		}
		logPhone("Claude モード（スマホ）", nil)
		if err := runClaudeMode(); err != nil {
			reply(false, "Claude モードを始められなかった："+err.Error())
			return
		}
		reply(true, "Claude モードを始めました（アプリを閉じて、画面を消します）")
		go a.tellClaudeOn()
	case "sleep":
		if !signed() {
			return
		}
		ok, msg := claudeSleep(12 * time.Second)
		logPhone("スリープ（スマホ）", map[string]any{"ok": ok})
		reply(ok, msg)
	default:
		if !a.moreCmd(m, reply, signed) {
			logPhone("知らない命令", map[string]any{"cmd": m.Cmd})
			reply(false, "PC の窓が知らない命令です（PC の窓を新しくしてください）")
		}
	}
}

// answerFromPhone：スマホの［許可］［断る］。窓で押したのと同じことをする（記録の by はスマホ）
func (a *App) answerFromPhone(m phoneMsg) {
	a.mu.Lock()
	p := a.ask
	if p == nil || p.ID != m.ID || p.Kind != m.Kind {
		a.mu.Unlock()
		logPhone("返事が来たが、その頼みはもう無い", map[string]any{"id": m.ID})
		sendPhone(map[string]any{"t": "result", "re": m.ID, "ok": false, "msg": "その頼みはもう終わっていました"})
		return
	}
	a.ask = nil
	a.mu.Unlock()
	defer a.place()
	const by = "カオル（スマホ）"
	if m.Answer != "allow" {
		logAskBy(p, "deny", by)
		writeAnswer(p.Kind, "deny")
		go sendPhone(phoneDone{T: "done", ID: p.ID, Answer: "deny", By: "phone"})
		return
	}
	// まとめた頼みは、先にスイッチを入れてから ALLOW（スイッチを切り替えると ALLOW は取り消しになるため）
	undo, err := raiseModes(p.Kind, setMode)
	if err != nil {
		logAskBy(p, "deny（"+err.Error()+"）", by)
		writeAnswer(p.Kind, "deny")
		go sendPhone(phoneDone{T: "done", ID: p.ID, Answer: "deny", By: "phone"})
		return
	}
	if kindHasAllow(p.Kind) {
		ok, why := phoneAllow(m)
		if !ok {
			undo()
			logAskBy(p, "deny（"+why+"）", by)
			writeAnswer(p.Kind, "deny")
			a.say("スマホの ALLOW を書けませんでした（" + why + "）")
			go sendPhone(phoneDone{T: "done", ID: p.ID, Answer: "deny", By: "phone"})
			go sendPhone(map[string]any{"t": "result", "re": p.ID, "ok": false, "msg": "ALLOW を書けなかった：" + why})
			return
		}
		logAskBy(p, "allow", by)
		writeAnswer(p.Kind, "allow")
		go sendPhone(phoneDone{T: "done", ID: p.ID, Answer: "allow", By: "phone"})
		return
	}
	logAskBy(p, "allow", by)
	writeAnswer(p.Kind, "allow")
	go sendPhone(phoneDone{T: "done", ID: p.ID, Answer: "allow", By: "phone"})
}

// phoneAllow：スマホの許可で ALLOW を書く。返事をファイルに置き、管理者の仕事（\claude-hands\PhoneAllow）を起こす。
// 管理者の仕事は自分でもう一度署名を確かめてから allow.txt を書く
func phoneAllow(m phoneMsg) (bool, string) {
	f := filepath.Join(requestDir(), "phone-allow.json")
	b, _ := json.Marshal(m)
	if err := os.WriteFile(f, b, 0o644); err != nil {
		return false, "返事を置けない"
	}
	before := mtime(filepath.Join(allowDir(), "allow.txt"))
	if err := runPhoneAllowTask(); err != nil {
		return false, "管理者の仕事を起こせない（" + err.Error() + "。pc-setup.bat をやり直す）"
	}
	for i := 0; i < 40; i++ {
		time.Sleep(500 * time.Millisecond)
		if t := mtime(filepath.Join(allowDir(), "allow.txt")); t.After(before) {
			_ = os.Remove(f)
			return true, ""
		}
	}
	_ = os.Remove(f)
	why := "20 秒たっても書かれない"
	if b, err := os.ReadFile(filepath.Join(filepath.Dir(keysDir()), "status", "phone-allow.txt")); err == nil {
		why += "（" + cut(strings.TrimSpace(string(b)), 80) + "）"
	}
	return false, why
}

// sendStatus：今の様子をスマホへ（聞かれていないもの。残りが少ないと送らない）
func (a *App) sendStatus(re string) { a.sendStatusP(re, nil, "", prioStatus) }

// sendStatusRes：スマホに聞かれた・命令の結果としての様子（ok・msg は命令の結果。操作に要るので最後まで送る）
func (a *App) sendStatusRes(re string, ok *bool, msg string) { a.sendStatusP(re, ok, msg, prioMust) }

func (a *App) sendStatusP(re string, ok *bool, msg string, prio int) {
	devs := devViews()
	st := phoneStatus{T: "status", Re: re, At: time.Now().UnixMilli(), Devs: devs, AllowSecs: int(allowLeft().Seconds()), Live: liveView(devs), Version: version,
		Auto: readAuto(), Try: tryForPhone(), Done: doneForPhone(), Check: checkForPhone()}
	if _, at := lastActionAt(); !at.IsZero() {
		st.LastAt = at.UnixMilli()
	}
	st.Ok, st.Msg = ok, msg
	askBudget()
	if l, r := budget.view(); l >= 0 {
		st.Budget = l
		if !r.IsZero() {
			st.BudgetReset = r.UnixMilli()
		}
	} else {
		st.Budget = -1
	}
	a.mu.Lock()
	if a.ask != nil {
		st.Asks = append(st.Asks, a.ask.ID)
	}
	a.mu.Unlock()
	if t := mtime(filepath.Join(devkit(), "claude-mode", "claude-mode.log")); !t.IsZero() {
		st.ClaudeAt = t.UnixMilli()
	}
	st.ClaudeOn = claudeOn(time.Now())
	fitStatus(&st) // 中継の上限（1 通 4,096 バイト）に入る大きさにする
	sendPhoneP(st, prio)
}

// remoteAsk：新しい頼みをスマホへ（暗号の中身と、短い通知）
func (a *App) remoteAsk(p *pending) {
	if !phoneOn() {
		return
	}
	v := askView(p, 0)
	sendPhone(phoneAsk{T: "ask", ID: p.ID, Kind: p.Kind, Head: v.Head, Target: v.Target, What: cut(p.What, 200), Why: cut(p.Why, 600),
		Task: cut(p.Task, 120), If: v.If, Until: p.Deadline.UnixMilli(), NoSig: p.Unsigned})
	logPhone("頼みをスマホへ", map[string]any{"id": p.ID, "kind": p.Kind})
}

// remoteNotify：頼みの通知（n）。出すときは notifyNow が決める（tick から）
func (a *App) remoteNotify(p *pending) {
	if !phoneOn() {
		return
	}
	head := askView(p, 0).Head
	prio := "high"
	if head == "ALLOW" {
		prio = "urgent"
	}
	notifyPhone("Claude の頼み · "+head, cut(p.What, 80), prio)
	logPhone("通知をスマホへ", map[string]any{"id": p.ID, "kind": p.Kind, "locked": sessionLocked()})
}

func (a *App) remoteDone(id, answer, by string) {
	if !phoneOn() || id == "" {
		return
	}
	sendPhone(phoneDone{T: "done", ID: id, Answer: answer, By: by})
}

// ---- 窓（PC の画面）から呼ぶもの ----

func phoneView() PhoneView {
	c := readRemoteConf()
	v := PhoneView{Code: showCode(c.Code)}
	if pub := phonePub(); pub != "" {
		v.Paired, v.FP = true, fingerprint(pub)
	}
	rs.mu.Lock()
	if rs.offer != nil && time.Since(rs.offer.At) < 10*time.Minute {
		v.OfferFP, v.OfferWho = rs.offer.FP, rs.offer.Name
	}
	v.Conn = rs.conn
	rs.mu.Unlock()
	return v
}

// PhoneNewCode：つなぐコードを作る（作り直すと、前のコードのスマホとはつながらなくなる）
func (a *App) PhoneNewCode() string {
	if err := writeRemoteConf(remoteConf{Code: newPairCode(), At: time.Now()}); err != nil {
		a.say("コードを書けませんでした（" + err.Error() + "）")
		return err.Error()
	}
	logPhone("つなぐコードを作った", nil)
	return ""
}

// PhoneRegister：来ている登録の頼みのスマホを登録する（UAC。keys\phone.pub を書く）
func (a *App) PhoneRegister() {
	rs.mu.Lock()
	o := rs.offer
	rs.mu.Unlock()
	if o == nil {
		return
	}
	go func() {
		if ok, why := registerPhonePub(o.Pub); !ok {
			a.say("登録しませんでした（" + why + "）")
			return
		}
		rs.mu.Lock()
		rs.offer = nil
		rs.mu.Unlock()
		logPhone("スマホを登録した", map[string]any{"fp": o.FP})
		a.say("スマホを登録しました（指紋 " + o.FP + "）")
		sendPhone(map[string]any{"t": "paired", "fp": o.FP})
		a.sendStatus("")
	}()
}

func (a *App) PhoneDiscard() {
	rs.mu.Lock()
	rs.offer = nil
	rs.mu.Unlock()
}

// ClaudeMode：Claude モード（アプリを閉じ、ロックして画面を消す。devkit\claude-mode\claude-mode.ps1）
func (a *App) ClaudeMode() string {
	if err := runClaudeMode(); err != nil {
		a.say("Claude モードを始められませんでした（" + err.Error() + "）")
		return err.Error()
	}
	return ""
}
