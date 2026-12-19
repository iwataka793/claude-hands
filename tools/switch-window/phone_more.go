package main

// スマホ（HandsKey）を PC の窓と同じにする分のうち、窓（App）とつなぐ所。中身は phone_core.go（変えるときの説明もそちら）

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ---- 様子をすぐ送る（スマホが見ている間だけ。ntfy の回数を使いすぎない） ----

const (
	watchFor  = 150 * time.Second // スマホの「見ている」が届いてから、変わったら送る長さ（スマホは開いている間 60 秒ごとに送る）
	pushEvery = 4 * time.Second   // 続けて送るときの間
	pushCheck = 2 * time.Second   // 変わったかを見る間
)

// statusKey：変わったら送る中身（時刻や「何分前」は入れない。変わり続けるので）
func (a *App) statusKey() string {
	var b strings.Builder
	for _, d := range devViews() {
		b.WriteString(d.Key + "=" + d.Mode + ";")
	}
	fmt.Fprintf(&b, "allow=%v;auto=%v;", allowLeft() > 0, readAuto())
	_, at := lastActionAt()
	lv := liveView(devViews())
	fmt.Fprintf(&b, "live=%v|%s|%d;", lv.Live, lv.Title, at.Unix())
	if t := tryForPhone(); t != nil {
		b.WriteString("try=" + t.ID + ";")
	}
	b.WriteString("done=" + newestDone() + ";")
	if c := checkForPhone(); c != nil {
		fmt.Fprintf(&b, "check=%s|%v|%d;", c.When, c.Closed, len(c.Notes))
	}
	a.mu.Lock()
	if a.ask != nil {
		b.WriteString("ask=" + a.ask.ID)
	}
	a.mu.Unlock()
	return b.String()
}

// phoneTick：窓の見回り（0.5 秒ごと）から呼ぶ。スマホが見ている間、様子が変わったら送る
func (a *App) phoneTick() {
	if !phoneOn() {
		return
	}
	rs.mu.Lock()
	watching := time.Now().Before(rs.watchUntil)
	due := time.Since(rs.checkedAt) >= pushCheck
	rs.mu.Unlock()
	if !watching || !due {
		return
	}
	k := a.statusKey()
	rs.mu.Lock()
	rs.checkedAt = time.Now()
	send := k != rs.lastKey && time.Since(rs.pushedAt) >= pushEvery
	rs.mu.Unlock()
	if send {
		go a.sendStatus("")
	}
}

// ---- スマホからの命令（cmdFromPhone から） ----

// moreCmd：足した命令。扱ったら true
func (a *App) moreCmd(m phoneMsg, reply func(bool, string), signed func() bool) bool {
	switch m.Cmd {
	case "watch": // 開いている間の合図（害がない）。様子もすぐ送る
		rs.mu.Lock()
		rs.watchUntil = time.Now().Add(watchFor)
		rs.mu.Unlock()
		if m.Arg != "" && !setPhoneClick(m.Arg) {
			logPhone("開く URL の形が違うので使わない", nil)
		}
		a.sendStatus(m.N)
	case "allow-now":
		if !signed() {
			return true
		}
		ok, why := phoneAllow(m)
		logPhone("ALLOW 10 分（スマホ）", map[string]any{"ok": ok})
		if !ok {
			reply(false, "ALLOW を書けなかった："+why)
			return true
		}
		reply(true, "ALLOW を 10 分出しました")
	case "auto":
		on := m.Arg == "on"
		if on && !signed() {
			return true
		}
		if err := writeAuto(on); err != nil {
			reply(false, "切り替えられなかった："+err.Error())
			return true
		}
		logPhone("AUTO（スマホ）", map[string]any{"on": on})
		if on {
			reply(true, "AUTO（見張り）を入れました。動くのはスイッチが入っている間だけです")
		} else {
			reply(true, "AUTO（見張り）を切りました")
		}
	case "try":
		action, id, _ := strings.Cut(m.Arg, ":")
		if action != "apply" && action != "discard" {
			reply(false, "知らない TRY の命令")
			return true
		}
		if !signed() {
			return true
		}
		s := loadTry()
		if s == nil || s.Status != "waiting" || s.ID != id {
			reply(false, "その試しはもう返事待ちではありません")
			return true
		}
		sig := trySig(s.ID, action)
		if sig == "" {
			reply(false, "合言葉（request.key）が読めないので頼めません。pc-setup.bat を動かしてください")
			return true
		}
		go func() {
			txt, ok := callAgent("pc_try", map[string]any{"action": action, "id": s.ID, "sig": sig, "by": "カオル（スマホ）"})
			logPhone("TRY（スマホ）", map[string]any{"action": action, "id": s.ID, "ok": ok})
			reply(ok, cut(txt, 600))
		}()
	case "undo":
		if !signed() {
			return true
		}
		if m.Arg == "" || m.Arg != newestDone() {
			reply(false, "戻す作業が見つかりません（いちばん新しい DONE だけ戻せます）")
			return true
		}
		go func() {
			txt, ok := callAgent("hands", map[string]any{"action": "undo", "task": m.Arg, "by": "カオル（スマホ）"})
			logPhone("UNDO（スマホ）", map[string]any{"task": m.Arg, "ok": ok})
			reply(ok, cut(txt, 600))
		}()
	case "check-close": // PC の CHECK の［閉じる］と同じ（害がない）
		_ = os.MkdirAll(filepath.Dir(checkClosedFile()), 0o755)
		err := os.WriteFile(checkClosedFile(), []byte(time.Now().Format("2006-01-02")), 0o644)
		reply(err == nil, "CHECK を閉じました（今日はもう出ません）")
	default:
		return false
	}
	return true
}
