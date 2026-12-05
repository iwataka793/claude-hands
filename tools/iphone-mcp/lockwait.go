package main

// ロック待ち（2026-12-02。カオル「開発のとき、ロックしているのに気づかずにエージェントが止まっているのが嫌」）
//
// 画面を使う手（WDA・画面を撮る）の前に、パスコードのロックがかかっていないかを見る（lockdown の PasswordProtected）。
// かかっていたら、
//   - TIMELINE に「iPhone がロック中」を書く（PC の LIVE の窓に赤で出る）
//   - 外れるまで lockWaitMax だけ待ち、外れたらそのまま操作を続ける
//   - 外れなければ、Claude がカオルに知らせて待つよう返す（docs/MCP.md の「ロック」）
// パスコードは扱わない。外すのはカオルの Face ID かパスコードだけ（今までどおり）。
// 実機で確かめた（2026-12-02 07:30）：サイドボタンでロックした直後から PasswordProtected は「かかっている」になる。
// Face ID で外すと keybag が Unlocked になり、トンネルと WDA はロックの間も切れずに使えた。

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

var (
	// 道具の 1 回の呼び出しの中で待つ長さ（長く待つときは iphone_wait の unlock）。2026-12-05 に 45 秒 → 5 秒：
	// 45 秒黙って待つ間はカオルに届く知らせが無く、気づかないまま止まっていた。すぐ返して Claude がプッシュ通知で先に知らせる
	lockWaitMax   = 5 * time.Second
	lockCheckSkip = 2 * time.Second // この間に「外れている」と確かめていれば、もう一度は見ない（WDA を呼ぶたびに見ないため）
)

// wifiAsleepFor：最後に Wi-Fi でつながってからこの間に見えなくなったら、「画面が消えている（ロック中）」として待つ
const wifiAsleepFor = 6 * time.Hour

// errWifiAsleep：ケーブルなし（Wi-Fi）でつないでいた iPhone が一覧に見えない。
// 画面が消えると一覧から消え、トンネルも切れる（2026-12-04 10:34 に確かめた。画面をつけると戻る）
var errWifiAsleep = errors.New("Wi-Fi でつないでいた iPhone が見えません（画面が消えている＝ロック中と思われる）")

// lockErr：ロックが外れなかった（待ちきった）。つながらないエラーと分ける
type lockErr struct{ msg string }

func (e lockErr) Error() string { return e.msg }

func isLockErr(err error) bool {
	var l lockErr
	return errors.As(err, &l)
}

// ensureAwake：つないで（Ensure）、ロックがかかっていれば max まで外れるのを待つ。
// Wi-Fi でつないでいて画面が消えている（一覧に見えない）ときも、ロック中と同じく画面がつくまで待つ。
func (p *Phone) ensureAwake(ctx context.Context, max time.Duration) error {
	start := time.Now()
	told := false
	for {
		err := p.Ensure(ctx)
		if err == nil {
			if told {
				appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "iPhone の画面がついた（Wi-Fi でつなぎ直して続けます）", OK: true, Ms: time.Since(start).Milliseconds()})
			}
			left := max - time.Since(start)
			if left < 5*time.Second {
				left = 5 * time.Second
			}
			return p.waitUnlocked(ctx, left)
		}
		if !errors.Is(err, errWifiAsleep) {
			return err
		}
		if !told {
			told = true
			slog.Info("wifi: device not visible, waiting for screen on", "max", max.String())
			appendTimeline(tlEntry{T: start, Hand: "iphone", Tool: "iPhone の画面が消えている（Wi-Fi・ロック中。カオルが外すのを待っています）", OK: false})
		}
		if time.Since(start) >= max {
			return lockErr{lockedMsg(time.Since(start)) + "（ケーブルなしの Wi-Fi でつないでいるので、画面が消えている間は iPhone が見えない。USB でつなぐと画面が消えていてもつながる）"}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
}

func lockedMsg(waited time.Duration) string {
	return fmt.Sprintf("iPhone がロックされています（%.0f 秒見ても外れません）。外すのはカオル（Face ID かパスコード）。"+
		"Claude はすぐ PushNotification（何の作業の途中かを書く）と SendUserMessage でカオルに「iPhone のロックを外して」と知らせ、"+
		"iphone_wait の unlock（seconds 120 まで）で外れるのを待ってから続ける（待つ間は画面を使わない作業を進める）", waited.Seconds())
}

// waitUnlocked：ロックがかかっていれば max まで外れるのを待つ。外れていれば（見られなければ）すぐ返る。
func (p *Phone) waitUnlocked(ctx context.Context, max time.Duration) error {
	p.mu.Lock()
	recent := !p.unlockedAt.IsZero() && time.Since(p.unlockedAt) < lockCheckSkip
	p.mu.Unlock()
	if recent {
		return nil
	}
	locked, err := p.Locked()
	if err != nil || !locked {
		if err == nil {
			p.markUnlocked()
		}
		return nil
	}
	start := time.Now()
	slog.Info("locked: waiting for Kaoru", "max", max.String())
	appendTimeline(tlEntry{T: start, Hand: "iphone", Tool: "iPhone がロック中（カオルが外すのを待っています）", OK: false})
	for time.Since(start) < max {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Second):
		}
		if l, e := p.Locked(); e == nil && !l {
			slog.Info("unlocked", "waited", time.Since(start).String())
			appendTimeline(tlEntry{T: time.Now(), Hand: "iphone", Tool: "iPhone のロックが外れた（続けます）", OK: true, Ms: time.Since(start).Milliseconds()})
			p.markUnlocked()
			p.dismissCoverSheet(ctx)
			return nil
		}
	}
	return lockErr{lockedMsg(time.Since(start))}
}

func (p *Phone) markUnlocked() {
	p.mu.Lock()
	p.unlockedAt = time.Now()
	p.mu.Unlock()
}

// dismissCoverSheet：Face ID が通った直後は、ロックは外れていてもロック画面（上にスワイプする前の画面）が出たままで、
// その間に別のアプリを開く操作は iPhone に無視される（2026-12-02 08:27 に実機で確かめた）。
// 外れたのを見つけたら、ロック画面が出ていれば WDA の unlock（上へのスワイプ）で閉じてから続ける。
// ロックはもう外れているので、これは本人確認を飛ばすものではない（パスコードは扱わない）。
func (p *Phone) dismissCoverSheet(ctx context.Context) {
	if err := p.EnsureWDA(ctx); err != nil {
		time.Sleep(1500 * time.Millisecond)
		return
	}
	for i := 0; i < 5; i++ {
		p.mu.Lock()
		b, err := p.wdaCallLocked("GET", "/wda/locked", nil)
		p.mu.Unlock()
		if err != nil || gjsonValue(b) != "true" {
			if i > 0 {
				slog.Info("cover sheet dismissed", "tries", i)
			}
			time.Sleep(700 * time.Millisecond)
			return
		}
		p.mu.Lock()
		_, _ = p.wdaCallLocked("POST", "/wda/unlock", map[string]any{})
		p.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
	slog.Warn("cover sheet still shown")
}
