package main

// iPhone のバックアップ（7 番。docs/ASK-DESIGN.md「5. iPhone」の「バックアップ」・2026-11-27 カオルが決めた）。
// バックアップは iCloud に任せる（ふだんは iPhone 自身が毎日取る）。Claude がやるのは、大きめの iPhone の操作の前に
// 「最後に作成されたバックアップ」を読み、1 日より古いときだけ「今すぐバックアップを作成」を押すことだけ。
// 押すかどうかは Claude がその場で考えず、この道具の決まり（backupOld）で決める。
// 押したら読み直して取れたかを確かめる。失敗・古いままは右下の CHECK の窓で知らせる（devkit\hands\status\iphone-backup.txt）。
// しないこと（カオルが決める）：入れるものを変える・自動のバックアップを止める・消す・容量の買い足し・サインイン。
//
// 押したあと（2026-11-29 の実機）：約 30 秒で「最後に作成されたバックアップ: 今日 9:29」に戻った。
// 画面の道（2026-11-29 に iOS 26 の実機で確かめた）：設定 → いちばん上の名前（Apple Account・iCloud…）→ iCloud
// → 下の方の「iCloudバックアップ」→ 「今すぐバックアップを作成」と「最後に作成されたバックアップ: 昨日 15:41」。
// 設定の URL（App-prefs:CASTLE&path=BACKUP）は今の iOS では効かなかった（アプリの一覧が開いた）ので、押して進む。

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	backupMaxAge  = 24 * time.Hour    // これより古ければ押す（道具の決まり）
	backupWait    = 100 * time.Second // 押したあと取れるまで待つ（道具の呼び出しは 140 秒ほどで切れるため）
	backupLastPfx = "最後に作成されたバックアップ"
	backupNowBtn  = "今すぐバックアップを作成"
)

// parseBackupTime：「最後に作成されたバックアップ: 昨日 15:41」の時刻を読む。読めなければ ok=false。
// iOS の書き方：今日・昨日・曜日（1 週間以内）・月日（今年）・年月日。時刻は H:MM。
var (
	hmRe   = regexp.MustCompile(`(\d{1,2}):(\d{2})`)
	ymdRe  = regexp.MustCompile(`(\d{4})[/年](\d{1,2})[/月](\d{1,2})`)
	mdRe   = regexp.MustCompile(`(\d{1,2})月(\d{1,2})日`)
	wdays  = []string{"日曜日", "月曜日", "火曜日", "水曜日", "木曜日", "金曜日", "土曜日"}
	noneRe = regexp.MustCompile(`(なし|ありません|作成されていません)`)
)

func parseBackupTime(s string, now time.Time) (time.Time, bool) {
	s = strings.TrimLeft(strings.TrimPrefix(strings.TrimSpace(s), backupLastPfx), ":： ")
	if s == "" || noneRe.MatchString(s) {
		return time.Time{}, false
	}
	h, mi := 0, 0
	if m := hmRe.FindStringSubmatch(s); m != nil {
		h, _ = strconv.Atoi(m[1])
		mi, _ = strconv.Atoi(m[2])
	} else {
		return time.Time{}, false
	}
	loc := now.Location()
	day := func(y int, mo time.Month, d int) time.Time { return time.Date(y, mo, d, h, mi, 0, 0, loc) }
	today := now
	switch {
	case strings.Contains(s, "今日"):
		return day(today.Year(), today.Month(), today.Day()), true
	case strings.Contains(s, "昨日"):
		y := today.AddDate(0, 0, -1)
		return day(y.Year(), y.Month(), y.Day()), true
	}
	if m := ymdRe.FindStringSubmatch(s); m != nil {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		return day(y, time.Month(mo), d), true
	}
	if m := mdRe.FindStringSubmatch(s); m != nil {
		mo, _ := strconv.Atoi(m[1])
		d, _ := strconv.Atoi(m[2])
		t := day(today.Year(), time.Month(mo), d)
		if t.After(now.Add(time.Hour)) { // 年をまたいだ（1 月に「12月30日」）
			t = t.AddDate(-1, 0, 0)
		}
		return t, true
	}
	for i, w := range wdays {
		if strings.Contains(s, w) {
			back := (int(today.Weekday()) - i + 7) % 7
			if back == 0 {
				back = 7 // 今日なら「今日」と出るので、同じ曜日は 1 週間前
			}
			t := today.AddDate(0, 0, -back)
			return day(t.Year(), t.Month(), t.Day()), true
		}
	}
	// 時刻だけ（今日）
	if strings.TrimSpace(hmRe.ReplaceAllString(s, "")) == "" {
		return day(today.Year(), today.Month(), today.Day()), true
	}
	return time.Time{}, false
}

