package main

// 一覧が空のとき、PC の Apple のサービスが iPhone を見失っていないかを見て、見失っていれば起動し直す
// （2026-12-24 カオル「なおしておきましょうか」。原因と守りは apple/apple.go）。

import (
	"context"
	"log/slog"
	"time"

	ios "github.com/danielpaulus/go-ios/ios"
	"github.com/iwataka793/claude-hands/tools/iphone-mcp/apple"
)

func listedNow() (ios.DeviceEntry, bool) {
	l, err := ios.ListDevices()
	if err != nil {
		return ios.DeviceEntry{}, false
	}
	return pickDevice(l)
}

var relister = &apple.Relister{
	OnLAN: func(ctx context.Context) bool { return apple.OnLAN(ctx, 3*time.Second) },
	Restart: func(ctx context.Context) error {
		slog.Warn("apple service lost the iphone, restarting it")
		wasOpen, err := apple.Restart(ctx)
		if !wasOpen {
			closeAppleApp = true
		}
		return err
	},
	Listed: func() bool { _, ok := listedNow(); return ok },
	Every:  3 * time.Minute,
	Settle: 15 * time.Second,
	Wait:   25 * time.Second,
	Poll:   500 * time.Millisecond,
}

// closeAppleApp：サービスを起動するために開いた「Appleデバイス」の窓を、あとで閉じる（前から開いていたら閉じない）
var closeAppleApp bool

// relistLocked は手当てをして、選べる iPhone と、見つからなかったときの説明を返す。Ensure（鍵を持っている）からだけ呼ぶ
func (p *Phone) relistLocked(ctx context.Context) (ios.DeviceEntry, bool, string) {
	start := time.Now()
	closeAppleApp = false
	got, err := relister.Try(ctx)
	slog.Info("relist", "result", int(got), "error", err, "took", time.Since(start).String())
	if closeAppleApp {
		// 開いてすぐ閉じると「Appleデバイス」の部品（AMPDevicesAgent）が落ちる（12-24 18:24）ので、落ち着いてから閉じる
		time.AfterFunc(15*time.Second, func() { apple.CloseApp(context.Background()) })
	}
	switch got {
	case apple.CameBack, apple.Fixed:
		if d, ok := listedNow(); ok {
			if got == apple.CameBack {
				return d, true, ""
			}
			appendTimeline(tlEntry{T: start, Hand: "iphone", Tool: "PC が iPhone を見失っていたので、Apple のサービスを起動し直した（続けます）", OK: true, Ms: time.Since(start).Milliseconds()})
			return d, true, ""
		}
		return ios.DeviceEntry{}, false, "一覧に出たり消えたりしています。もう一度呼んでください"
	case apple.NotOnLAN:
		return ios.DeviceEntry{}, false, "家の Wi-Fi からも iPhone の返事がありません。iPhone の画面をつけて（ロックを外して）、PC と同じ Wi-Fi にいるかを見てください。USB でつないでもよい"
	default: // iPhone は LAN にいる（またはさっきいた）のに一覧に出ない＝PC の側の問題
		appendTimeline(tlEntry{T: start, Hand: "iphone", Tool: "PC が iPhone を見失っている（起動し直しても戻らない）", OK: false, Ms: time.Since(start).Milliseconds()})
		return ios.DeviceEntry{}, false, "PC の Apple のサービスが iPhone を見失っていて、起動し直しても戻りません（3 分たつともう一度試します）。USB でつなぐか、PC の「Appleデバイス」に iPhone が出ているかを見てください"
	}
}
