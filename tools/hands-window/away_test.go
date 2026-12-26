package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAway(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HANDS_HOME", h)
	now := time.Now()
	if !lastTool().IsZero() || workingNow(lastTool(), now) {
		t.Fatal("記録が無いのに作業中")
	}
	for d, ago := range map[string]time.Duration{"pc-agent": 40 * time.Minute, "iphone-mcp": 5 * time.Minute} {
		p := filepath.Join(h, "devkit", d)
		_ = os.MkdirAll(p, 0o755)
		f := filepath.Join(p, "last-used.txt")
		_ = os.WriteFile(f, []byte("used"), 0o644)
		_ = os.Chtimes(f, now.Add(-ago), now.Add(-ago))
	}
	if d := now.Sub(lastTool()); d < 4*time.Minute || d > 6*time.Minute {
		t.Fatal("いちばん新しい時刻でない", d)
	}
	for ago, want := range map[time.Duration]bool{0: true, 14 * time.Minute: true, 16 * time.Minute: false, -time.Hour: false} {
		if workingNow(now.Add(-ago), now) != want {
			t.Fatal(ago, want)
		}
	}
}
