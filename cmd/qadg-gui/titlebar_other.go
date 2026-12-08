//go:build !windows

package main

// systemTitleBarDark has nothing to ask outside Windows, where the system
// draws the title bar and the toolkit hands no Windows handle to ask with
// (titlebar.go).
func systemTitleBarDark(uintptr) bool { return false }
