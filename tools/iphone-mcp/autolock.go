package main

// 自動ロックを止める（2026-12-02。カオル「開発のとき、ロックしているのに気づかずにエージェントが止まっているのが嫌」）
//
// スイッチが「操作も可」で画面を動かす手を最初に使うとき、設定の「自動ロック」を「なし」にして、元の値を
// %USERPROFILE%\devkit\iphone-mcp\autolock.json に控える。スイッチが「操作も可」でなくなったら
// （カオルが切った・30 分使わずに自動でオフ・見るだけ）か、操作も可のままでも 5 分使わなかったら（2026-12-04 から）、
// 控えの値に戻してから控えを消す。次に画面を動かす手を使うと、また「なし」にする。
// 戻すときに iPhone がロック中なら、つながっている間は 15 秒ごとに試し、外れたときに戻す。
// 道具が止まるとき（Claude デスクトップを閉じた）も戻す。戻せずに残った控えは、次につないだときに戻す。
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

// autoLockIdle：操作も可のままでも、これだけ使わなければ自動ロックを元に戻す
const autoLockIdle = 5 * time.Minute

var autoLockOptions = []string{"30秒", "1分", "2分", "3分", "4分", "5分", "なし"}

type autoLockState struct {
	Prev string    `json:"prev"` // 道具が変える前の値
	At   time.Time `json:"at"`
}

var (
	alMu      sync.Mutex
	alChecked bool      // この「操作も可」の間に、もう確かめた（はじめから「なし」だったときも）
	alTried   time.Time // うまくいかなかったときに、すぐ何度も試さない
)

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
	if st, ok := a.alLoad(); ok {
		return fmt.Sprintf("道具が「なし」にしている（元は %s。%s から。スイッチが操作も可でなくなるか、5 分使わなければ戻す）", st.Prev, st.At.Format("01/02 15:04"))
	}
	return "道具は変えていない"
}

// keepAwake：画面を動かす手の前に呼ぶ。この「操作も可」の間にまだなら、自動ロックを「なし」にする。
// ロック中なら外れるのを待ち、外れなければそのエラーを返す（ほかのうまくいかなかったことは記録だけ）。
func (a *app) keepAwake(ctx context.Context) error {
	if strings.EqualFold(env("IPHONE_MCP_KEEP_AWAKE", "on"), "off") {
		return nil
	}
	alMu.Lock()
	defer alMu.Unlock()
	if alChecked {
		return nil
	}
	if _, ok := a.alLoad(); ok {
		alChecked = true // もう「なし」にしてある（控えあり）
		return nil
	}
	if !alTried.IsZero() && time.Since(alTried) < 5*time.Minute {
		return nil
	}
	if err := a.phone.Ensure(ctx); err != nil {
		return nil // つながらないなら、あとの手が同じエラーを返す
	}
	if err := a.phone.waitUnlocked(ctx, lockWaitMax); err != nil {
		return err
	}
	alTried = time.Now()
	prev, err := a.setAutoLock(ctx, "なし")
	if err != nil {
		slog.Warn("autolock: could not set", "error", err)
		appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "iPhone の自動ロックを「なし」にできなかった", OK: false, Res: oneLine(err.Error(), 200)})
		return nil
	}
	alChecked = true
	if prev == "なし" {
		slog.Info("autolock: already none (Kaoru's setting). leave it")
		return nil
	}
	st := autoLockState{Prev: prev, At: time.Now()}
	b, _ := json.Marshal(st)
	_ = os.WriteFile(a.alFile(), b, 0o644)
	slog.Info("autolock: set none", "prev", prev)
	appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "iPhone の自動ロックを「なし」にした（元は " + prev + "。スイッチを切ると戻す）", OK: true})
	return nil
}

// restoreAutoLock：控えがあれば元の値に戻して控えを消す。ロック中なら何もせず false。
func (a *app) restoreAutoLock(ctx context.Context) (bool, string) {
	alMu.Lock()
	defer alMu.Unlock()
	alChecked = false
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
	appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "iPhone の自動ロックを元（" + st.Prev + "）に戻した", OK: true})
	return true, ""
}

// resetAutoLockCheck：スイッチが「操作も可」でなくなったら、次に操作も可になったときにもう一度確かめる。
func resetAutoLockCheck() {
	alMu.Lock()
	alChecked = false
	alTried = time.Time{}
	alMu.Unlock()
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
