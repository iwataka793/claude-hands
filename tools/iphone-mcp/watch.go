package main

// WATCH（見張り。8 番。docs/LINK-DESIGN.md の 4）：起きたら、Claude がいなくても動く。
// 2026-11-29 カオルが決めた：最初は「開発に役立つもの」→ iPhone のアプリが落ちた記録を PC に写す。
// 動くのはスイッチが入っている間だけ：スイッチの窓の AUTO（devkit\hands\auto.txt。カオルだけが切り替える）が on で、
// iPhone のスイッチがオフでなく、この拡張機能が iPhone を持っている（つながっている）とき。見張りのためにはつながない。
// 見張りは道具の中に決めたものだけ（Claude が足せない）。手は A（読む）と、写すだけ。iPhone のスイッチの「使った時刻」は進めない。
//
//   - 落ちた記録：1 分ごとに iPhone の落ちた記録の一覧を見て、新しいものを %USERPROFILE%\devkit\iphone-mcp\crashes に写す。
//     最初の 1 回は今ある分を「見た」にするだけ（昔の分は写さない）。写したら TIMELINE に残す。
//     200 個・50 MB を超えたら古いものから消す（写しだけ。iPhone の中は触らない）

import (
	"bytes"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/danielpaulus/go-ios/ios/fileservice"
)

const (
	watchEvery     = time.Minute
	crashKeepFiles = 200
	crashKeepBytes = 50 << 20
)

func autoFile() string { return filepath.Join(handsUserDir(), "auto.txt") }

// autoOn：スイッチの窓の AUTO（見張り）が入っているか
func autoOn() bool {
	b, err := os.ReadFile(autoFile())
	if err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff")), "on")
}

func crashDir(stateDir string) string { return filepath.Join(stateDir, "crashes") }

// startWatch：見張りを回す
func (a *app) startWatch() {
	go func() {
		for range time.Tick(watchEvery) {
			if !autoOn() || a.sw.Current() == ModeOff || !a.phone.Connected() {
				continue
			}
			a.watchCrashes()
		}
	}()
}

func (a *app) watchCrashes() {
	_, rsd := a.phone.devs()
	c, err := fileservice.New(rsd, fileservice.DomainSystemCrashLogs, "")
	if err != nil {
		slog.Warn("watch crashes", "error", err)
		return
	}
	defer c.Close()
	names, err := c.ListDirectory(".")
	if err != nil {
		return
	}
	dir := crashDir(a.stateDir)
	_ = os.MkdirAll(dir, 0o755)
	seenPath := filepath.Join(dir, "seen.txt")
	b, err := os.ReadFile(seenPath)
	first := err != nil
	seen := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			seen[l] = true
		}
	}
	var fresh []string
	for _, n := range names {
		if n == "." || n == ".." || seen[n] || !strings.HasSuffix(strings.ToLower(n), ".ips") {
			continue
		}
		fresh = append(fresh, n)
	}
	if len(fresh) == 0 {
		return
	}
	sort.Strings(fresh)
	var copied []string
	for _, n := range fresh {
		seen[n] = true
		if first {
			continue // 最初は今ある分を見たことにするだけ
		}
		var buf bytes.Buffer
		if err := c.PullFile(n, &buf); err != nil {
			continue
		}
		if os.WriteFile(filepath.Join(dir, filepath.Base(n)), buf.Bytes(), 0o644) == nil {
			copied = append(copied, filepath.Base(n))
		}
	}
	var all []string
	for n := range seen {
		all = append(all, n)
	}
	sort.Strings(all)
	_ = os.WriteFile(seenPath, []byte(strings.Join(all, "\n")+"\n"), 0o644)
	if first {
		appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "watch_crashes", OK: true, Lane: "A",
			Res: oneLine("見張りを始めた：今ある落ちた記録 "+strconv.Itoa(len(fresh))+" 個は見たことにした（写していない）", 160)})
		return
	}
	for _, n := range copied {
		appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "watch_crashes", OK: true, Lane: "A",
			Res: oneLine("見張り：iPhone のアプリが落ちた記録を PC に写した："+n, 160)})
	}
	sweepCrashes(dir, crashKeepFiles, crashKeepBytes)
}

// sweepCrashes：写しが多すぎたら古いものから消す（seen.txt は残す）
func sweepCrashes(dir string, maxFiles int, maxBytes int64) int {
	es, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	type f struct {
		name string
		t    time.Time
		size int64
	}
	var fs []f
	var total int64
	for _, e := range es {
		if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".ips") {
			continue
		}
		if fi, err := e.Info(); err == nil {
			fs = append(fs, f{e.Name(), fi.ModTime(), fi.Size()})
			total += fi.Size()
		}
	}
	sort.Slice(fs, func(i, j int) bool { return fs[i].t.Before(fs[j].t) })
	n := 0
	for i := 0; i < len(fs) && (len(fs)-n > maxFiles || total > maxBytes); i++ {
		if os.Remove(filepath.Join(dir, fs[i].name)) == nil {
			total -= fs[i].size
			n++
		}
	}
	return n
}
