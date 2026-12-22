package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// スマホに送る TRY・DONE・CHECK の中身と、開く URL の決まり（2026-12-19）
func TestPhoneViews(t *testing.T) {
	h := t.TempDir()
	t.Setenv("USERPROFILE", h)
	t.Setenv("HOME", h)
	hd := handsDir()
	_ = os.MkdirAll(filepath.Join(hd, "try"), 0o755)
	_ = os.MkdirAll(filepath.Join(hd, "done"), 0o755)
	_ = os.MkdirAll(filepath.Join(hd, "status"), 0o755)

	if tryForPhone() != nil || doneForPhone() != nil || checkForPhone() != nil {
		t.Fatal("何も無いのに出た")
	}

	_ = os.WriteFile(tryFile(), []byte(`{"id":"t1","path":"C:\\x\\a.ps1","status":"waiting","defender":"問題なし","items":[{"kind":"new","real":"C:\\x\\b.txt","lines":["1","2"]},{"kind":"deleted","real":"C:\\x\\c.txt"}],"runs":[{"exit":0}]}`), 0o644)
	tr := tryForPhone()
	if tr == nil || tr.ID != "t1" || len(tr.Rows) != 2 || tr.Rows[0].Lines[1] != "2" || !strings.Contains(tr.Counts, "増えた 1") {
		t.Fatalf("TRY の中身が違う：%+v", tr)
	}
	_ = os.WriteFile(tryFile(), []byte(`{"id":"t1","status":"applied"}`), 0o644)
	if tryForPhone() != nil {
		t.Fatal("返事待ちでない TRY が出た")
	}

	_ = os.WriteFile(filepath.Join(hd, "done", "20261219-1.txt"), []byte("DONE：古い（12-19 10:00）\n手の数：1\n"), 0o644)
	_ = os.WriteFile(filepath.Join(hd, "done", "20261219-2.txt"), []byte("\ufeffDONE：新しい作業（12-19 11:00）\r\n手の数：3\r\n戻すとき：x\r\n本文\r\n"), 0o644)
	d := doneForPhone()
	if d == nil || d.ID != "20261219-2" || d.Title != "新しい作業" || d.When != "12-19 11:00" || len(d.Summary) != 1 || strings.Contains(d.Report, "戻すとき") {
		t.Fatalf("DONE の中身が違う：%+v", d)
	}

	_ = os.WriteFile(filepath.Join(hd, "status", "capacity.txt"), []byte("時刻：2026-12-19 17:13\n知らせ：OneDrive の契約\n知らせ：なし\n"), 0o644)
	c := checkForPhone()
	if c == nil || len(c.Notes) != 1 || c.When != "2026-12-19 17:13" || c.Closed {
		t.Fatalf("CHECK の中身が違う：%+v", c)
	}
	_ = os.WriteFile(checkClosedFile(), []byte(time.Now().Format("2006-01-02")), 0o644)
	if c := checkForPhone(); c == nil || !c.Closed {
		t.Fatal("今日閉じたのに閉じていない")
	}
}

func TestPhoneClick(t *testing.T) {
	h := t.TempDir()
	t.Setenv("USERPROFILE", h)
	t.Setenv("HOME", h)
	good := "livecontainer://livecontainer-launch?bundle-name=io.github.iwataka793.handskey.app&container-folder-name=39306698-A966-4A57-BC91-9AFC1B13F205"
	if setPhoneClick(good) {
		t.Fatal("つなぐコードが無いのに書いた")
	}
	_ = writeRemoteConf(remoteConf{Code: "ABCDEFGHIJKLMNOP", At: time.Now()})
	if phoneClickURL() != clickURL {
		t.Fatal("教わる前は控えの URL")
	}
	for _, bad := range []string{"https://example.com", good + "&x=1", "livecontainer://livecontainer-launch?bundle-name=other.app", good + "\n"} {
		if setPhoneClick(bad) {
			t.Fatalf("形の違う URL を書いた：%q", bad)
		}
	}
	if !setPhoneClick(good) || phoneClickURL() != good {
		t.Fatal("正しい URL を使っていない")
	}
	if readRemoteConf().Code != "ABCDEFGHIJKLMNOP" {
		t.Fatal("つなぐコードが消えた")
	}
}

