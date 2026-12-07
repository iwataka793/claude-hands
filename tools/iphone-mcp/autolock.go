package main

// 自動ロックを止める（2026-12-02。カオル「開発のとき、ロックしているのに気づかずにエージェントが止まっているのが嫌」）
//
// 2026-12-07 に作り直した（カオル「Claude への指示に関係なく動いている部分がある」→「処理をするときに止めて、終わったら戻す」）：
// iPhone の画面を動かすのは、Claude の指示か、作業の区切り（hands start・done）の中だけ。道具が裏で勝手に設定を開かない。
//
//   - 「なし」にする：作業（%USERPROFILE%\devkit\hands\task.json）が開いていて、Claude が画面を動かす手を
//     その作業で最初に使うとき。元の値と作業の番号を %USERPROFILE%\devkit\iphone-mcp\autolock.json に控え、
//     その手の結果に「なしにした」と出す。作業を開かずに動かすときは触らない
//   - 戻す：iphone_autolock action=restore。PC の道具の hands done（と、前の控えが残っているときの hands start）が
//     連動の口から呼び、DONE の報告に結果を載せる。Claude が戻し忘れを戻すときにも使う
//   - 戻せなかったとき（ロック中・スイッチが足りない・Claude デスクトップが閉じた）は、勝手には戻さない。
//     iphone_status と LIVE の窓（CHECK）に「なしのまま」と出し、次の作業の始めか iphone_autolock で戻す
//   - 前にあった「5 分使わなければ戻す」「スイッチが切れたら戻す」「閉じるときに戻す」は消した
//     （20:41 に作業の途中で戻ってロックがかかり、23:17 にカオルが使っている最中に設定へ飛んだため）
//
// 道具は控えのある間だけ「自分が変えた」と扱い、カオルがはじめから「なし」にしていたものは触らない。
// 設定の場所（iOS 27.2.1 で確かめた）：設定 → 検索「自動ロック」→「自動ロック、画面表示と明るさ」→
// 30秒・1分・2分・3分・4分・5分・なし の行。今の値は「checkmark」の部品と同じ高さの行。
// 止めたいときは環境 IPHONE_MCP_KEEP_AWAKE=off。

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const prefsBundle = "com.apple.Preferences"

var autoLockOptions = []string{"30秒", "1分", "2分", "3分", "4分", "5分", "なし"}

type autoLockState struct {
	Prev      string    `json:"prev"` // 道具が変える前の値
	At        time.Time `json:"at"`
	Task      string    `json:"task,omitempty"`       // 「なし」にした作業の番号（hands start）
	TaskTitle string    `json:"task_title,omitempty"` // その題名（LIVE の窓・iphone_status に出す）
}

var (
	alMu        sync.Mutex
	alNoneTask  string    // この作業では、はじめから「なし」だった（カオルの設定。もう確かめない）
	alTried     time.Time // うまくいかなかったときに、すぐ何度も試さない
	alTriedTask string
)

// openTask：いま開いている作業（PC の道具の hands start〜done。task.json）。無ければ ok=false。
func openTask() (id, title string, ok bool) {
	b, err := os.ReadFile(filepath.Join(handsUserDir(), "task.json"))
	if err != nil {
		return "", "", false
	}
	var t struct {
		ID    string `json:"id"`
		Title string `json:"title"`
	}
	if json.Unmarshal(b, &t) != nil || t.ID == "" {
		return "", "", false
	}
	return t.ID, t.Title, true
}

func (a *app) alFile() string { return filepath.Join(a.stateDir, "autolock.json") }

func (a *app) alLoad() (autoLockState, bool) {
	var st autoLockState
	b, err := os.ReadFile(a.alFile())
	if err != nil || json.Unmarshal(b, &st) != nil || st.Prev == "" {
		return st, false
	}
	return st, true
}

