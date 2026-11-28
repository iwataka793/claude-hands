//go:build windows

package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	pFindWindow      = user32.NewProc("FindWindowW")
	pGetWindowLong   = user32.NewProc("GetWindowLongPtrW")
	pSetWindowLong   = user32.NewProc("SetWindowLongPtrW")
	pSetWindowPos    = user32.NewProc("SetWindowPos")
	pShowWindow      = user32.NewProc("ShowWindow")
	pSystemParams    = user32.NewProc("SystemParametersInfoW")
	pGetDpiForWindow = user32.NewProc("GetDpiForWindow")
	pGetForeground   = user32.NewProc("GetForegroundWindow")
	pIsWindowVisible = user32.NewProc("IsWindowVisible")
	pGetWindowRect   = user32.NewProc("GetWindowRect")
)

const (
	gwlExStyle       = ^uintptr(19) // -20
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExNoActivate   = 0x08000000
	swHide           = 0
	swShowNoActivate = 4
	swpNoActivate    = 0x0010
	swpShowWindow    = 0x0040
	spiGetWorkArea   = 0x0030
	hwndTopmost      = ^uintptr(0) // -1
)

type rect struct{ L, T, R, B int32 }

var hwnd uintptr

// prevFG：LIVE の窓を最初に出す前に、いちばん前だった窓（試験で、前の窓を取っていないかを見る）
var prevFG uintptr

var pGetWindowText = user32.NewProc("GetWindowTextW")
var pSetForeground = user32.NewProc("SetForegroundWindow")

// initFG：起動する前にいちばん前だった窓。Wails は窓を作ったときに（見えないままでも）いちばん前を取るので、準備ができたら返す
var initFG uintptr

func winRemember() { initFG, _, _ = pGetForeground.Call() }

func winTitle(h uintptr) string {
	if h == 0 {
		return ""
	}
	buf := make([]uint16, 256)
	pGetWindowText.Call(h, uintptr(unsafe.Pointer(&buf[0])), 256)
	return syscall.UTF16ToString(buf)
}

func findWin() uintptr {
	if hwnd != 0 {
		return hwnd
	}
	t, _ := syscall.UTF16PtrFromString(title)
	h, _, _ := pFindWindow.Call(0, uintptr(unsafe.Pointer(t)))
	hwnd = h
	return h
}

// winPrepare：フォーカスを取らない・タスクバーに出さない・いちばん前
func winPrepare() {
	h := findWin()
	if h == 0 {
		return
	}
	ex, _, _ := pGetWindowLong.Call(h, gwlExStyle)
	pSetWindowLong.Call(h, gwlExStyle, ex|wsExNoActivate|wsExToolWindow|wsExTopmost)
	if fg, _, _ := pGetForeground.Call(); fg == h && initFG != 0 && initFG != h {
		pSetForeground.Call(initFG)
	}
}

// moved：TRY の窓をカオルが動かした（窓を消すか TRY でなくなるまで、その場所を使う。2026-11-29）
var moved bool
var placed rect
var placedOK bool

// winPlace：画面（作業できる範囲）の右下に置く。w・h は拡大前の大きさ。
// keep のとき（TRY）は、カオルが窓を動かしていれば、その場所のまま大きさだけ変える（画面からはみ出さないように寄せる）
func winPlace(w, h int, keep bool) {
	hw := findWin()
	if hw == 0 {
		return
	}
	var wa rect
	pSystemParams.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	dpi, _, _ := pGetDpiForWindow.Call(hw)
	if dpi == 0 {
		dpi = 96
	}
	pw, ph := int32(w)*int32(dpi)/96, int32(h)*int32(dpi)/96
	m := int32(16) * int32(dpi) / 96
	x, y := wa.R-pw-m, wa.B-ph-m
	if !keep {
		moved = false
	} else {
		var r rect
		vis, _, _ := pIsWindowVisible.Call(hw)
		pGetWindowRect.Call(hw, uintptr(unsafe.Pointer(&r)))
		if vis != 0 && placedOK && (r.L != placed.L || r.T != placed.T) {
			moved = true
		}
		if moved && vis != 0 {
			x, y = r.L, r.T
			if x+pw > wa.R {
				x = wa.R - pw
			}
			if y+ph > wa.B {
				y = wa.B - ph
			}
			if x < wa.L {
				x = wa.L
			}
			if y < wa.T {
				y = wa.T
			}
		}
	}
	pSetWindowPos.Call(hw, hwndTopmost, uintptr(x), uintptr(y), uintptr(pw), uintptr(ph), swpNoActivate)
	placed, placedOK = rect{x, y, x + pw, y + ph}, true
}

