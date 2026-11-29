package main

// 操作の記録の画面（7 番。docs/ASK-DESIGN.md「5. iPhone」の「操作の記録」）：
// iPhone を動かす道具の前後の画面を、小さな JPEG で PC の中だけに残す（通知やメッセージが写るので外へ出さない）。
// 置き場所 %USERPROFILE%\devkit\hands\iphone-shots\日付\時刻-道具-before|after.jpg。TIMELINE の行に名前を付ける。
// 14 日より古い日・合わせて 1 GB を超えた分は、古い日から道具が消す（ログを回すのと同じ扱い）。
// 送る・消す・設定を変える操作だけを見分けるのは難しいので、動かす道具は全部残す（1 枚 20〜40 KB）。
// 前の画面は、もともと比べるために撮っているとき（show が既定の changed）だけ残る（撮り足して遅くしない）。

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	shotKeepDays = 14
	shotMaxBytes = 1 << 30
)

// curShots：いまの呼び出しで残した画面の名前（timeline.go の受け口が TIMELINE に付ける）
var curShots atomic.Value

var (
	shotMu    sync.Mutex
	shotSwept time.Time
)

func shotsDir() string { return filepath.Join(handsUserDir(), "iphone-shots") }

// saveShot：画面（PNG）を縮めて残す。名前（日付\ファイル）を返す。失敗しても道具は止めない。
func saveShot(png []byte, kind string) string {
	if len(png) == 0 {
		return ""
	}
	tool, _ := curTool.Load().(string)
	if iphoneViewTools[tool] {
		return "" // 見るだけの道具（wait など）は残さない
	}
	jpg, _, _, err := shrink(png, 3, 70)
	if err != nil {
		return ""
	}
	now := time.Now()
	tool = strings.TrimPrefix(tool, "iphone_")
	if tool == "" {
		tool = "op"
	}
	day := now.Format("2006-01-02")
	name := now.Format("150405.000") + "-" + tool + "-" + kind + ".jpg"
	dir := filepath.Join(shotsDir(), day)
	shotMu.Lock()
	defer shotMu.Unlock()
	if os.MkdirAll(dir, 0o755) != nil || os.WriteFile(filepath.Join(dir, name), jpg, 0o644) != nil {
		return ""
	}
	rel := day + `\` + name
	if v, _ := curShots.Load().(string); v != "" {
		curShots.Store(v + " " + rel)
	} else {
		curShots.Store(rel)
	}
	if time.Since(shotSwept) > time.Hour {
		shotSwept = time.Now()
		go sweepShots(shotsDir(), time.Now(), shotKeepDays, shotMaxBytes)
	}
	return rel
}

// sweepShots：古い日のフォルダを消す（日数・合計の大きさ）。今日のフォルダは消さない。消した日の数を返す。
func sweepShots(root string, now time.Time, keepDays int, maxBytes int64) int {
	ents, err := os.ReadDir(root)
	if err != nil {
		return 0
	}
	type day struct {
		name string
		size int64
	}
	var days []day
	var total int64
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		if _, err := time.Parse("2006-01-02", e.Name()); err != nil {
			continue // 決まった形でないフォルダには触らない
		}
		var sz int64
		_ = filepath.WalkDir(filepath.Join(root, e.Name()), func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() {
				if fi, err := d.Info(); err == nil {
					sz += fi.Size()
				}
			}
			return nil
		})
		days = append(days, day{e.Name(), sz})
		total += sz
	}
	sort.Slice(days, func(i, j int) bool { return days[i].name < days[j].name })
	cut := now.AddDate(0, 0, -keepDays).Format("2006-01-02")
	today := now.Format("2006-01-02")
	n := 0
	for _, d := range days {
		if d.name == today {
			break
		}
		if d.name < cut || total > maxBytes {
			if os.RemoveAll(filepath.Join(root, d.name)) == nil {
				total -= d.size
				n++
			}
		}
	}
	return n
}