// backupOld：押すかどうかの決まり。読めないときは押す（バックアップを作るのは害が無い）。
func backupOld(last time.Time, ok bool, now time.Time) bool {
	return !ok || now.Sub(last) > backupMaxAge
}

type backupIn struct {
	whyArg
	Action   string `json:"action,omitempty" jsonschema:"iCloud：read（最後のバックアップの時刻を読むだけ・既定）／ensure（1 日より古いときだけ「今すぐバックアップを作成」を押して、取れたかを確かめる。押すかは道具の決まりで決まる）。PC のバックアップ（画面を使わずに中を読む）：local（取る。iPhone でカオルがパスコードを入れる。約 6 分かかるので始めるだけ。操作も可のとき）／local_status（取っている最中か・最後に取れた時刻）／local_shortcuts（ショートカットの一覧と引き金。name で絞り、detail で手と動いた記録も）／local_files（domain と path の正規表現でファイルを探す）／local_cat（domain と path のファイルの中身）"`
	Name     string `json:"name,omitempty" jsonschema:"local_shortcuts で、名前を絞る正規表現"`
	Detail   int    `json:"detail,omitempty" jsonschema:"local_shortcuts で、手（アクション）と、最近動いた記録をこの回数まで出す（0 なら一覧だけ）"`
	Domain   string `json:"domain,omitempty" jsonschema:"local_files は正規表現（例 group.pythonista）・local_cat はそのままの名前（例 AppDomainGroup-group.pythonista）"`
	Path     string `json:"path,omitempty" jsonschema:"local_files は正規表現・local_cat はそのままのパス"`
	MaxChars int    `json:"max_chars,omitempty" jsonschema:"返す文字数の上限（既定 12000）"`
}

type backupState struct {
	Text    string // 「最後に作成されたバックアップ: …」の文
	Last    time.Time
	OK      bool // 時刻が読めた
	Running bool // 作っている最中（「今すぐバックアップを作成」が無く、「中止」がある）
	Extra   string
}

// openBackupPage：設定を起動し直して、iCloud バックアップの画面まで進む。
func (a *app) openBackupPage(ctx context.Context) error {
	if err := a.phone.Ensure(ctx); err != nil {
		return err
	}
	if err := a.phone.EnsureWDA(ctx); err != nil {
		return err
	}
	if _, err := a.phone.Launch("com.apple.Preferences", true); err != nil {
		if _, err := a.phone.WDA(ctx, "POST", "/session/{s}/wda/apps/launch", map[string]any{"bundleId": "com.apple.Preferences"}); err != nil {
			return fmt.Errorf("設定を開けません：%v", err)
		}
	}
	// いちばん上の名前のボタン（「〇〇、Apple Account、iCloud+、およびその他」）。名前は書かない（公開の repo のため）
	acct := "type == 'XCUIElementTypeButton' AND label CONTAINS 'iCloud' AND visible == 1"
	if err := a.waitClick(ctx, acct, 8*time.Second); err != nil {
		return fmt.Errorf("設定のいちばん上（名前・iCloud）が押せません：%v", err)
	}
	// 画面が切り替わる途中の部品をつかむと「もう無い部品」で押せない（2026-11-29 の実機）。少し待ってから探し、押せなければ探し直す
	time.Sleep(700 * time.Millisecond)
	if err := a.waitClick(ctx, "label == 'iCloud' AND visible == 1", 8*time.Second); err != nil {
		return fmt.Errorf("Apple Account の画面の「iCloud」が押せません：%v", err)
	}
	time.Sleep(time.Second)
	if _, err := a.opScrollTo(ctx, "iCloudバックアップ", true, "down", 8, true); err != nil {
		return fmt.Errorf("iCloud の画面に「iCloudバックアップ」が見つかりません：%v", err)
	}
	return a.waitPred(ctx, "label BEGINSWITH '"+backupLastPfx+"' OR label == '"+backupNowBtn+"'", 8*time.Second)
}

func (a *app) waitPred(ctx context.Context, pred string, d time.Duration) error {
	end := time.Now().Add(d)
	for {
		ids, err := a.findIDs(ctx, pred)
		if err == nil && len(ids) > 0 {
			return nil
		}
		if time.Now().After(end) {
			if err != nil {
				return err
			}
			return fmt.Errorf("%.0f 秒待っても出ない", d.Seconds())
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(400 * time.Millisecond):
		}
	}
}

