package main

import (
	"context"
	"strings"
	"testing"
)

func TestDownloadFullRe(t *testing.T) {
	s := `Set-Location C:\Users\iwata\devkit\downloads\probe
C:\Users\iwata\devkit\downloads\probe\probe.exe -conn usb -wda 2>&1 | ForEach-Object { "$_" }`
	all := riskyDownloadRe.FindAllString(s, -1)
	full := downloadFullRe.FindAllString(s, -1)
	if len(all) != 1 || len(full) != 1 || full[0] != `C:\Users\iwata\devkit\downloads\probe\probe.exe` {
		t.Fatalf("all=%q full=%q", all, full)
	}
	// フルパスで書いていないものは確かめられない（止める）
	if ok, why := ownReleaseCheck(context.Background(), `& .\devkit\downloads\x.exe`); ok != "" || !strings.Contains(why, "フルパス") {
		t.Fatalf("ok=%q why=%q", ok, why)
	}
	// exe 以外は止める
	if ok, why := ownReleaseCheck(context.Background(), `C:\Users\a\devkit\downloads\x.ps1`); ok != "" || why == "" {
		t.Fatalf("ok=%q why=%q", ok, why)
	}
}
