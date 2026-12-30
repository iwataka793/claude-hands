package main

// 中継（ntfy）は 1 通 4,096 バイトまで。超えると添付ファイルに変わり、スマホが読めずに捨てる
// （2026-12-30：長い DONE の記録で様子が丸ごと届かず、HandsKey が IDLE のままだった）。
// 様子を送る前に、暗号にしたあとの大きさを測り、入りきる所まで中身を短くする。短くしたことは文で出す

import (
	"encoding/json"
	"fmt"
)

const (
	phoneMaxBytes = 4096
	phoneSealOver = 12 + 16 // AES-GCM の使い捨ての番号と、確かめの印
)

// sealedLen：seal したあとの文字数（base64）
func sealedLen(v any) int {
	b, err := json.Marshal(v)
	if err != nil {
		return 0
	}
	return (len(b) + phoneSealOver + 2) / 3 * 4
}

// fitStatus：上限に入るまで、DONE の記録 → TRY の中身 → TRY の行 → CHECK の知らせ → 結果の文、の順に短くする
func fitStatus(st *phoneStatus) {
	fits := func() bool { return sealedLen(st) <= phoneMaxBytes }
	if fits() {
		return
	}
	if st.Done != nil {
		d := *st.Done // もとの値は変えない
		st.Done = &d
		full := []rune(d.Report)
		for n := len(full); n > 0 && !fits(); {
			n = n * 4 / 5
			d.Report = string(full[:n]) + "\n…（続きは PC の窓で）"
		}
		if !fits() {
			d.Report, d.Summary = "", nil
		}
		d.Title = cut(d.Title, 120)
	}
	if st.Try != nil && !fits() {
		t := *st.Try
		st.Try = &t
		rows := append([]phoneTryRow{}, t.Rows...)
		for i := range rows {
			rows[i].Lines = nil
		}
		t.Rows = rows
		t.Notes = append([]string{"長いので、入るファイルの中身はスマホに出していません。PC の窓で見てください"}, t.Notes...)
		for n := len(rows); n > 0 && !fits(); {
			n = n * 4 / 5
			t.Rows = append(append([]phoneTryRow{}, rows[:n]...), phoneTryRow{Text: fmt.Sprintf("ほか %d 行（PC の窓で見てください）", len(rows)-n)})
		}
	}
	if st.Check != nil && !fits() {
		c := *st.Check
		st.Check = &c
		if len(c.Notes) > 0 {
			c.Notes = []string{cut(c.Notes[0], 100), "続きは PC の窓で"}
		}
	}
	if !fits() {
		st.Msg = cut(st.Msg, 200)
	}
}
