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
	"fmt"
	"log/slog"
	"time"
)

var (
	lockWaitMax   = 45 * time.Second // 道具の 1 回の呼び出しの中で待つ長さ（長く待つときは iphone_wait の unlock）
	lockCheckSkip = 2 * time.Second  // この間に「外れている」と確かめていれば、もう一度は見ない（WDA を呼ぶたびに見ないため）
)

func lockedMsg(waited time.Duration) string {
	return fmt.Sprintf("iPhone がロックされています（%.0f 秒待っても外れません）。外すのはカオル（Face ID かパスコード）。"+
		"Claude は PushNotification と SendUserMessage でカオルに「iPhone のロックを外して」と知らせ、"+
		"iphone_wait の unlock で外れるのを待つ（待つ間は画面を使わない作業を進める）", waited.Seconds())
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
			time.Sleep(1500 * time.Millisecond) // ロック画面が消えてホームか前のアプリに戻るのを待つ
			p.markUnlocked()
			return nil
		}
	}
	return fmt.Errorf("%s", lockedMsg(time.Since(start)))
}

func (p *Phone) markUnlocked() {
	p.mu.Lock()
	p.unlockedAt = time.Now()
	p.mu.Unlock()
}