func TestNtfyBudget(t *testing.T) {
	now := time.Now()
	b := ntfyBudget{left: -1}
	if b.allow(prioNotify, now) != "" {
		t.Fatal("分からないときは送る")
	}
	b.observe(200, `"requests";r=59;t=5,"messages";r=40;t=1000`, "", now)
	if l, _ := b.view(); l != 40 {
		t.Fatalf("残りが読めない：%d", l)
	}
	if b.allow(prioNotify, now) == "" || b.allow(prioStatus, now) != "" || b.allow(prioMust, now) != "" {
		t.Fatal("40 通のとき：通知だけ止める")
	}
	b.observe(200, `"messages";r=10;t=1000`, "", now)
	if b.allow(prioStatus, now) == "" || b.allow(prioMust, now) != "" {
		t.Fatal("10 通のとき：様子も止め、操作は送る")
	}
	b.observe(429, `"requests";r=59;t=5,"messages";r=0;t=75202`, "75202", now)
	if b.allow(prioMust, now) == "" {
		t.Fatal("429 のあとも送ろうとした")
	}
	if b.allow(prioMust, now.Add(75203*time.Second)) != "" {
		t.Fatal("戻る時刻を過ぎても止めたまま")
	}
}

// 中継の本物の返事の形（12-22 に取った）：見出しが 2 行に分かれて来る
func TestNtfyBudgetTwoLines(t *testing.T) {
	now := time.Now()
	h := http.Header{}
	h.Add("RateLimit", `"requests";r=59;t=5`)
	h.Add("RateLimit", `"messages";r=232;t=9065`)
	b := ntfyBudget{left: -1}
	b.observe(200, rateHeader(h), "", now)
	if l, r := b.view(); l != 232 || !r.Equal(now.Add(9065*time.Second)) {
		t.Fatalf("2 行の見出しから残りが読めない：%d %v", l, r)
	}
	// まだ使っていないとき：t が付かない
	b = ntfyBudget{left: -1}
	b.observe(200, `"messages";r=250`, "", now)
	if l, r := b.view(); l != 250 || !r.IsZero() || b.allow(prioNotify, now) != "" {
		t.Fatalf("t の無い見出しが読めない：%d %v", l, r)
	}
}

func TestNtfyBudgetLearn(t *testing.T) {
	b := ntfyBudget{left: -1}
	for _, bad := range []string{"", "{}", `{"stats":{}}`, "<html>"} {
		if b.learn([]byte(bad)); b.left != -1 {
			t.Fatalf("分からない返事で残りが変わった：%q", bad)
		}
	}
	b.learn([]byte(`{"limits":{"messages":250},"stats":{"messages":21,"messages_remaining":229,"reset_at":1797984000}}`))
	if l, r := b.view(); l != 229 || r.Unix() != 1797984000 {
		t.Fatalf("残りを覚えていない：%d %v", l, r)
	}
	if b.learn([]byte(`{"stats":{"messages_remaining":1}}`)); b.left != 229 {
		t.Fatal("分かっている残りを上書きした")
	}
}

func TestNotifyNow(t *testing.T) {
	s := time.Second
	for _, c := range []struct {
		locked       bool
		waited, idle time.Duration
		want         bool
	}{
		{true, 0, 0, true},                  // ロック中・Claude モード：すぐ
		{false, 0, 10 * time.Minute, false}, // 触らずに画面を見ている：まず PC の窓だけ
		{false, 60 * s, 5 * s, false},       // PC で別のことをしている
		{false, 46 * s, 46 * s, true},       // 答えも操作もない：離れている
	} {
		if g := notifyNow(c.locked, c.waited, c.idle); g != c.want {
			t.Errorf("%+v → %v", c, g)
		}
	}
}

func TestClaudeSleep(t *testing.T) {
	h := t.TempDir()
	t.Setenv("USERPROFILE", h)
	t.Setenv("HOME", h)
	_ = os.MkdirAll(filepath.Dir(claudeFile("x")), 0o755)
	if ok, _ := claudeSleep(time.Second); ok {
		t.Fatal("Claude モードでないのにスリープした")
	}
	_ = os.WriteFile(claudeFile("on.txt"), nil, 0o644)
	if ok, _ := claudeSleep(500 * time.Millisecond); ok {
		t.Fatal("台本が答えないのに成功になった")
	}
	if _, err := os.Stat(claudeFile("sleep.txt")); err == nil {
		t.Fatal("頼みが残っている（あとから急に眠る）")
	}
	go func() { // 台本のまね
		for i := 0; i < 50; i++ {
			time.Sleep(20 * time.Millisecond)
			if _, err := os.Stat(claudeFile("sleep.txt")); err == nil {
				_ = os.Remove(claudeFile("on.txt"))
				_ = os.Remove(claudeFile("sleep.txt"))
				return
			}
		}
	}()
	if ok, m := claudeSleep(3 * time.Second); !ok {
		t.Fatal(m)
	}
	if claudeOn(time.Now()) {
		t.Fatal("まだ Claude モードになっている")
	}
	old := time.Now().Add(-time.Minute) // 途中で PC が止まって残った印は使わない
	_ = os.WriteFile(claudeFile("on.txt"), nil, 0o644)
	_ = os.Chtimes(claudeFile("on.txt"), old, old)
	if claudeOn(time.Now()) {
		t.Fatal("古い印を今と見た")
	}
}
