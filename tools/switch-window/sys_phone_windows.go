//go:build windows

package main

// スマホ（HandsKey）まわりの Windows の部分：Claude モードを動かす・スマホの鍵を登録する（UAC）・ALLOW の管理者の仕事を起こす・
// 管理者の仕事そのもの（/phone-allow。SYSTEM で動く）

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
)

func hidden(c *exec.Cmd) *exec.Cmd {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return c
}

// runClaudeMode：devkit\claude-mode\claude-mode.ps1 を見えないまま動かす（終わりは待たない）
func runClaudeMode() error {
	ps := filepath.Join(devkit(), "claude-mode", "claude-mode.ps1")
	if _, err := os.Stat(ps); err != nil {
		return errors.New("claude-mode.ps1 が無い")
	}
	return hidden(exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-WindowStyle", "Hidden", "-File", ps)).Start()
}

// runPhoneAllowTask：予定のタスク \claude-hands\PhoneAllow を起こす（SYSTEM で動く。pc-setup.bat が入れ、カオルの権限でも起こせるようにしてある）
func runPhoneAllowTask() error {
	out, err := hidden(exec.Command("schtasks.exe", "/run", "/tn", `\claude-hands\PhoneAllow`)).CombinedOutput()
	if err != nil {
		return errors.New(strings.TrimSpace(string(out)))
	}
	return nil
}

var b64re = regexp.MustCompile(`^[A-Za-z0-9+/=]{60,200}$`)

// registerPhonePub：スマホの確かめる側の鍵を keys\phone.pub に書く（管理者だけが書ける場所。UAC はカオル）
func registerPhonePub(pub string) (bool, string) {
	if !b64re.MatchString(pub) {
		return false, "鍵の形が違う"
	}
	if _, err := parsePub(pub); err != nil {
		return false, err.Error()
	}
	f := filepath.Join(keysDir(), "phone.pub")
	script := `$f = '` + strings.ReplaceAll(f, "'", "''") + `'
if (-not (Test-Path -LiteralPath (Split-Path $f))) { exit 3 }
[IO.File]::WriteAllText($f, '` + pub + `')
$u = Join-Path (Split-Path $f) 'phone-used.txt'
if (-not (Test-Path -LiteralPath $u)) { [IO.File]::WriteAllText($u, '') }
`
	return runElevated(script)
}

// phoneAllowMain：/phone-allow <返事のファイル>。SYSTEM で動く（予定のタスク）。署名を自分で確かめてから allow.txt を書く
func phoneAllowMain(file string) int {
	st := filepath.Join(filepath.Dir(keysDir()), "status", "phone-allow.txt")
	res := func(code int, msg string) int {
		_ = os.WriteFile(st, []byte(time.Now().Format("2006-01-02 15:04:05")+" "+msg+"\r\n"), 0o644)
		return code
	}
	m, why := phoneAllowCheck(file, time.Now())
	if why != "" {
		return res(2, "NG "+why)
	}
	if err := phoneAllowMarkUsed(m.useID()); err != nil {
		return res(3, "NG 使った番号を書けない")
	}
	A := allowDir()
	if err := os.MkdirAll(A, 0o755); err != nil {
		return res(4, "NG "+err.Error())
	}
	_ = hidden(exec.Command("icacls.exe", A, "/inheritance:r", "/grant:r", "*S-1-5-32-544:(OI)(CI)F", "*S-1-5-18:(OI)(CI)F", "*S-1-5-32-545:(OI)(CI)RX")).Run()
	if err := os.WriteFile(filepath.Join(A, "allow.txt"), []byte("allow\r\n"), 0o644); err != nil {
		return res(5, "NG "+err.Error())
	}
	return res(0, "OK ALLOW（スマホの署名 "+m.useID()+"）")
}
