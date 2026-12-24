//go:build windows

package apple

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

const appID = `shell:AppsFolder\AppleInc.AppleDevices_nzyj5cx40ttqa!App`

func run(ctx context.Context, name string, args ...string) (string, error) {
	c := exec.CommandContext(ctx, name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	b, err := c.CombinedOutput()
	return string(b), err
}

func running(ctx context.Context, exe string) bool {
	out, _ := run(ctx, "tasklist", "/FI", "IMAGENAME eq "+exe, "/NH", "/FO", "CSV")
	return strings.Contains(strings.ToLower(out), strings.ToLower(exe))
}

// Restart は「Appleデバイス」とそのサービスだけを止めて、開き直す（ほかのプログラムには触らない）。
// 窓を開いたままにするかは、前に開いていたかに合わせる（CloseApp を呼ぶ）
func Restart(ctx context.Context) (wasOpen bool, err error) {
	wasOpen = running(ctx, "AppleDevices.exe")
	_, _ = run(ctx, "taskkill", "/F", "/IM", "AppleDevices.exe", "/IM", "AppleMobileDeviceProcess.exe")
	for i := 0; i < 20 && running(ctx, "AppleMobileDeviceProcess.exe"); i++ {
		time.Sleep(200 * time.Millisecond)
	}
	if running(ctx, "AppleMobileDeviceProcess.exe") {
		return wasOpen, fmt.Errorf("Apple のサービスを止められません")
	}
	time.Sleep(time.Second)
	_, _ = run(ctx, "explorer.exe", appID) // explorer はうまくいっても終わりのコードが 1 なので見ない
	for i := 0; i < 75; i++ {
		if running(ctx, "AppleMobileDeviceProcess.exe") {
			return wasOpen, nil
		}
		select {
		case <-ctx.Done():
			return wasOpen, ctx.Err()
		case <-time.After(200 * time.Millisecond):
		}
	}
	return wasOpen, fmt.Errorf("「Appleデバイス」を開いても、サービスが起動しません")
}

// CloseApp は「Appleデバイス」の窓を閉じる（× を押すのと同じ。無理には止めない）
func CloseApp(ctx context.Context) { _, _ = run(ctx, "taskkill", "/IM", "AppleDevices.exe") }
