package main

// PC へのバックアップ（2026-12-04）：画面を使わずに iPhone の中（ショートカット・Pythonista など）を読むため。
// 取るのは pymobiledevice3（GPL-3.0。%USERPROFILE%\devkit\pymd3 の venv。入れ方は scripts/pc/pymd3-setup.ps1）。
// 読むのは bkread.py（この道具に埋め込み、使うときに devkit\iphone-mcp\py に書き出す）。
//
//   - 置き場所：%USERPROFILE%\devkit\iphone-backup（暗号化なし・約 4 GB。カオルが「置いたまま」に決めた 2026-12-04）
//     repo・クラウドには出さない。2 回目からは変わった分だけ取る
//   - 取るたびに iPhone に「パスコードを入力」が出る。入れるのはカオル（Claude はパスコードを扱わない）
//   - 取るのに約 6 分（初回 4 GB で 5 分 37 秒）かかり、道具の 1 回の呼び出し（140 秒ほど）より長いので、
//     別の動き（pymobiledevice3）として始めて、local_status で様子を見る
//   - 読むのは必要な所だけ。パスワード・鍵（Keychain など）は bkread.py が読まない

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

//go:embed py/bkread.py
var bkreadPy []byte

func devkitDir() string { return filepath.Join(os.Getenv("USERPROFILE"), "devkit") }
func pymdDir() string   { return filepath.Join(devkitDir(), "pymd3") }
func localBackupDir() string {
	return env("IPHONE_MCP_BACKUP_DIR", filepath.Join(devkitDir(), "iphone-backup"))
}
func localBackupPid() string { return filepath.Join(localBackupDir(), "..", "iphone-backup.pid") }
func localBackupLog() string { return filepath.Join(localBackupDir(), "..", "iphone-backup.out.log") }

func pymdExe(name string) (string, error) {
	p := filepath.Join(pymdDir(), "Scripts", name)
	if _, err := os.Stat(p); err != nil {
		return "", fmt.Errorf("PC に pymobiledevice3 がありません（%s）。scripts/pc/pymd3-setup.ps1 で入れる（カオルに聞いてから）", p)
	}
	return p, nil
}

// manifestTime：バックアップの Manifest.db の時刻（取れた時刻）。無ければ zero
func manifestTime() time.Time {
	var last time.Time
	ents, _ := os.ReadDir(localBackupDir())
	for _, e := range ents {
		if st, err := os.Stat(filepath.Join(localBackupDir(), e.Name(), "Manifest.db")); err == nil && st.ModTime().After(last) {
			last = st.ModTime()
		}
	}
	return last
}

func localBackupRunning() (int, bool) {
	b, err := os.ReadFile(localBackupPid())
	if err != nil {
		return 0, false
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return pid, pid > 0 && processAlive(pid)
}

// startLocalBackup：pymobiledevice3 backup2 backup を別の動きとして始める（終わりを待たない）
func (a *app) startLocalBackup() (string, bool) {
	if pid, ok := localBackupRunning(); ok {
		return fmt.Sprintf("もう取っている最中（pid %d）。local_status で様子を見る", pid), true
	}
	exe, err := pymdExe("pymobiledevice3.exe")
	if err != nil {
		return err.Error(), false
	}
	if err := os.MkdirAll(localBackupDir(), 0o755); err != nil {
		return err.Error(), false
	}
	args := []string{"backup2", "backup"}
	if manifestTime().IsZero() {
		args = append(args, "--full")
	}
	args = append(args, localBackupDir())
	logf, err := os.Create(localBackupLog())
	if err != nil {
		return err.Error(), false
	}
	cmd := exec.Command(exe, args...)
	cmd.Stdout, cmd.Stderr = logf, logf
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	detach(cmd)
	if err := cmd.Start(); err != nil {
		logf.Close()
		return "始められません：" + err.Error(), false
	}
	_ = os.WriteFile(localBackupPid(), []byte(strconv.Itoa(cmd.Process.Pid)), 0o644)
	go func() { _ = cmd.Wait(); logf.Close() }()
	appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "iPhone の PC バックアップを始めた（iPhone でカオルがパスコードを入れる）", OK: true})
	kind := "変わった分だけ"
	if len(args) == 4 {
		kind = "初めてなので全部（約 4 GB・6 分ほど）"
	}
	return "PC へのバックアップを始めた（" + kind + "）。iPhone に「パスコードを入力」が出るので、カオルに入れてもらう" +
		"（Claude は PushNotification と SendUserMessage で知らせる）。終わったかは local_status で見る", true
}

var pctRe = regexp.MustCompile(`(\d{1,3})%`)

