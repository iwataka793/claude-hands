//go:build windows

package main

import (
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	awUser32          = syscall.NewLazyDLL("user32.dll")
	awKernel32        = syscall.NewLazyDLL("kernel32.dll")
	pRegisterHotKey   = awUser32.NewProc("RegisterHotKey")
	pAwGetMessage     = awUser32.NewProc("GetMessageW")
	pSetExecutionStat = awKernel32.NewProc("SetThreadExecutionState")
)

const (
	esContinuous = 0x80000000
	esSystem     = 0x1
	esDisplay    = 0x2
	modNoRepeat  = 0x4000
	vkF24        = 0x87
	wmHotkey     = 0x0312
	claudeApp    = `shell:AppsFolder\Claude_pzs8sxrjxfjjc!Claude`
)

func awayStart() {
	go keepAwake()
	go wakeKey()
}

// keepAwake：この PC は画面が消えるとその秒に眠るので、作業中は画面も消さない。
// 合図は「出した糸（スレッド）」に付くので、同じ糸で出し続ける。窓が終われば Windows が自分で取り消す
func keepAwake() {
	runtime.LockOSThread()
	on := false
	for {
		if want := workingNow(lastTool(), time.Now()); want != on {
			f := uintptr(esContinuous)
			if want {
				f |= esSystem | esDisplay
			}
			if r, _, _ := pSetExecutionStat.Call(f); r != 0 {
				on = want
				awayLog(map[bool]string{true: "作業中：眠らせない", false: "作業が終わった：いつもどおり眠る"}[want])
			}
		}
		time.Sleep(10 * time.Second)
	}
}

// wakeKey：マイコンが、スマホから PC を起こしたあとに押す F24 を待つ
func wakeKey() {
	runtime.LockOSThread()
	if r, _, e := pRegisterHotKey.Call(0, 1, modNoRepeat, vkF24); r == 0 {
		awayLog("F24 を受け取れない：" + e.Error())
		return
	}
	awayLog("始めた（版 " + version + "）")
	var m struct {
		hwnd    uintptr
		message uint32
		wParam  uintptr
		lParam  uintptr
		time    uint32
		pt      [2]int32
		private uint32
	}
	for {
		if r, _, _ := pAwGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0); int32(r) <= 0 {
			return
		}
		if m.message == wmHotkey {
			openClaude()
		}
	}
}

func openClaude() {
	c := exec.Command("tasklist.exe", "/fi", "imagename eq claude.exe", "/fo", "csv", "/nh")
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	if out, err := c.Output(); err == nil && strings.Contains(strings.ToLower(string(out)), "claude.exe") {
		awayLog("スマホから起きた：Claude はもう開いている")
		return
	}
	if err := exec.Command("explorer.exe", claudeApp).Start(); err != nil {
		awayLog("スマホから起きた：Claude を開けなかった " + err.Error())
		return
	}
	awayLog("スマホから起きた：Claude を開いた")
}
