package main

import "testing"

// The call reaches Windows and reads its answer: a request for a window that
// does not exist is refused, and the refusal reads as not taken. A test cannot
// show the other half, a bar drawn dark, because it makes no window, and
// DEC-357 says what was seen on a real one.
func TestWindowsRefusesADarkTitleBarForNoWindow(t *testing.T) {
	if systemTitleBarDark(0) {
		t.Error("Windows took a dark title bar for the handle 0, which names no window, so the answer of the " +
			"call is not read")
	}
}
