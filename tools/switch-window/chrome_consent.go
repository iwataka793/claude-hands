package main

// カオルの Chrome の「リモート デバッグを許可しますか？」に、この窓とスマホ（HandsKey）で答える（2026-12-21）。
//
// Chrome 144 からの自動接続では、道具（pc-agent）がカオルの Chrome につなぐと、Chrome が自分の窓に確認を出す。
// Claude モード（画面が消えてロック中）ではカオルが PC で押せないので、道具は「chrome-debug」の頼みを置き、
// カオルが窓かスマホで［許可］すると、この窓が Chrome の［許可する］を押す。Claude の道具は押さない（押せない）。
//
// 押す前に確かめること（chrome_consent_windows.go の台本）：
//   - Chrome のデバッグの口（DevToolsActivePort）へ今つないでいるのが、claude-hands の常駐役（devkit\pc-agent\pc-agent.exe）だけ
//     （ほかのプログラムがつないでいたら押さない。どのプログラムの頼みかは Chrome の確認には出ないため）
//   - 確認の窓は、その口で待っている Chrome（カオルの Chrome）の中の「リモート デバッグを許可しますか？」だけ
// 断る・時間切れは［キャンセル］を押す（出しっぱなしにしない）。

import "fmt"

// answerChrome：chrome-debug の頼みに答える（窓・スマホのどちらからも）。返事は押せたかどうかで書く
func (a *App) answerChrome(p *pending, allow bool, by string) {
	if !allow {
		// 先に返事を書いてから［キャンセル］（道具が「つなぐのを断られた」より先に「カオルが断った」を読めるように）
		logAskBy(p, "deny", by)
		writeAnswer(p.Kind, "deny")
		go sendPhone(phoneDone{T: "done", ID: p.ID, Answer: "deny", By: byKey(by)})
		_, _ = chromeConsent(false)
		return
	}
	n, err := chromeConsent(true)
	switch {
	case err != nil:
		logAskBy(p, "deny（"+err.Error()+"）", by)
		writeAnswer(p.Kind, "deny")
		a.say("Chrome の［許可する］を押せませんでした（" + err.Error() + "）")
		go sendPhone(phoneDone{T: "done", ID: p.ID, Answer: "deny", By: byKey(by)})
		go sendPhone(map[string]any{"t": "result", "re": p.ID, "ok": false, "msg": "Chrome の［許可する］を押せなかった：" + err.Error()})
		return
	}
	logAskBy(p, fmt.Sprintf("allow（Chrome の確認 %d 個に［許可する］）", n), by)
	writeAnswer(p.Kind, "allow")
	go sendPhone(phoneDone{T: "done", ID: p.ID, Answer: "allow", By: byKey(by)})
}

func byKey(by string) string {
	if by == "カオル（スマホ）" {
		return "phone"
	}
	return "pc"
}
