package main

import (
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
