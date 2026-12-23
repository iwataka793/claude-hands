//go:build !windows

package main

import "time"

func winRemember()                               {}
func winPrepare()                                {}
func winPlacePanel(w, h int)                     {}
func winPlaceCenter(w, h int)                    {}
func winForgetPlace()                            {}
func winTestMove(x, y int)                       {}
func winDocked() bool                            { return true }
func winIsFront() bool                           { return false }
func winTopmost(on bool)                         {}
func winShow(activate bool)                      {}
func winHide()                                   {}
func playSound()                                 {}
func agentRunning() bool                         { return false }
func startAgent(exe string) error                { return nil }
func grantAllow() (bool, string)                 { return false, "Windows でない" }
func winReport(path, shown string)               {}
func sessionLocked() bool                        { return false }
func inputIdle() time.Duration                   { return 0 }
func runClaudeMode() error                       { return nil }
func runPhoneAllowTask() error                   { return nil }
func registerPhonePub(pub string) (bool, string) { return false, "Windows でない" }
func phoneAllowMain(file string) int             { return 1 }

type trayHandlers struct {
	open   func()
	allOff func()
	quit   func()
}

func trayStart(h trayHandlers)  {}
func traySet(tip, color string) {}
func trayStop()                 {}
