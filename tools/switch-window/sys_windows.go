//go:build windows

package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var (
	user32             = syscall.NewLazyDLL("user32.dll")
	shell32            = syscall.NewLazyDLL("shell32.dll")
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	winmm              = syscall.NewLazyDLL("winmm.dll")
	pFindWindow        = user32.NewProc("FindWindowW")
	pGetWindowLong     = user32.NewProc("GetWindowLongPtrW")
	pSetWindowPos      = user32.NewProc("SetWindowPos")
	pShowWindow        = user32.NewProc("ShowWindow")
	pSystemParams      = user32.NewProc("SystemParametersInfoW")
	pGetDpiForWindow   = user32.NewProc("GetDpiForWindow")
	pGetForeground     = user32.NewProc("GetForegroundWindow")
	pSetForeground     = user32.NewProc("SetForegroundWindow")
	pIsWindowVisible   = user32.NewProc("IsWindowVisible")
	pGetWindowRect     = user32.NewProc("GetWindowRect")
	pGetWindowText     = user32.NewProc("GetWindowTextW")
	pMessageBeep       = user32.NewProc("MessageBeep")
	pIsIconic          = user32.NewProc("IsIconic")
	pMonitorFromWindow = user32.NewProc("MonitorFromWindow")
	pGetMonitorInfo    = user32.NewProc("GetMonitorInfoW")
	pPlaySound         = winmm.NewProc("PlaySoundW")
	pShellExecuteEx    = shell32.NewProc("ShellExecuteExW")
	pWaitForSingle     = kernel32.NewProc("WaitForSingleObject")
	pGetExitCode       = kernel32.NewProc("GetExitCodeProcess")
	pCloseHandle       = kernel32.NewProc("CloseHandle")
)

const (
	gwlExStyle       = ^uintptr(19) // -20
	wsExTopmost      = 0x00000008
	swHide           = 0
	swShow           = 5
	swShowNoActivate = 4
	swRestore        = 9
	swpNoActivate    = 0x0010
	swpNoMove        = 0x0002
	swpNoSize        = 0x0001
	spiGetWorkArea   = 0x0030
	hwndTopmost      = ^uintptr(0) // -1
	hwndNoTopmost    = ^uintptr(1) // -2
)

type rect struct{ L, T, R, B int32 }

var hwnd uintptr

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

func winPrepare() {
	h := findWin()
	if h == 0 {
		return
	}
	if fg, _, _ := pGetForeground.Call(); fg == h && initFG != 0 && initFG != h {
		pSetForeground.Call(initFG)
	}
}

type monitorInfo struct {
	cbSize  uint32
	monitor rect
	work    rect
	flags   uint32
}

// workArea：作業できる範囲（タスクバーを除く）。hw があるときは、その窓がある画面のもの
func workArea(hw uintptr) rect {
	var wa rect
	pSystemParams.Call(spiGetWorkArea, 0, uintptr(unsafe.Pointer(&wa)), 0)
	if hw != 0 {
		mi := monitorInfo{}
		mi.cbSize = uint32(unsafe.Sizeof(mi))
		if m, _, _ := pMonitorFromWindow.Call(hw, 2); m != 0 { // MONITOR_DEFAULTTONEAREST
			if r, _, _ := pGetMonitorInfo.Call(m, uintptr(unsafe.Pointer(&mi))); r != 0 {
				wa = mi.work
			}
		}
	}
	return wa
}

func scaled(hw uintptr, n int) int32 {
	dpi, _, _ := pGetDpiForWindow.Call(hw)
	if dpi == 0 {
		dpi = 96
	}
	return int32(n) * int32(dpi) / 96
}

// スイッチの窓の場所。はじめは画面の右下にすき間なく付ける。カオルが動かしたら、その場所を守る
// （前は中身の高さが変わるたびに右下へ戻った。すき間も 16 あって、少し浮いて見えた。2026-12-23）
var (
	placeMu    sync.Mutex
	panelPut   rect // 最後に置いた場所
	panelIsOut bool // いまスイッチの窓として出ている
	panelMoved bool
	panelAt    rect // 動かした先
)

// panelLook：動かされていないかを見る（最小化の間は場所がでたらめなので見ない）。placeMu を持って呼ぶ
func panelLook(hw uintptr) {
	if !panelIsOut {
		return
	}
	if ic, _, _ := pIsIconic.Call(hw); ic != 0 {
		return
	}
	if vis, _, _ := pIsWindowVisible.Call(hw); vis == 0 {
		return
	}
	var r rect
	pGetWindowRect.Call(hw, uintptr(unsafe.Pointer(&r)))
	if r.L != panelPut.L || r.B != panelPut.B {
		panelMoved, panelAt = true, r
	}
}

