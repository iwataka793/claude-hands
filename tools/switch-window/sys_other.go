//go:build !windows

package main

import "errors"

var errNotWindows = errors.New("Windows でない")

func winRemember()                               {}
func winPrepare()                                {}
func winPlace(w, h int, c bool)                  {}
func winTopmost(on bool)                         {}
func winShow(activate bool)                      {}
func winHide()                                   {}
func playSound()                                 {}
func agentRunning() bool                         { return false }
func startAgent(exe string) error                { return nil }
func grantAllow() (bool, string)                 { return false, "Windows でない" }
func winReport(path, shown string)               {}
func runClaudeMode() error                       { return nil }
func runPhoneAllowTask() error                   { return nil }
func registerPhonePub(pub string) (bool, string) { return false, "Windows でない" }
func phoneAllowMain(file string) int             { return 1 }

// chromeConsent：試験（Windows でない）では、差し替えた答えを返す
var chromeConsent = func(allow bool) (int, error) { return 0, errNotWindows }

type trayHandlers struct {
	open   func()
	allOff func()
	quit   func()
}

func trayStart(h trayHandlers)  {}
func traySet(tip, color string) {}
func trayStop()                 {}
