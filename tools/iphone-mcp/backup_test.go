package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseBackupTime(t *testing.T) {
	loc := time.FixedZone("JST", 9*3600)
	now := time.Date(2026, 11, 29, 9, 10, 0, 0, loc) // 日曜日
	cases := []struct {
		in   string
		want string // 空なら読めない
	}{
		{"最後に作成されたバックアップ: 昨日 15:41", "2026-11-28 15:41"},
		{"最後に作成されたバックアップ：今日 3:05", "2026-11-29 03:05"},
		{"最後に作成されたバックアップ: 水曜日 22:10", "2026-11-25 22:10"},
		{"最後に作成されたバックアップ: 日曜日 8:00", "2026-11-22 08:00"},
		{"最後に作成されたバックアップ: 11月20日 1:02", "2026-11-20 01:02"},
		{"最後に作成されたバックアップ: 2025/12/31 23:59", "2025-12-31 23:59"},
		{"最後に作成されたバックアップ: 2025年3月4日 5:06", "2025-03-04 05:06"},
		{"最後に作成されたバックアップ: 12:34", "2026-11-29 12:34"},
		{"最後に作成されたバックアップ: なし", ""},
		{"", ""},
		{"最後に作成されたバックアップ: 不明", ""},
	}
	for _, c := range cases {
		got, ok := parseBackupTime(c.in, now)
		if c.want == "" {
			if ok {
				t.Errorf("%q：読めないはずが %v", c.in, got)
			}
			continue
		}
		if !ok || got.Format("2006-01-02 15:04") != c.want {
			t.Errorf("%q：%v %v（ほしい %s）", c.in, got, ok, c.want)
		}
	}
	// 年をまたぐ：1 月に「12月30日」は去年
	jan := time.Date(2027, 1, 2, 9, 0, 0, 0, loc)
	if got, ok := parseBackupTime("最後に作成されたバックアップ: 12月30日 10:00", jan); !ok || got.Year() != 2026 {
		t.Errorf("年またぎ：%v %v", got, ok)
	}
}

func TestBackupOld(t *testing.T) {
	now := time.Now()
	if backupOld(now.Add(-17*time.Hour), true, now) {
		t.Error("17 時間前なのに古い扱い")
	}
	if !backupOld(now.Add(-25*time.Hour), true, now) {
		t.Error("25 時間前なのに古くない扱い")
	}
	if !backupOld(time.Time{}, false, now) {
		t.Error("読めないときは押す決まり")
	}
}

func TestSweepShots(t *testing.T) {
	root := t.TempDir()
	now := time.Date(2026, 11, 29, 12, 0, 0, 0, time.Local)
	mk := func(day string, n int) {
		d := filepath.Join(root, day)
		_ = os.MkdirAll(d, 0o755)
		_ = os.WriteFile(filepath.Join(d, "a.jpg"), make([]byte, n), 0o644)
	}
	mk("2026-11-01", 10) // 14 日より古い
	mk("2026-11-20", 600)
	mk("2026-11-28", 600)
	mk("2026-11-29", 600) // 今日（消さない）
	_ = os.MkdirAll(filepath.Join(root, "keep-me"), 0o755)
	n := sweepShots(root, now, 14, 1300)
	if n != 2 { // 11-01（古い）と 11-20（大きさ）
		t.Errorf("消した日 %d", n)
	}
	for _, d := range []string{"2026-11-28", "2026-11-29", "keep-me"} {
		if _, err := os.Stat(filepath.Join(root, d)); err != nil {
			t.Errorf("%s が消えた", d)
		}
	}
}
