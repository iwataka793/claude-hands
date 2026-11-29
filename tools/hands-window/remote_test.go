package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// 外からの入口：はじめは見たことにするだけ・新しい stop で全部オフ・古い頼みは捨てる・status は様子を書く
func TestRemote(t *testing.T) {
	h := t.TempDir()
	t.Setenv("HANDS_HOME", h)
	rd := filepath.Join(h, "remote")
	t.Setenv("HANDS_REMOTE_DIR", rd)
	_ = os.MkdirAll(rd, 0o755)
	for _, p := range switchFiles() {
		_ = os.MkdirAll(filepath.Dir(p), 0o755)
		_ = os.WriteFile(p, []byte("operate\r\n"), 0o644)
	}
	_ = os.MkdirAll(handsDir(), 0o755)
	_ = os.WriteFile(filepath.Join(handsDir(), "auto.txt"), []byte("on\r\n"), 0o644)
	a := newApp()
	now := time.Now()
	// 前からあった stop（入れ直した直後など）は実行しない
	_ = os.WriteFile(filepath.Join(rd, "stop.txt"), []byte("x"), 0o644)
	if did := a.remoteOnce(now); len(did) != 0 {
		t.Fatalf("はじめなのに実行した：%v", did)
	}
	if readMode(switchFiles()["PC"]) != "operate" {
		t.Fatal("はじめなのに止まった")
	}
	// 新しい stop → 全部オフ・AUTO も off・stop-done.txt
	later := now.Add(5 * time.Second)
	_ = os.Chtimes(filepath.Join(rd, "stop.txt"), later, later)
	if did := a.remoteOnce(later); len(did) != 1 || did[0] != "stop" {
		t.Fatalf("stop：%v", did)
	}
	for h, p := range switchFiles() {
		if readMode(p) != "off" {
			t.Errorf("%s がオフでない", h)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(handsDir(), "auto.txt")); !strings.HasPrefix(string(b), "off") {
		t.Errorf("AUTO が off でない：%q", b)
	}
	if b, err := os.ReadFile(filepath.Join(rd, "stop-done.txt")); err != nil || !strings.Contains(string(b), "オフ") {
		t.Errorf("stop-done：%q %v", b, err)
	}
	// 同じ頼みは 2 回やらない
	if did := a.remoteOnce(later.Add(time.Second)); len(did) != 0 {
		t.Errorf("2 回やった：%v", did)
	}
	// 古い頼み（30 分より前）は捨てる
	old := later.Add(time.Minute)
	_ = os.Chtimes(filepath.Join(rd, "stop.txt"), old, old)
	if did := a.remoteOnce(old.Add(time.Hour)); len(did) != 0 {
		t.Errorf("古い頼みを実行した：%v", did)
	}
	// status
	st := old.Add(2 * time.Minute)
	_ = os.WriteFile(filepath.Join(rd, "status-request.txt"), []byte("x"), 0o644)
	_ = os.Chtimes(filepath.Join(rd, "status-request.txt"), st, st)
	if did := a.remoteOnce(st); len(did) != 1 || did[0] != "status" {
		t.Fatalf("status：%v", did)
	}
	b, _ := os.ReadFile(filepath.Join(rd, "status.txt"))
	if !strings.Contains(string(b), "PC：オフ") || !strings.Contains(string(b), "AUTO（見張り）：オフ") {
		t.Errorf("status.txt：%s", b)
	}
}