// AutoLockNote は iphone_status に出す一行。
func (a *app) AutoLockNote() string {
	st, ok := a.alLoad()
	if !ok {
		return "道具は変えていない"
	}
	id, _, open := openTask()
	if open && id == st.Task {
		return fmt.Sprintf("道具が「なし」にしている（元は %s。%s から。作業「%s」の間だけ。hands done で戻す）", st.Prev, st.At.Format("01/02 15:04"), st.TaskTitle)
	}
	return fmt.Sprintf("「なし」のまま残っている（元は %s。%s から。作業「%s」で戻せなかった）。iphone_autolock action=restore か、次の hands start で戻す", st.Prev, st.At.Format("01/02 15:04"), st.TaskTitle)
}

// keepAwake：画面を動かす手の前に呼ぶ。作業が開いていて、その作業でまだなら、自動ロックを「なし」にする。
// 「なし」にしたら、手の結果に添える一行を返す。ロック中なら外れるのを待ち、外れなければそのエラーを返す
// （ほかのうまくいかなかったことは記録と一行だけ）。
func (a *app) keepAwake(ctx context.Context) (string, error) {
	if strings.EqualFold(env("IPHONE_MCP_KEEP_AWAKE", "on"), "off") {
		return "", nil
	}
	id, title, open := openTask()
	if !open {
		return "", nil // 作業の区切りが無いときは触らない
	}
	alMu.Lock()
	defer alMu.Unlock()
	if st, ok := a.alLoad(); ok {
		if st.Task != id { // 前の作業の控えが残っている：この作業が引き継ぐ（hands done で戻す）
			st.Task, st.TaskTitle = id, title
			b, _ := json.Marshal(st)
			_ = os.WriteFile(a.alFile(), b, 0o644)
		}
		return "", nil
	}
	if alNoneTask == id {
		return "", nil
	}
	if alTriedTask == id && time.Since(alTried) < 5*time.Minute {
		return "", nil
	}
	if err := a.phone.ensureAwake(ctx, lockWaitMax); err != nil {
		if isLockErr(err) {
			return "", err
		}
		return "", nil // つながらないなら、あとの手が同じエラーを返す
	}
	alTried, alTriedTask = time.Now(), id
	prev, err := a.setAutoLock(ctx, "なし")
	if err != nil {
		slog.Warn("autolock: could not set", "error", err)
		appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "iPhone の自動ロックを「なし」にできなかった", OK: false, Res: oneLine(err.Error(), 200)})
		return "（iPhone の自動ロックを「なし」にできなかった：" + oneLine(err.Error(), 120) + "。ロックで止まるかもしれない）", nil
	}
	if prev == "なし" {
		alNoneTask = id
		slog.Info("autolock: already none (Kaoru's setting). leave it")
		return "", nil
	}
	st := autoLockState{Prev: prev, At: time.Now(), Task: id, TaskTitle: title}
	b, _ := json.Marshal(st)
	_ = os.WriteFile(a.alFile(), b, 0o644)
	slog.Info("autolock: set none", "prev", prev, "task", id)
	appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "iPhone の自動ロックを「なし」にした（元は " + prev + "。hands done で戻す）", OK: true})
	return "（作業の間、iPhone の自動ロックを「なし」にした。元は " + prev + "。hands done で戻す）", nil
}

// restoreAutoLock：控えがあれば元の値に戻して控えを消す。ロック中なら何もせず false と「ロック中」。
func (a *app) restoreAutoLock(ctx context.Context) (bool, string) {
	alMu.Lock()
	defer alMu.Unlock()
	st, ok := a.alLoad()
	if !ok {
		return true, ""
	}
	if locked, err := a.phone.Locked(); err != nil {
		return false, "つながりを確かめられない：" + err.Error()
	} else if locked {
		return false, "ロック中"
	}
	if _, err := a.setAutoLock(ctx, st.Prev); err != nil {
		return false, err.Error()
	}
	_ = os.Remove(a.alFile())
	slog.Info("autolock: restored", "value", st.Prev)
	e := tlEntry{T: time.Now(), Hand: "iphone", Tool: "iPhone の自動ロックを元（" + st.Prev + "）に戻した", OK: true}
	appendTimeline(e)
	return true, ""
}

