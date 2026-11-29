package main

// 外からの入口（8 番の最後。docs/LINK-DESIGN.md の 5）：スマホから claude-hands を「見る・止める」だけ。
// 道は iCloud Drive（2026-11-29 に片道 5 秒ほどと測った）。PC にネットの口は開けない。
//
//   - iPhone の Pythonista で iCloud の claude-hands-remote の stop.py を動かす → stop.txt ができる → この窓が
//     ［止める］と同じこと（iPhone・PC・WEB のスイッチと AUTO を全部オフ）をして stop-done.txt に結果を書く
//   - status.py → status-request.txt → この窓が status.txt に「スイッチ・今の作業・最後の動き」を書く（秘密は書かない）
//   - 入口でできるのはこの 2 つだけ。動かす・入れる・許可は無い（スマホからスイッチを入れることもできない）
//   - 30 分より古い頼みは捨てる（PC が寝ていてあとで届いたものを、思いがけず実行しない）
//   - 書くのは Kaoru の普通の権限（この窓）。claude-hands-remote は Claude の台本（icloud の手）からは書けない（名前の決まりの外）

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	remoteEvery = 2 * time.Second
	remoteStale = 30 * time.Minute
)

func remoteDir() string {
	if d := os.Getenv("HANDS_REMOTE_DIR"); d != "" {
		return d
	}
	return filepath.Join(home(), "iCloudDrive", "iCloud~com~omz-software~Pythonista3", "claude-hands-remote")
}

func remoteSeenFile() string { return filepath.Join(handsDir(), "status", "remote-seen.txt") }

// remoteLoop：頼みを見張る（この窓が動いている間ずっと。スイッチがオフでも「止める」「見る」は受ける）
func (a *App) remoteLoop() {
	// 起きたときに、今ある頼みを見たことにしておく（はじめて見る頼みを実行しない決まりは「入れ直した直後に前の頼みを実行しない」ため。
	// 2026-11-29：控えが無いまま最初に来た status を捨ててしまった → 起きたときに控えを作り、そのあとに来た頼みは答える）
	if _, ok := readSeen(); !ok {
		seen := map[string]time.Time{}
		for kind, f := range map[string]string{"stop": "stop.txt", "status": "status-request.txt"} {
			if fi, err := os.Stat(filepath.Join(remoteDir(), f)); err == nil {
				seen[kind] = fi.ModTime()
			}
		}
		writeSeen(seen)
	}
	for {
		a.remoteOnce(time.Now())
		time.Sleep(remoteEvery)
	}
}

// remoteOnce：新しい頼みがあれば 1 回ずつ答える。答えたものを返す（試験用）
func (a *App) remoteOnce(now time.Time) []string {
	dir := remoteDir()
	if _, err := os.Stat(dir); err != nil {
		return nil
	}
	seen, ok := readSeen()
	var did []string
	for _, kind := range []string{"stop", "status"} {
		req := filepath.Join(dir, map[string]string{"stop": "stop.txt", "status": "status-request.txt"}[kind])
		fi, err := os.Stat(req)
		if err != nil {
			continue
		}
		mt := fi.ModTime()
		if !mt.After(seen[kind]) {
			continue
		}
		seen[kind] = mt
		writeSeen(seen)
		if !ok {
			continue // はじめて見るときは、今ある頼みを見たことにするだけ（入れ直した直後に前の頼みを実行しない）
		}
		if now.Sub(mt) > remoteStale {
			continue // 古い頼みは捨てる
		}
		switch kind {
		case "stop":
			msg := a.Stop()
			_ = os.WriteFile(filepath.Join(dir, "stop-done.txt"), []byte(fmt.Sprintf("%s\n%s\n", now.Format("2006-01-02 15:04:05"), msg)), 0o644)
			appendRemoteLog(now, "スマホから止めた："+msg)
		case "status":
			_ = os.WriteFile(filepath.Join(dir, "status.txt"), []byte(a.remoteStatus(now)), 0o644)
		}
		did = append(did, kind)
	}
	return did
}

// remoteStatus：スマホに見せる様子（スイッチ・今の作業・最後の動き。秘密は書かない）
func (a *App) remoteStatus(now time.Time) string {
	var l []string
	l = append(l, "claude-hands の様子（"+now.Format("01-02 15:04:05")+"）")
	for _, h := range []string{"iPhone", "PC", "WEB"} {
		l = append(l, fmt.Sprintf("%s：%s", h, map[string]string{"off": "オフ", "view": "見るだけ", "operate": "操作も可"}[readMode(switchFiles()[h])]))
	}
	auto := "オフ"
	if b, err := os.ReadFile(filepath.Join(handsDir(), "auto.txt")); err == nil && strings.EqualFold(strings.TrimSpace(string(b)), "on") {
		auto = "オン"
	}
	l = append(l, "AUTO（見張り）："+auto)
	st := a.compute()
	if st.Title != "" {
		l = append(l, "今の作業："+st.Title)
	}
	if st.Last != "" {
		l = append(l, "最後の動き："+st.Last+agoText(st.Ago))
	}
	return strings.Join(l, "\n") + "\n"
}

func agoText(s string) string {
	if s == "" {
		return ""
	}
	return "（" + s + "）"
}

func readSeen() (map[string]time.Time, bool) {
	out := map[string]time.Time{}
	b, err := os.ReadFile(remoteSeenFile())
	if err != nil {
		return out, false
	}
	for _, l := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(l), " ")
		if !ok {
			continue
		}
		if t, err := time.Parse(time.RFC3339Nano, v); err == nil {
			out[k] = t
		}
	}
	return out, true
}

func writeSeen(m map[string]time.Time) {
	_ = os.MkdirAll(filepath.Dir(remoteSeenFile()), 0o755)
	var l []string
	for k, t := range m {
		l = append(l, k+" "+t.Format(time.RFC3339Nano))
	}
	_ = os.WriteFile(remoteSeenFile(), []byte(strings.Join(l, "\n")+"\n"), 0o644)
}

func appendRemoteLog(now time.Time, msg string) {
	p := filepath.Join(handsDir(), "status", "remote.log")
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s %s\r\n", now.Format("2006-01-02 15:04:05"), msg)
}
