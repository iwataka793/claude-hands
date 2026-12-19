package main

// スマホ（HandsKey）を PC の窓と同じにする分のうち、窓（Wails）に頼らない中身（試験 phone_core_test.go）。窓とのつなぎは phone_more.go。
// スマホ（HandsKey）を PC の窓と同じにする分（2026-12-19 カオル「スマホ版を PC 版と同じように」）。
// PC の 2 つの窓（このスイッチの窓と LIVE の窓 tools/hands-window）にあって、スマホに無かったものをここで足す：
//   - ALLOW を自分から 10 分（スマホの署名 → 管理者の仕事 PhoneAllow が確かめ直して書く）
//   - AUTO（見張り）の入り切り（入れるときは署名）
//   - TRY（箱で試したもの）の中身・本物に入れる・捨てる（署名。窓と同じく合言葉 request.key で常駐役に頼む）
//   - DONE（終わった作業の報告）・UNDO（まとめて戻す。署名）
//   - CHECK（点検の知らせ）・閉じる
//   - LIVE の細目（最後の動きの時刻・失敗）
//   - 様子が変わったら、スマホが見ている間はすぐ送る（スマホから聞かなくても新しくなる）
//   - 通知を押して HandsKey を開く URL を、スマホから教えてもらう（入れ物の番号は端末ごとなので repo に書かない）
// LIVE の窓と同じ中身にするため、読む場所・書き方は tools/hands-window（app.go・try.go・agentcall.go）と同じ。変えるときは両方を同じに。

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// ---- スマホへ送る中身 ----

type phoneTry struct {
	ID     string        `json:"id"`
	File   string        `json:"file"`
	Counts string        `json:"counts"`
	Rows   []phoneTryRow `json:"rows"`
	Notes  []string      `json:"notes"`
}

type phoneTryRow struct {
	Text  string   `json:"text"`
	Lines []string `json:"lines,omitempty"`
}

type phoneDoneView struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	When    string   `json:"when"`
	Summary []string `json:"summary"`
	Report  string   `json:"report"`
}

type phoneCheck struct {
	Notes  []string `json:"notes"`
	When   string   `json:"when"`
	Closed bool     `json:"closed"` // 今日、閉じた（PC の CHECK の窓も出ない）
}

// ---- TRY（hands-window/try.go と同じ読み方） ----

type tryItem struct {
	Kind  string   `json:"kind"`
	Real  string   `json:"real"`
	Lines []string `json:"lines"`
}

type tryRunRec struct {
	Exit    *int `json:"exit"`
	Running bool `json:"running"`
}

type tryState struct {
	ID       string      `json:"id"`
	Path     string      `json:"path"`
	Defender string      `json:"defender"`
	Running  bool        `json:"running"`
	Items    []tryItem   `json:"items"`
	Registry bool        `json:"registry"`
	Status   string      `json:"status"`
	Runs     []tryRunRec `json:"runs"`
}

func tryFile() string { return filepath.Join(handsDir(), "try", "current.json") }

func loadTry() *tryState {
	b, err := os.ReadFile(tryFile())
	if err != nil {
		return nil
	}
	var s tryState
	if json.Unmarshal(b, &s) != nil || s.ID == "" {
		return nil
	}
	return &s
}