// autoLockRestoreTool：iphone_autolock action=restore の中身（Claude の指示か、hands done・start から呼ばれる）。
func (a *app) autoLockRestoreTool(ctx context.Context) (string, bool) {
	st, ok := a.alLoad()
	if !ok {
		return "iPhone の自動ロック：戻すものはない（道具は変えていない）", true
	}
	if err := a.phone.Ensure(ctx); err != nil {
		return fmt.Sprintf("iPhone の自動ロックを戻せなかった（iPhone につなげない：%s）。「なし」のまま（元は %s）", oneLine(err.Error(), 120), st.Prev), false
	}
	done, why := a.restoreAutoLock(ctx)
	switch {
	case done:
		return fmt.Sprintf("iPhone の自動ロックを元（%s）に戻した", st.Prev), true
	case why == "ロック中":
		return fmt.Sprintf("iPhone がロック中なので自動ロックを戻せなかった。「なし」のまま（元は %s）。外れたら iphone_autolock action=restore", st.Prev), false
	default:
		appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "iPhone の自動ロックを元に戻せなかった", OK: false, Res: oneLine(why, 200)})
		return fmt.Sprintf("iPhone の自動ロックを戻せなかった（%s）。「なし」のまま（元は %s）", oneLine(why, 160), st.Prev), false
	}
}

// frontBundle：いま前に出ているアプリの bundle id（WDA）。
func (a *app) frontBundle(ctx context.Context) string {
	b, err := a.phone.WDA(ctx, "GET", "/wda/activeAppInfo", nil)
	if err != nil {
		return ""
	}
	var v struct {
		Value struct {
			BundleID string `json:"bundleId"`
		} `json:"value"`
	}
	_ = json.Unmarshal(b, &v)
	return v.Value.BundleID
}

// waitIDs：条件に合う部品が出るまで待つ（最大 sec 秒）。
func (a *app) waitIDs(ctx context.Context, pred string, sec float64) ([]string, error) {
	start := time.Now()
	for {
		ids, err := a.findIDs(ctx, pred)
		if err != nil {
			return nil, err
		}
		if len(ids) > 0 {
			return ids, nil
		}
		if time.Since(start).Seconds() >= sec {
			return nil, fmt.Errorf("%.0f 秒待っても出ない（%s）", sec, pred)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(400 * time.Millisecond):
		}
	}
}

// alCurrent：自動ロックの画面で、いまチェックの付いている値。
func (a *app) alCurrent(ctx context.Context) (string, error) {
	ids, err := a.waitIDs(ctx, "label == 'checkmark' AND visible == 1", 3)
	if err != nil {
		return "", fmt.Errorf("チェックの印が見つからない：%w", err)
	}
	_, cy, err := a.center(ctx, ids[0])
	if err != nil {
		return "", err
	}
	best, bestD := "", math.MaxFloat64
	for _, opt := range autoLockOptions {
		cids, err := a.findIDs(ctx, fmt.Sprintf("type == 'XCUIElementTypeCell' AND label == '%s'", predQuote(opt)))
		if err != nil || len(cids) == 0 {
			continue
		}
		if _, y, err := a.center(ctx, cids[0]); err == nil {
			if d := math.Abs(y - cy); d < bestD {
				best, bestD = opt, d
			}
		}
	}
	if best == "" || bestD > 20 {
		return "", fmt.Errorf("チェックの付いた行が分からない")
	}
	return best, nil
}

