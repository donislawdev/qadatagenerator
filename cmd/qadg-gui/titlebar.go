package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

// The title bar of the window is asked to be dark, as everything under it is,
// whatever Windows is set to for apps (B-422, DEC-357).
//
// # Why it is asked again after the toolkit
//
// On Windows the toolkit sets the bar itself from the system's mode for apps,
// dark when that mode is dark and light otherwise (setDarkMode and isDark in
// internal/driver/glfw/window_windows.go of Fyne v2.8.4). It does so when it
// creates the window, inside Show, and again from its listener for the
// system's settings. It adds that listener when its loop starts, before it
// calls what the program set to run on start (runGL in
// internal/driver/glfw/loop.go). This window has one theme, the dark one
// (internal/gui/fynetheme), so a desktop whose apps are light would get a white
// bar over a dark window. The settings call their listeners in the order they
// were added, so a listener added on start runs after the toolkit's every time.
//
// # What it does not do
//
// It asks and does not check. Whether Windows draws the bar dark while its
// mode for apps is light was not measured (DEC-357), and the documentation of
// the attribute says it is honoured when dark mode is on. A system that does
// not take the request keeps the bar the toolkit gave it. On Linux and macOS
// the system draws the bar, and nothing here reaches it.

// keepTitleBarDark asks for a dark title bar now and again after every change
// of the system's settings. darken is the system's call (titlebar_windows.go),
// handed in so a test can stand in for it.
func keepTitleBarDark(settings fyne.Settings, window fyne.Window, darken func(handle uintptr) bool) {
	darkTitleBar(window, darken)
	settings.AddListener(func(fyne.Settings) { darkTitleBar(window, darken) })
}

// darkTitleBar asks for the title bar of the window to be dark when the window
// is one Windows made. A zero handle is a window the system did not make, as
// windowOpened reads it, and every other system's context is left alone.
func darkTitleBar(window fyne.Window, darken func(handle uintptr) bool) {
	native, ok := window.(driver.NativeWindow)
	if !ok {
		return
	}
	native.RunNative(func(context any) {
		if made, isWindows := context.(driver.WindowsWindowContext); isWindows && made.HWND != 0 {
			darken(made.HWND)
		}
	})
}
