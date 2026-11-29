package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestAutoOn(t *testing.T) {
	d := t.TempDir()
	t.Setenv("PC_HANDS_USERDIR", d)
	if autoOn() {
		t.Error("ファイルが無いのに on")
	}
	_ = os.WriteFile(filepath.Join(d, "auto.txt"), []byte("\ufeffON\r\n"), 0o644)
	if !autoOn() {
		t.Error("on が読めない")
	}
	_ = os.WriteFile(filepath.Join(d, "auto.txt"), []byte("off\r\n"), 0o644)
	if autoOn() {
		t.Error("off なのに on")
	}
}

func TestSweepCrashes(t *testing.T) {
	d := t.TempDir()
	now := time.Now()
	for i, n := range []string{"a.ips", "b.ips", "c.ips", "d.ips"} {
		p := filepath.Join(d, n)
		_ = os.WriteFile(p, make([]byte, 100), 0o644)
		_ = os.Chtimes(p, now.Add(time.Duration(i)*time.Minute), now.Add(time.Duration(i)*time.Minute))
	}
	_ = os.WriteFile(filepath.Join(d, "seen.txt"), []byte("x"), 0o644)
	if n := sweepCrashes(d, 2, 1<<20); n != 2 {
		t.Errorf("消した数 %d", n)
	}
	for _, n := range []string{"c.ips", "d.ips", "seen.txt"} {
		if _, err := os.Stat(filepath.Join(d, n)); err != nil {
			t.Errorf("%s が消えた", n)
		}
	}
	if n := sweepCrashes(d, 10, 150); n != 1 {
		t.Errorf("大きさで消した数 %d", n)
	}
}
