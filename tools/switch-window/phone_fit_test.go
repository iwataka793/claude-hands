package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// 様子は、いつでも中継の 1 通の上限（4,096 バイト）に入る（2026-12-30：超えるとスマホが読めない）
func TestFitStatus(t *testing.T) {
	h := t.TempDir()
	t.Setenv("USERPROFILE", h)
	t.Setenv("HOME", h)
	_ = os.MkdirAll(doneDir(), 0o755)
	base := func() phoneStatus {
		return phoneStatus{T: "status", Re: "abcdefghijkl", At: 1, Devs: []DevView{{Key: "iphone", Name: "iPhone", JP: "iPhone", Mode: "view", Left: 30}, {Key: "pc", Name: "PC", JP: "PC", Mode: "view", Left: 30}, {Key: "browser", Name: "WEB", JP: "ブラウザ", Mode: "off"}},
			Live: LiveView{Title: strings.Repeat("作", 40), Last: "pc_powershell · 1 分前"}, Version: "0.1.132+0880702", Budget: 200}
	}

	// 今日と同じ大きさ（2,630 バイト）の記録：直す前は超え、直したあとは入る。題名と手の数は残る
	head := "DONE：段階1：ショートカットの更新する所を替えて確かめる（12-30 13:26〜15:21）\n手の数：40\n変えたファイル：3\n"
	body := head
	for i := 0; len(body) < 2620; i++ {
		body += fmt.Sprintf("・PowerShell の命令を動かした（%d 回目）\n", i)
	}
	_ = os.WriteFile(filepath.Join(doneDir(), "20261230-132604.txt"), []byte(body), 0o644)
	_ = os.WriteFile(filepath.Join(doneDir(), "20261230-132604.json"), []byte(`{"id":"20261230-132604"}`), 0o644)
	st := base()
	st.Done = doneForPhone()
	if st.Done == nil || len(st.Done.Report) < 2000 {
		t.Fatalf("DONE が読めない：%+v", st.Done)
	}
	t.Logf("直す前 %d バイト（記録 %d バイト）", sealedLen(&st), len(body))
	if sealedLen(&st) <= phoneMaxBytes {
		t.Fatal("今日の大きさで上限を超えていない＝原因の見立てが違う")
	}
	fitStatus(&st)
	t.Logf("直したあと %d バイト", sealedLen(&st))
	if sealedLen(&st) > phoneMaxBytes || !strings.Contains(st.Done.Report, "続きは PC の窓で") || len(st.Done.Summary) == 0 || !strings.HasPrefix(st.Done.Title, "段階1") {
		t.Fatalf("入らない・残るはずの物が無い：%+v", st.Done)
	}
	s, err := seal("ABCD-EFGH-JKLM-NPQR", &st)
	if err != nil || len(s) != sealedLen(&st) {
		t.Fatalf("測った大きさが本物と違う：%d と %d（%v）", len(s), sealedLen(&st), err)
	}

	// 小さい様子は変えない
	st = base()
	st.Done = &phoneDoneView{ID: "a", Title: "短い", Report: "短い記録"}
	fitStatus(&st)
	if st.Done.Report != "短い記録" {
		t.Fatal("短いのに変えた")
	}

	// 全部が長いとき：もとの値を変えずに、入る大きさにする。TRY の行を省いたことが文で分かる
	st = base()
	st.Msg = strings.Repeat("結", 600)
	st.Done = &phoneDoneView{ID: "a", Title: strings.Repeat("題", 200), Report: strings.Repeat("記", 3000), Summary: []string{strings.Repeat("数", 100)}}
	tr := &phoneTry{ID: "t", File: "a.ps1"}
	for i := 0; i < 100; i++ {
		tr.Rows = append(tr.Rows, phoneTryRow{Text: "増えた：~\\devkit\\" + strings.Repeat("名", 30), Lines: []string{strings.Repeat("行", 160)}})
	}
	st.Try = tr
	st.Check = &phoneCheck{Notes: []string{strings.Repeat("知", 300), strings.Repeat("知", 300)}}
	fitStatus(&st)
	if n := sealedLen(&st); n > phoneMaxBytes {
		t.Fatalf("入らない：%d", n)
	}
	if len(tr.Rows) != 100 || tr.Rows[0].Lines == nil {
		t.Fatal("もとの TRY を変えた")
	}
	if last := st.Try.Rows[len(st.Try.Rows)-1].Text; !strings.Contains(last, "PC の窓") {
		t.Fatal("省いたことが出ない：" + last)
	}
}
