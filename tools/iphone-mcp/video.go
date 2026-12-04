package main

// 画面の動き（2026-12-04）：WDA の MJPEG（iPhone の中の 9100 番）を数秒読んで、何枚かを 1 枚の絵に並べて返す。
// アニメーション・読み込み中の表示・すぐ消える通知など、1 枚の画面では分からない動きを見るため。
//
// 実機で測った（2026-12-04・Wi-Fi だけ）：1 秒に 29 枚（大きさ 50%・画質 50。5 MB/秒）。
// WDA はトンネルの口だけで待たせている（USE_IP）ので、9100 番も家の Wi-Fi からは届かない（probe で確かめた）。
// WDA が全部の口で待っているとき（トンネルの口で起きなかったときの戻り道）は、家の Wi-Fi から見えるので撮らない。
// 撮った絵は PC にも残さない（返すだけ。通知やメッセージが写るため）。

import (
	"bufio"
	"context"
	"fmt"
	"strings"
	"time"

	ios "github.com/danielpaulus/go-ios/ios"
	"github.com/iwataka793/claude-hands/tools/iphone-mcp/mjpeg"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const mjpegPort = 9100

// RecordFrames：seconds 秒のあいだ MJPEG を読む（fps 枚/秒・scale%）。読めた全部の枚を返す。
func (p *Phone) RecordFrames(ctx context.Context, seconds float64, fps, scale int) ([]mjpeg.Frame, error) {
	if _, err := p.WDA(ctx, "GET", "/status", nil); err != nil { // つなぐ・ロック待ち・WDA を起こす
		return nil, err
	}
	p.mu.Lock()
	tun, rsd := p.wdaTunnel, p.rsd
	p.mu.Unlock()
	if !tun {
		return nil, fmt.Errorf("WDA がトンネルの口だけで待っていないので、動きは撮りません（9100 番が家の Wi-Fi から見えるため）。iphone_status の「WDA の待つ口」を見てください")
	}
	if _, err := p.WDA(ctx, "POST", "/session/{s}/appium/settings", map[string]any{"settings": map[string]any{
		"mjpegServerFramerate":         fps,
		"mjpegScalingFactor":           scale,
		"mjpegServerScreenshotQuality": 50,
	}}); err != nil {
		return nil, fmt.Errorf("MJPEG の設定を変えられません：%w", err)
	}
	c, err := ios.ConnectTUNDevice(rsd.Address, mjpegPort, rsd)
	if err != nil {
		return nil, fmt.Errorf("MJPEG（9100 番）につなげません：%w", err)
	}
	defer c.Close()
	_ = c.SetDeadline(time.Now().Add(time.Duration(seconds*float64(time.Second)) + 10*time.Second))
	if _, err := c.Write([]byte("GET / HTTP/1.0\r\nHost: wda\r\n\r\n")); err != nil {
		return nil, err
	}
	frames, err := mjpeg.Read(ctx, bufio.NewReaderSize(c, 1<<20), time.Duration(seconds*float64(time.Second)))
	p.mu.Lock()
	p.wdaUsed = time.Now()
	p.mu.Unlock()
	if len(frames) == 0 {
		if err == nil {
			err = fmt.Errorf("1 枚も来なかった")
		}
		return nil, fmt.Errorf("MJPEG を読めません：%w", err)
	}
	return frames, nil
}

// motion：iphone_screenshot の seconds。動きを撮って並べた絵を返す
func (a *app) motion(ctx context.Context, seconds float64, n int) *mcp.CallToolResult {
	if seconds < 0.5 {
		seconds = 0.5
	}
	if seconds > 10 {
		seconds = 10
	}
	if n <= 0 {
		n = 8
	}
	if n > 16 {
		n = 16
	}
	const fps, scale = 10, 33
	all, err := a.phone.RecordFrames(ctx, seconds, fps, scale)
	if err != nil {
		return fail("%v", err)
	}
	pick := mjpeg.Pick(all, n)
	sheet, w, h, err := mjpeg.Sheet(pick, 4, 2)
	if err != nil {
		return fail("並べた絵を作れません：%v", err)
	}
	var at []string
	for _, f := range pick {
		at = append(at, fmt.Sprintf("%.1f", f.At.Seconds()))
	}
	got := float64(len(all)) / seconds
	return &mcp.CallToolResult{Content: []mcp.Content{
		&mcp.ImageContent{Data: sheet, MIMEType: "image/jpeg"},
		&mcp.TextContent{Text: fmt.Sprintf("%.1f 秒で %d 枚（%.0f 枚/秒）。並べたのは %d 枚（%dx%d・4 列・左上から右へ）：%s 秒（%s）",
			seconds, len(all), got, len(pick), w, h, strings.Join(at, "・"), time.Now().Format("15:04:05"))},
	}}
}