// winPlacePanel：スイッチの窓を置く。下の端をそろえて、上に伸び縮みさせる
func winPlacePanel(w, h int) {
	hw := findWin()
	if hw == 0 {
		return
	}
	placeMu.Lock()
	defer placeMu.Unlock()
	if ic, _, _ := pIsIconic.Call(hw); ic != 0 && panelIsOut {
		return // 最小化の間は動かさない（出し直すときに置く）
	}
	panelLook(hw)
	pw, ph := scaled(hw, w), scaled(hw, h)
	wa := workArea(0)
	x, y := wa.R-pw, wa.B-ph
	if panelMoved {
		wa = workArea(hw)
		x, y = panelAt.L, panelAt.B-ph
		x = max(min(x, wa.R-pw), wa.L)
		y = max(min(y, wa.B-ph), wa.T)
	}
	y = max(y, wa.T)
	pSetWindowPos.Call(hw, 0, uintptr(x), uintptr(y), uintptr(pw), uintptr(ph), swpNoActivate)
	panelPut, panelIsOut = rect{x, y, x + pw, y + ph}, true
	if panelMoved {
		panelAt = panelPut
	}
}

// winPlaceCenter：頼みの窓を画面の真ん中に置く（スイッチの窓の場所は覚えておく）
func winPlaceCenter(w, h int) {
	hw := findWin()
	if hw == 0 {
		return
	}
	placeMu.Lock()
	defer placeMu.Unlock()
	panelLook(hw)
	panelIsOut = false
	wa := workArea(0)
	pw, ph := scaled(hw, w), min(scaled(hw, h), wa.B-wa.T)
	pSetWindowPos.Call(hw, 0, uintptr(wa.L+(wa.R-wa.L-pw)/2), uintptr(wa.T+(wa.B-wa.T-ph)/2), uintptr(pw), uintptr(ph), swpNoActivate)
}

// winForgetPlace：動かした場所を忘れる（隠したとき）
func winForgetPlace() {
	placeMu.Lock()
	panelMoved, panelIsOut = false, false
	placeMu.Unlock()
}

// winDocked：スイッチの窓が画面の右下に付いているか（付いている側の角は丸めない）
func winDocked() bool {
	hw := findWin()
	if hw == 0 {
		return true
	}
	placeMu.Lock()
	defer placeMu.Unlock()
	panelLook(hw)
	return !panelMoved
}

// winTestMove：試験だけで使う（カオルが窓を動かしたことにする）
func winTestMove(x, y int) {
	pSetWindowPos.Call(findWin(), 0, uintptr(x), uintptr(y), 0, 0, swpNoSize|swpNoActivate)
}

// winIsFront：この窓がいちばん前か
func winIsFront() bool {
	h := findWin()
	fg, _, _ := pGetForeground.Call()
	return h != 0 && fg == h
}