// winWorkH：作業できる範囲の高さ（拡大前の大きさ）。TRY の窓をこれより高くしない
func winWorkH() int {
	hw := findWin()
	var wa rect
	pSystemParams.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	dpi := uintptr(96)
	if hw != 0 {
		if d, _, _ := pGetDpiForWindow.Call(hw); d != 0 {
			dpi = d
		}
	}
	return int(wa.B-wa.T) * 96 / int(dpi)
}

func winShow(on bool) {
	h := findWin()
	if h == 0 {
		return
	}
	if on && prevFG == 0 {
		prevFG, _, _ = pGetForeground.Call()
	}
	if on {
		pShowWindow.Call(h, swShowNoActivate)
	} else {
		pShowWindow.Call(h, swHide)
		moved, placedOK = false, false // 次に出すときは右下から
	}
}

// winReport：試験のとき、窓の様子をファイルに書く
func winReport(path string, shown, compact bool) {
	h := findWin()
	var r rect
	vis, _, _ := pIsWindowVisible.Call(h)
	pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	ex, _, _ := pGetWindowLong.Call(h, gwlExStyle)
	fg, _, _ := pGetForeground.Call()
	b, _ := json.Marshal(map[string]any{
		"found": h != 0, "visible": vis != 0, "shown": shown, "compact": compact,
		"noActivate": ex&wsExNoActivate != 0, "toolWindow": ex&wsExToolWindow != 0, "topmost": ex&wsExTopmost != 0,
		"foregroundIsLive": fg == h && h != 0, "rect": []int32{r.L, r.T, r.R, r.B},
		"initForeground": winTitle(initFG), "prevForeground": winTitle(prevFG), "prevWasLive": prevFG == h && h != 0, "foreground": winTitle(fg),
	})
	_ = os.WriteFile(path, b, 0o644)
}

var pIsIconic = user32.NewProc("IsIconic")

// winSwitchOpen：スイッチの窓（claude-hands SWITCH）を開いているか。頼みの窓のときは題名が「claude-hands ASK」になるので入らない
func winSwitchOpen() bool {
	t, _ := syscall.UTF16PtrFromString("claude-hands SWITCH")
	h, _, _ := pFindWindow.Call(0, uintptr(unsafe.Pointer(t)))
	if h == 0 {
		return false
	}
	vis, _, _ := pIsWindowVisible.Call(h)
	ic, _, _ := pIsIconic.Call(h)
	return vis != 0 && ic == 0
}

var pMessageBeep = user32.NewProc("MessageBeep")

// winBeep：カオルを待つときの音（Windows の通知音。TRY が出たとき 1 回）
func winBeep() { pMessageBeep.Call(0x40) } // MB_ICONASTERISK

// startHidden：窓を出さずにプログラムを起動する（待たない）
func startProc(exe string, args ...string) error {
	cmd := exec.Command(exe, args...)
	return cmd.Start()
}

var (
	advapi32     = syscall.NewLazyDLL("advapi32.dll")
	pRegGetValue = advapi32.NewProc("RegGetValueW")
)

// regQuery：HKCU\… の文字の値を読む（TRY の窓：既定のアプリがストアのアプリかを見る）
func regQuery(key, value string) (string, error) {
	const hkcu = 0x80000001
	const rrfRtRegSz = 0x00000002
	k := key
	if len(k) > 5 && (k[:5] == `HKCU\` || k[:5] == `hkcu\`) {
		k = k[5:]
	}
	kp, err := syscall.UTF16PtrFromString(k)
	if err != nil {
		return "", err
	}
	vp, err := syscall.UTF16PtrFromString(value)
	if err != nil {
		return "", err
	}
	var size uint32
	r, _, _ := pRegGetValue.Call(hkcu, uintptr(unsafe.Pointer(kp)), uintptr(unsafe.Pointer(vp)), rrfRtRegSz, 0, 0, uintptr(unsafe.Pointer(&size)))
	if r != 0 || size == 0 {
		return "", syscall.Errno(r)
	}
	buf := make([]uint16, size/2+1)
	r, _, _ = pRegGetValue.Call(hkcu, uintptr(unsafe.Pointer(kp)), uintptr(unsafe.Pointer(vp)), rrfRtRegSz, 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	if r != 0 {
		return "", syscall.Errno(r)
	}
	return syscall.UTF16ToString(buf), nil
}