// tryForPhone：返事待ちの試しがあれば、TRY の窓と同じ中身（行・数・注意）。中身の行は窓の［見る］の代わり
func tryForPhone() *phoneTry {
	s := loadTry()
	if s == nil || s.Status != "waiting" {
		return nil
	}
	v := &phoneTry{ID: s.ID, File: filepath.Base(s.Path)}
	n := map[string]int{}
	kw := map[string]string{"new": "増えた", "changed": "変わった", "deleted": "消えた", "admin": "管理者の場所（入れない）"}
	for _, it := range s.Items {
		n[it.Kind]++
	}
	v.Counts = fmt.Sprintf("増えた %d・変わった %d・消えた %d", n["new"], n["changed"], n["deleted"])
	if n["admin"] > 0 {
		v.Counts += fmt.Sprintf("・管理者の場所 %d（入れない）", n["admin"])
	}
	hd := strings.ToLower(home())
	for i, it := range s.Items {
		if i >= 100 {
			v.Rows = append(v.Rows, phoneTryRow{Text: fmt.Sprintf("ほか %d", len(s.Items)-100)})
			break
		}
		p := it.Real
		if strings.HasPrefix(strings.ToLower(p), hd+`\`) {
			p = "~" + p[len(hd):]
		}
		lines := it.Lines
		if len(lines) > 12 {
			lines = append(append([]string{}, lines[:12]...), "…")
		}
		for j := range lines {
			lines[j] = cut(lines[j], 160)
		}
		v.Rows = append(v.Rows, phoneTryRow{Text: kw[it.Kind] + "：" + p, Lines: lines})
	}
	if len(s.Items) == 0 {
		v.Rows = append(v.Rows, phoneTryRow{Text: "本物に入れるファイルはありません"})
	}
	if s.Defender != "" {
		v.Notes = append(v.Notes, "Defender："+s.Defender)
	}
	if k := len(s.Runs); k > 0 {
		r := s.Runs[k-1]
		switch {
		case r.Running:
			v.Notes = append(v.Notes, fmt.Sprintf("Claude が箱で %d 回試した（最後の回はまだ動いている）", k))
		case r.Exit != nil && *r.Exit == 0:
			v.Notes = append(v.Notes, fmt.Sprintf("Claude が箱で %d 回試した（最後の回は成功で終わった）", k))
		case r.Exit != nil:
			v.Notes = append(v.Notes, fmt.Sprintf("Claude が箱で %d 回試した（最後の回は終わりのコード %d）", k, *r.Exit))
		}
	}
	if s.Running {
		v.Notes = append(v.Notes, "まだ箱の中で動いています")
	}
	if s.Registry {
		v.Notes = append(v.Notes, "レジストリの変更は箱の中だけ（本物には入れない）")
	}
	return v
}

// trySig：TRY を本物に入れる・捨てる頼みの合言葉の署名（hands-window/try.go と同じ。request.key は Claude からは読めない）
func trySig(id, action string) string {
	b, err := os.ReadFile(requestKeyFile())
	k := strings.TrimSpace(string(b))
	if err != nil || k == "" {
		return ""
	}
	m := hmac.New(sha256.New, []byte(k))
	m.Write([]byte(strings.Join([]string{"claude-hands-try-v1", id, action}, "\n")))
	return hex.EncodeToString(m.Sum(nil))
}

// callAgent：PC の常駐役に道具を頼む（hands-window/agentcall.go と同じ）
func callAgent(tool string, args map[string]any) (string, bool) {
	tok, err := os.ReadFile(filepath.Join(devkit(), "pc-agent", "token.txt"))
	if err != nil {
		return "PC の常駐役が動いていません。PC を「操作も可」にしてから、もう一度押してください", false
	}
	body, _ := json.Marshal(map[string]any{"tool": tool, "args": args})
	req, _ := http.NewRequest(http.MethodPost, "http://127.0.0.1:60210/call", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(tok)))
	req.Header.Set("Content-Type", "application/json")
	res, err := (&http.Client{Timeout: 5 * time.Minute}).Do(req)
	if err != nil {
		return "PC の常駐役に頼めませんでした：" + err.Error(), false
	}
	defer res.Body.Close()
	var rep struct {
		Text    string `json:"text"`
		IsError bool   `json:"isError"`
	}
	if err := json.NewDecoder(res.Body).Decode(&rep); err != nil {
		return "常駐役の返事が読めませんでした", false
	}
	if rep.IsError && (strings.Contains(rep.Text, "操作も可") || strings.Contains(rep.Text, "スイッチがオフ")) {
		return "PC が「操作も可」になっていません。PC を「操作も可」にしてから、もう一度押してください", false
	}
	return rep.Text, !rep.IsError
}

// ---- DONE（hands-window/app.go と同じ読み方） ----

func doneDir() string { return filepath.Join(handsDir(), "done") }

func newestDone() string {
	es, err := os.ReadDir(doneDir())
	if err != nil {
		return ""
	}
	best := ""
	for _, e := range es {
		if n := e.Name(); strings.HasSuffix(n, ".txt") && strings.TrimSuffix(n, ".txt") > best {
			best = strings.TrimSuffix(n, ".txt")
		}
	}
	return best
}

func doneForPhone() *phoneDoneView {
	id := newestDone()
	if id == "" {
		return nil
	}
	d := &phoneDoneView{ID: id, Title: id}
	b, err := os.ReadFile(filepath.Join(doneDir(), id+".txt"))
	if err != nil {
		return d
	}
	txt := strings.ReplaceAll(strings.TrimPrefix(string(b), "\ufeff"), "\r\n", "\n")
	var rest []string
	for i, l := range strings.Split(txt, "\n") {
		if i == 0 && strings.HasPrefix(l, "DONE：") {
			t := strings.TrimPrefix(l, "DONE：")
			if k := strings.LastIndex(t, "（"); k > 0 {
				d.When = strings.Trim(t[k:], "（）")
				t = t[:k]
			}
			d.Title = t
			continue
		}
		if strings.HasPrefix(l, "戻すとき：") {
			continue
		}
		if strings.HasPrefix(l, "手の数：") || strings.HasPrefix(l, "変えたファイル") || strings.HasPrefix(l, "消したもの") {
			d.Summary = append(d.Summary, l)
		}
		rest = append(rest, l)
	}
	d.Report = cut(strings.TrimSpace(strings.Join(rest, "\n")), 3000)
	return d
}

// ---- CHECK（hands-window/app.go と同じ読み方） ----

func checkClosedFile() string { return filepath.Join(handsDir(), "status", "check-closed.txt") }

func checkForPhone() *phoneCheck {
	var notes []string
	when := ""
	for _, f := range []string{filepath.Join(handsDir(), "status", "capacity.txt"), filepath.Join(handsDir(), "status", "iphone-backup.txt")} {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var mine []string
		w := ""
		for _, l := range strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(b), "\ufeff"), "\r\n", "\n"), "\n") {
			if v, ok := strings.CutPrefix(l, "時刻："); ok {
				w = v
			}
			if v, ok := strings.CutPrefix(l, "知らせ："); ok && v != "なし" {
				mine = append(mine, v)
			}
		}
		if len(mine) > 0 {
			notes = append(notes, mine...)
			if w > when {
				when = w
			}
		}
	}
	if n, w := autoLockLeftover(); n != "" {
		notes = append(notes, n)
		if w > when {
			when = w
		}
	}
	if len(notes) == 0 {
		return nil
	}
	b, _ := os.ReadFile(checkClosedFile())
	return &phoneCheck{Notes: notes, When: when, Closed: strings.TrimSpace(string(b)) == time.Now().Format("2006-01-02")}
}

func autoLockLeftover() (string, string) {
	b, err := os.ReadFile(filepath.Join(devkit(), "iphone-mcp", "autolock.json"))
	if err != nil {
		return "", ""
	}
	var st struct {
		Prev      string    `json:"prev"`
		At        time.Time `json:"at"`
		Task      string    `json:"task"`
		TaskTitle string    `json:"task_title"`
	}
	if json.Unmarshal(b, &st) != nil || st.Prev == "" {
		return "", ""
	}
	var t struct {
		ID string `json:"id"`
	}
	if tb, err := os.ReadFile(filepath.Join(handsDir(), "task.json")); err == nil {
		_ = json.Unmarshal(tb, &t)
	}
	if t.ID != "" && t.ID == st.Task {
		return "", ""
	}
	return fmt.Sprintf("iPhone の自動ロックが「なし」のまま（元は %s。作業「%s」で戻せなかった）。次の作業の始めに Claude が戻す。急ぐなら設定で戻してよい", st.Prev, st.TaskTitle), st.At.Format("2006-01-02 15:04")
}

// ---- 通知を押したら開く URL（HandsKey が自分で作って教える） ----

// clickURL：通知を押したら開くもの（HandsKey が開く URL を教えてくる前の控え）。入れ物の番号（container-folder-name）が無いと
// 「アプリが見つかりません」になる（2026-12-19 に確かめた）。本物は HandsKey が watch で教え、remote.json の click に置く（phone_more.go）
const clickURL = "livecontainer://livecontainer-launch?bundle-name=io.github.iwataka793.handskey.app" // LiveContainer の「起動 URL をコピー」で確かめた形（2026-12-14）

var clickRe = regexp.MustCompile(`^livecontainer://livecontainer-launch\?bundle-name=io\.github\.iwataka793\.handskey\.app(&container-folder-name=[0-9A-Fa-f-]{36})?$`)

func phoneClickURL() string {
	if c := readRemoteConf(); clickRe.MatchString(c.Click) {
		return c.Click
	}
	return clickURL
}

func setPhoneClick(u string) bool {
	if !clickRe.MatchString(u) {
		return false
	}
	c := readRemoteConf()
	if c.Code == "" || c.Click == u {
		return c.Code != ""
	}
	c.Click = u
	return writeRemoteConf(c) == nil
}
