package main

// スマホ（HandsKey）を PC の窓と同じにする分のうち、窓（App）とつなぐ所。中身は phone_core.go（変えるときの説明もそちら）

import (
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ---- スマホからの命令（cmdFromPhone から） ----

// moreCmd：足した命令。扱ったら true
func (a *App) moreCmd(m phoneMsg, reply func(bool, string), signed func() bool) bool {
	switch m.Cmd {
	case "watch": // HandsKey を開いたとき（害がない）：開く URL を教わり、様子を返す。12-19 の夕方は開いている間 60 秒ごとに
		// 送らせて、変わるたびに様子を送っていたが、中継の 1 日 250 通を使い切ったのでやめた
		if m.Arg != "" && !setPhoneClick(m.Arg) {
			logPhone("開く URL の形が違うので使わない", nil)
		}
		a.sendStatusRes(m.N, nil, "")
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

// tellClaudeOn：Claude モードに入り終わったら、様子を 1 回だけスマホへ（開いたままの HandsKey のボタンが SLEEP に変わる）
func (a *App) tellClaudeOn() {
	for i := 0; i < 60; i++ {
		time.Sleep(2 * time.Second)
		if claudeOn(time.Now()) {
			a.sendStatus("")
			return
		}
	}
}