// localBackupStatus：取っている最中か・最後に取れた時刻・ログの終わり（進み具合）
func localBackupStatus() string {
	var out []string
	if t := manifestTime(); !t.IsZero() {
		out = append(out, "最後に取れたバックアップ："+t.Format("2006-01-02 15:04"))
	} else {
		out = append(out, "PC のバックアップはまだ無い（local で取る）")
	}
	pid, running := localBackupRunning()
	b, _ := os.ReadFile(localBackupLog())
	tail := lastLines(string(b), 400)
	if running {
		pct := ""
		if m := pctRe.FindAllStringSubmatch(tail, -1); len(m) > 0 {
			pct = "・" + m[len(m)-1][1] + "%"
		}
		out = append(out, fmt.Sprintf("取っている最中（pid %d%s）。iPhone にパスコードの入力が出ていたら、カオルに入れてもらう", pid, pct))
	} else if len(b) > 0 {
		out = append(out, "最後の回の終わりの記録：\n"+tailLines(tail, 6))
	}
	return strings.Join(out, "\n")
}

// readLocal：bkread.py で読む（shortcuts / files / cat）
func readLocal(action string, args []string, maxChars int) (string, bool) {
	if manifestTime().IsZero() {
		return "PC のバックアップがまだありません（iphone_backup の local で取る）", false
	}
	if _, running := localBackupRunning(); running {
		return "バックアップを取っている最中なので読めません（終わってから。local_status で見る）", false
	}
	py, err := pymdExe("python.exe")
	if err != nil {
		return err.Error(), false
	}
	script := filepath.Join(devkitDir(), "iphone-mcp", "py", "bkread.py")
	_ = os.MkdirAll(filepath.Dir(script), 0o755)
	if old, err := os.ReadFile(script); err != nil || string(old) != string(bkreadPy) {
		if err := os.WriteFile(script, bkreadPy, 0o644); err != nil {
			return err.Error(), false
		}
	}
	cmd := exec.Command(py, append([]string{"-I", script, localBackupDir(), action}, args...)...)
	cmd.Env = append(os.Environ(), "PYTHONIOENCODING=utf-8")
	hideWindow(cmd)
	done := make(chan struct{})
	var b []byte
	go func() { b, err = cmd.CombinedOutput(); close(done) }()
	select {
	case <-done:
	case <-time.After(100 * time.Second):
		_ = cmd.Process.Kill()
		return "読むのに 100 秒より長くかかったので止めた", false
	}
	s := string(b)
	if maxChars <= 0 {
		maxChars = 12000
	}
	if r := []rune(s); len(r) > maxChars {
		s = string(r[:maxChars]) + fmt.Sprintf("\n…（%d 文字のうち %d 文字まで。max_chars で増やせる）", len(r), maxChars)
	}
	if err != nil {
		return strings.TrimSpace(s) + "\n（終わりのコード：" + err.Error() + "）", false
	}
	return strings.TrimSpace(s), true
}

func lastLines(s string, maxRunes int) string {
	r := []rune(s)
	if len(r) > maxRunes*10 {
		r = r[len(r)-maxRunes*10:]
	}
	return string(r)
}

func tailLines(s string, n int) string {
	ls := strings.Split(strings.TrimSpace(s), "\n")
	if len(ls) > n {
		ls = ls[len(ls)-n:]
	}
	for i, l := range ls {
		ls[i] = oneLine(l, 200)
	}
	return strings.Join(ls, "\n")
}

// localBackup：iphone_backup の local_*
func (a *app) localBackup(in backupIn) *mcp.CallToolResult {
	need := ModeView
	if in.Action == "local" {
		need = ModeOperate // PC に書く・iPhone にパスコードの入力を出す
	}
	if r := a.gate(need); r != nil {
		return r
	}
	var msg string
	ok := true
	switch in.Action {
	case "local":
		msg, ok = a.startLocalBackup()
	case "local_status":
		msg = localBackupStatus()
	case "local_shortcuts":
		args := []string{}
		if in.Name != "" || in.Detail > 0 {
			args = append(args, in.Name)
		}
		if in.Detail > 0 {
			args = append(args, strconv.Itoa(in.Detail))
		}
		msg, ok = readLocal("shortcuts", args, in.MaxChars)
	case "local_files":
		if in.Domain == "" {
			return fail("local_files には domain（正規表現）が要る")
		}
		args := []string{in.Domain}
		if in.Path != "" {
			args = append(args, in.Path)
		}
		msg, ok = readLocal("files", args, in.MaxChars)
	case "local_cat":
		if in.Domain == "" || in.Path == "" {
			return fail("local_cat には domain と path が要る（local_files で探した名前のまま）")
		}
		msg, ok = readLocal("cat", []string{in.Domain, in.Path}, in.MaxChars)
	default:
		return fail("action は local / local_status / local_shortcuts / local_files / local_cat")
	}
	if !ok {
		return fail("%s", msg)
	}
	if in.Action != "local" && in.Action != "local_status" {
		if t := manifestTime(); !t.IsZero() {
			msg = "（" + t.Format("01/02 15:04") + " に取ったバックアップから）\n" + msg
		}
	}
	return text(msg)
}