// openAutoLockPage：設定を起動し直して「自動ロック」の画面を開く。
func (a *app) openAutoLockPage(ctx context.Context) error {
	if _, err := a.phone.Launch(prefsBundle, true); err != nil { // 起動し直して一番上の画面から
		return fmt.Errorf("設定を開けない：%w", err)
	}
	ids, err := a.waitIDs(ctx, "type == 'XCUIElementTypeSearchField' AND visible == 1", 8)
	if err != nil {
		return fmt.Errorf("設定の検索欄が出ない：%w", err)
	}
	x, y, err := a.center(ctx, ids[0])
	if err != nil {
		return err
	}
	if _, err := a.opTap(ctx, x, y, 0, 0); err != nil {
		return err
	}
	time.Sleep(600 * time.Millisecond)
	if _, err := a.opType(ctx, "自動ロック", "", false, false, false); err != nil {
		return err
	}
	ids, err = a.waitIDs(ctx, "label BEGINSWITH '自動ロック、' AND visible == 1", 6)
	if err != nil {
		return fmt.Errorf("検索の結果に「自動ロック」が出ない：%w", err)
	}
	if x, y, err = a.center(ctx, ids[0]); err != nil {
		return err
	}
	if _, err := a.opTap(ctx, x, y, 0, 0); err != nil {
		return err
	}
	if _, err := a.waitIDs(ctx, "type == 'XCUIElementTypeCell' AND label == 'なし'", 6); err != nil {
		return fmt.Errorf("自動ロックの画面が出ない：%w", err)
	}
	return nil
}

// setAutoLock：設定の「自動ロック」を want にして、前の値を返す。終わったら前に出ていたアプリに戻す。
// 設定アプリは、値を変えてすぐ終わらせると変えた値を保存しない（2026-12-02 08:38 に実機で確かめた：3分にして
// すぐ起動し直すと元の値のまま）。なので変えたら一度ホームに戻して保存させ、開き直して本当に変わったかを確かめる。
func (a *app) setAutoLock(ctx context.Context, want string) (string, error) {
	ok := false
	for _, o := range autoLockOptions {
		ok = ok || o == want
	}
	if !ok {
		return "", fmt.Errorf("自動ロックの値「%s」は知らない", want)
	}
	front := a.frontBundle(ctx)
	defer func() {
		// 前に出ていたアプリに戻す（ホームだったらホームへ。設定だったら設定のまま）
		switch front {
		case "":
		case "com.apple.springboard":
			_, _ = a.phone.WDA(ctx, "POST", "/wda/homescreen", map[string]any{})
		default:
			_, _ = a.phone.WDA(ctx, "POST", "/session/{s}/wda/apps/activate", map[string]any{"bundleId": front})
		}
		time.Sleep(800 * time.Millisecond)
	}()
	if err := a.openAutoLockPage(ctx); err != nil {
		return "", err
	}
	prev, err := a.alCurrent(ctx)
	if err != nil {
		return "", err
	}
	if prev == want {
		return prev, nil
	}
	cids, err := a.findIDs(ctx, fmt.Sprintf("type == 'XCUIElementTypeCell' AND label == '%s'", predQuote(want)))
	if err != nil || len(cids) == 0 {
		return prev, fmt.Errorf("「%s」の行が見つからない", want)
	}
	x, y, err := a.center(ctx, cids[0])
	if err != nil {
		return prev, err
	}
	if _, err := a.opTap(ctx, x, y, 0, 0); err != nil {
		return prev, err
	}
	time.Sleep(800 * time.Millisecond)
	if cur, err := a.alCurrent(ctx); err != nil || cur != want {
		return prev, fmt.Errorf("「%s」にしたが、チェックが %s のまま（%v）", want, cur, err)
	}
	// ホームに戻して保存させる → 開き直して確かめる
	_, _ = a.phone.WDA(ctx, "POST", "/wda/homescreen", map[string]any{})
	time.Sleep(1500 * time.Millisecond)
	if err := a.openAutoLockPage(ctx); err != nil {
		return prev, fmt.Errorf("確かめのために開き直せない：%w", err)
	}
	if cur, err := a.alCurrent(ctx); err != nil || cur != want {
		return prev, fmt.Errorf("「%s」にしたが、開き直すと %s だった（保存されていない。%v）", want, cur, err)
	}
	_, _ = a.phone.WDA(ctx, "POST", "/wda/homescreen", map[string]any{})
	time.Sleep(800 * time.Millisecond)
	return prev, nil
}
