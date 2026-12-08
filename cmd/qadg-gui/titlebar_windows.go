package main

// Asks the desktop window manager of Windows for a dark title bar (B-422).
// titlebar.go says when and why.
//
// The call goes through cgo, like the calls in wheel_windows.go, and for the
// reason given in console_windows.go the network guard refuses C in our own
// files except in the files guard.CgoAllowed names, each with the names it may
// take. This file was allowed by the owner on 2026-12-08 for this one call.
// The C below is its own, held word by word by guard.CgoOwnC, so that the
// handle the toolkit gives as a number becomes the type Windows takes in C, as
// the file chooser does (internal/adapter/chooser/dialog_windows.go), and no
// name is taken from unsafe. dwmapi is the library of the window manager,
// which MinGW does not join by itself.

/*
#cgo LDFLAGS: -ldwmapi
#include <windows.h>
#include <dwmapi.h>

static int titleBarDark(UINT_PTR window)
{
	BOOL dark = TRUE;
	return DwmSetWindowAttribute((HWND)window, DWMWA_USE_IMMERSIVE_DARK_MODE, &dark, sizeof dark) == S_OK;
}
*/
import "C"

// systemTitleBarDark asks Windows to draw the title bar of the window with
// that handle dark, and reports whether Windows took the request.
func systemTitleBarDark(handle uintptr) bool {
	return C.titleBarDark(C.UINT_PTR(handle)) != 0
}