func winTopmost(on bool) {
	h := findWin()
	if h == 0 {
		return
	}
	after := hwndNoTopmost
	if on {
		after = hwndTopmost
	}
	pSetWindowPos.Call(h, after, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
}

// winShow：activate なら前に出してフォーカスも渡す（スイッチの窓）。でなければフォーカスは取らない（頼みの窓）
func winShow(activate bool) {
	h := findWin()
	if h == 0 {
		return
	}
	if activate {
		pShowWindow.Call(h, swRestore)
		pShowWindow.Call(h, swShow)
		pSetForeground.Call(h)
	} else {
		pShowWindow.Call(h, swShowNoActivate)
	}
}

func winHide() {
	if h := findWin(); h != 0 {
		pShowWindow.Call(h, swHide)
	}
}

// playSound：カオルを待つときの音（Windows の通知音）
func playSound() {
	s, _ := syscall.UTF16PtrFromString("Notification.Default")
	const sndAlias, sndAsync, sndNoDefault = 0x00010000, 0x0001, 0x0002
	if r, _, _ := pPlaySound.Call(uintptr(unsafe.Pointer(s)), 0, sndAlias|sndAsync|sndNoDefault); r == 0 {
		pMessageBeep.Call(0x40) // MB_ICONINFORMATION
	}
}

// agentRunning：常駐役（pc-agent.exe）が動いているか
func agentRunning() bool {
	snap, err := syscall.CreateToolhelp32Snapshot(syscall.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false
	}
	defer syscall.CloseHandle(snap)
	var e syscall.ProcessEntry32
	e.Size = uint32(unsafe.Sizeof(e))
	for err = syscall.Process32First(snap, &e); err == nil; err = syscall.Process32Next(snap, &e) {
		if strings.EqualFold(syscall.UTF16ToString(e.ExeFile[:]), "pc-agent.exe") {
			return true
		}
	}
	return false
}

func startAgent(exe string) error {
	c := exec.Command(exe, "agent")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
	return c.Start()
}

type shellExecuteInfo struct {
	cbSize       uint32
	fMask        uint32
	hwnd         uintptr
	lpVerb       *uint16
	lpFile       *uint16
	lpParameters *uint16
	lpDirectory  *uint16
	nShow        int32
	hInstApp     uintptr
	lpIDList     uintptr
	lpClass      *uint16
	hkeyClass    uintptr
	dwHotKey     uint32
	hIcon        uintptr
	hProcess     uintptr
}

// allowScript：今までの PC-ALLOW.bat と同じこと（管理者で allow.txt を書く。中の場所は管理者しか書けない）
const allowScript = `$A = Join-Path $env:ProgramData 'pc-agent'
New-Item -ItemType Directory -Force $A | Out-Null
icacls $A /inheritance:r /grant:r '*S-1-5-32-544:(OI)(CI)F' '*S-1-5-18:(OI)(CI)F' '*S-1-5-32-545:(OI)(CI)RX' | Out-Null
[IO.File]::WriteAllText((Join-Path $A 'allow.txt'), "allow` + "`r`n" + `")
`

// grantAllow：UAC（管理者の確認）を通って ALLOW を書く。終わるまで待つ。返り値：書けたか・書けなかった理由
func grantAllow() (bool, string) { return runElevated(allowScript) }

// runElevated：PowerShell の台本を UAC（管理者の確認）を通って動かし、終わるまで待つ
func runElevated(script string) (bool, string) {
	u := utf16.Encode([]rune(script))
	b := make([]byte, len(u)*2)
	for i, c := range u {
		b[2*i], b[2*i+1] = byte(c), byte(c>>8)
	}
	params := "-NoProfile -NonInteractive -WindowStyle Hidden -EncodedCommand " + base64.StdEncoding.EncodeToString(b)
	verb, _ := syscall.UTF16PtrFromString("runas")
	file, _ := syscall.UTF16PtrFromString("powershell.exe")
	par, _ := syscall.UTF16PtrFromString(params)
	info := shellExecuteInfo{fMask: 0x00000040, lpVerb: verb, lpFile: file, lpParameters: par, nShow: swHide} // SEE_MASK_NOCLOSEPROCESS
	info.cbSize = uint32(unsafe.Sizeof(info))
	if r, _, err := pShellExecuteEx.Call(uintptr(unsafe.Pointer(&info))); r == 0 {
		if errno, ok := err.(syscall.Errno); ok && errno == 1223 { // ERROR_CANCELLED
			return false, "UAC で「いいえ」"
		}
		return false, "UAC を出せなかった：" + err.Error()
	}
	if info.hProcess == 0 {
		return false, "管理者の処理が始まらなかった"
	}
	defer pCloseHandle.Call(info.hProcess)
	pWaitForSingle.Call(info.hProcess, 120000)
	var code uint32
	pGetExitCode.Call(info.hProcess, uintptr(unsafe.Pointer(&code)))
	if code != 0 {
		return false, "書けなかった（終わりの番号 " + itoa(int(code)) + "）"
	}
	return true, ""
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// winReport：試験のとき、窓の様子をファイルに書く
func winReport(path, shown string) {
	h := findWin()
	var r rect
	vis, _, _ := pIsWindowVisible.Call(h)
	pGetWindowRect.Call(h, uintptr(unsafe.Pointer(&r)))
	ex, _, _ := pGetWindowLong.Call(h, gwlExStyle)
	fg, _, _ := pGetForeground.Call()
	wa := workArea(0)
	b, _ := json.Marshal(map[string]any{
		"docked": winDocked(), "work": []int32{wa.L, wa.T, wa.R, wa.B},
		"found": h != 0, "visible": vis != 0, "shown": shown, "topmost": ex&wsExTopmost != 0,
		"foregroundIsSwitch": fg == h && h != 0, "rect": []int32{r.L, r.T, r.R, r.B},
		"initForeground": winTitle(initFG), "foreground": winTitle(fg), "tray": trayAdded,
	})
	_ = os.WriteFile(path, b, 0o644)
}