// waitClick：出るまで待って押す。押す前に画面が変わって「もう無い部品」になったら探し直す。
func (a *app) waitClick(ctx context.Context, pred string, d time.Duration) error {
	end := time.Now().Add(d)
	var last error
	for {
		ids, err := a.findIDs(ctx, pred)
		if err == nil && len(ids) > 0 {
			_, err = a.phone.WDA(ctx, "POST", "/session/{s}/element/"+ids[0]+"/click", map[string]any{})
			if err == nil {
				return nil
			}
		}
		if err != nil {
			last = err
		}
		if time.Now().After(end) {
			if last == nil {
				last = fmt.Errorf("%.0f 秒待っても出ない", d.Seconds())
			}
			return last
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
}

func (a *app) clickFirst(ctx context.Context, pred string) error {
	ids, err := a.findIDs(ctx, pred)
	if err != nil {
		return err
	}
	if len(ids) == 0 {
		return fmt.Errorf("押すものが見つかりません（%s）", pred)
	}
	_, err = a.phone.WDA(ctx, "POST", "/session/{s}/element/"+ids[0]+"/click", map[string]any{})
	return err
}

func (a *app) label(ctx context.Context, id string) string { return a.attr(ctx, id, "label") }

func (a *app) attr(ctx context.Context, id, name string) string {
	b, err := a.phone.WDA(ctx, "GET", "/session/{s}/element/"+id+"/attribute/"+name, nil)
	if err != nil {
		return ""
	}
	var v struct {
		Value string `json:"value"`
	}
	_ = json.Unmarshal(b, &v)
	return v.Value
}

// readBackup：バックアップの画面の今の様子を読む。
func (a *app) readBackup(ctx context.Context, now time.Time) backupState {
	var st backupState
	if ids, _ := a.findIDs(ctx, "type == 'XCUIElementTypeStaticText' AND label BEGINSWITH '"+backupLastPfx+"'"); len(ids) > 0 {
		st.Text = a.label(ctx, ids[0])
		st.Last, st.OK = parseBackupTime(st.Text, now)
	}
	btn, _ := a.findIDs(ctx, "label == '"+backupNowBtn+"'")
	// 作っている間（2026-11-29 の実機）：ボタンが「バックアップの作成をキャンセル」になり、「バックアップを作成中…」
	// 「進行状況 / 2%」「残り時間を計算中…」が出る。「最後に作成された…」は消える。終わると元に戻る（このときは約 30 秒）
	stop, _ := a.findIDs(ctx, "type == 'XCUIElementTypeButton' AND (label CONTAINS 'キャンセル' OR label CONTAINS '中止')")
	busy, _ := a.findIDs(ctx, "type == 'XCUIElementTypeStaticText' AND (label CONTAINS '作成中' OR label CONTAINS 'バックアップ中' OR label CONTAINS '準備中')")
	st.Running = len(btn) == 0 && (len(stop) > 0 || len(busy) > 0)
	var ex []string
	if ids, _ := a.findIDs(ctx, "type == 'XCUIElementTypeProgressIndicator'"); len(ids) > 0 {
		if v := a.attr(ctx, ids[0], "value"); v != "" {
			ex = append(ex, v)
		}
	}
	if ids, _ := a.findIDs(ctx, "type == 'XCUIElementTypeStaticText' AND label CONTAINS '残り'"); len(ids) > 0 {
		ex = append(ex, a.label(ctx, ids[0]))
	}
	st.Extra = strings.Join(ex, "・")
	return st
}

func (st backupState) line(now time.Time) string {
	if st.Text == "" {
		return "最後のバックアップ：画面から読めなかった"
	}
	if !st.OK {
		return st.Text + "（時刻が読めない）"
	}
	return fmt.Sprintf("%s（%s・%s 前）", st.Text, st.Last.Format("1/2 15:04"), agoJP(now.Sub(st.Last)))
}

func agoJP(d time.Duration) string {
	switch {
	case d < time.Hour:
		return fmt.Sprintf("%d 分", int(d.Minutes()))
	case d < 48*time.Hour:
		return fmt.Sprintf("%d 時間", int(d.Hours()))
	}
	return fmt.Sprintf("%d 日", int(d.Hours()/24))
}

// backupStatusFile：CHECK の窓が読む（tools/hands-window の checkNotes）。「時刻：」と「知らせ：」の行
func backupStatusFile() string { return filepath.Join(handsUserDir(), "status", "iphone-backup.txt") }

func writeBackupStatus(now time.Time, note string) {
	if note == "" {
		note = "なし"
	}
	_ = os.MkdirAll(filepath.Dir(backupStatusFile()), 0o755)
	_ = os.WriteFile(backupStatusFile(), []byte("時刻："+now.Format("2006-01-02 15:04")+"\r\n知らせ："+note+"\r\n"), 0o644)
}

// runBackup：iphone_backup の中身。
func (a *app) runBackup(ctx context.Context, action string) (string, bool) {
	if action == "" {
		action = "read"
	}
	if action != "read" && action != "ensure" {
		return "action は read / ensure", false
	}
	if err := a.openBackupPage(ctx); err != nil {
		if action == "ensure" {
			writeBackupStatus(time.Now(), "iPhone のバックアップの画面が開けなかった（"+oneLine(err.Error(), 60)+"）。Claude に「iPhone のバックアップを見て」")
		}
		return "バックアップの画面まで進めませんでした：" + err.Error(), false
	}
	now := time.Now()
	st := a.readBackup(ctx, now)
	lines := []string{st.line(now)}
	if st.Running {
		lines = append(lines, "いま作っている最中（"+st.Extra+"）")
	}
	if action == "read" {
		if backupOld(st.Last, st.OK, now) {
			lines = append(lines, "1 日より古い（ensure なら「今すぐバックアップを作成」を押す）")
		} else {
			lines = append(lines, "1 日以内（押さなくてよい）")
		}
		return strings.Join(lines, "\n"), true
	}
	// ensure
	if st.Running {
		return strings.Join(append(lines, "押さずに待つ。数分あとに action=read で確かめる"), "\n"), true
	}
	if !backupOld(st.Last, st.OK, now) {
		writeBackupStatus(now, "")
		return strings.Join(append(lines, "1 日以内なので押さない（道具の決まり）"), "\n"), true
	}
	if err := a.clickFirst(ctx, "label == '"+backupNowBtn+"' AND visible == 1"); err != nil {
		writeBackupStatus(now, "iPhone の「今すぐバックアップを作成」が押せなかった。Claude に「iPhone のバックアップを見て」")
		return strings.Join(append(lines, "「"+backupNowBtn+"」が押せません："+err.Error()), "\n"), false
	}
	lines = append(lines, "「"+backupNowBtn+"」を押した "+time.Now().Format("15:04:05"))
	pressed := time.Now()
	for time.Since(pressed) < backupWait {
		select {
		case <-ctx.Done():
			return strings.Join(append(lines, "止めた（"+ctx.Err().Error()+"）"), "\n"), false
		case <-time.After(3 * time.Second):
		}
		if msg := a.alertText(ctx); msg != "" {
			writeBackupStatus(time.Now(), "iPhone のバックアップができなかった（"+oneLine(msg, 60)+"）")
			return strings.Join(append(lines, "iPhone のお知らせ："+msg, "取れなかった（CHECK の窓で知らせた）"), "\n"), false
		}
		n := time.Now()
		cur := a.readBackup(ctx, n)
		if !cur.Running && cur.OK && cur.Last.After(pressed.Add(-2*time.Minute)) {
			writeBackupStatus(n, "")
			return strings.Join(append(lines, "取れた："+cur.line(n), fmt.Sprintf("（%.0f 秒）", time.Since(pressed).Seconds())), "\n"), true
		}
	}
	cur := a.readBackup(ctx, time.Now())
	if cur.Running {
		return strings.Join(append(lines, fmt.Sprintf("%.0f 秒たっても作っている最中（%s）。数分あとに action=read で確かめる", backupWait.Seconds(), cur.Extra)), "\n"), true
	}
	writeBackupStatus(time.Now(), "iPhone のバックアップが取れたか分からない（"+oneLine(cur.line(time.Now()), 60)+"）")
	return strings.Join(append(lines, "取れたか分からない："+cur.line(time.Now())), "\n"), false
}

// alertText：お知らせ（ポップアップ）が出ていれば、その文。
func (a *app) alertText(ctx context.Context) string {
	b, err := a.phone.WDA(ctx, "GET", "/session/{s}/alert/text", nil)
	if err != nil {
		return ""
	}
	var v struct {
		Value any `json:"value"`
	}
	if json.Unmarshal(b, &v) != nil {
		return ""
	}
	if s, ok := v.Value.(string); ok {
		return strings.TrimSpace(s)
	}
	return ""
}
