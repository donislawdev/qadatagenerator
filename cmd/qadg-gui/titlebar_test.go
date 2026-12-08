package main

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

// listened is settings that keep each listener a program adds, so a test can
// change the system's settings by calling it.
type listened struct {
	fyne.Settings
	added []func(fyne.Settings)
}

func (s *listened) AddListener(listener func(fyne.Settings)) { s.added = append(s.added, listener) }

// B-422: the bar is asked for with the handle of a window Windows made, and of
// no other window. The rows that must ask and the rows that must not are in
// one table, so a check that asks always or never fails on one of them.
func TestTheTitleBarIsAskedDarkOnlyForAWindowWindowsMade(t *testing.T) {
	cases := []struct {
		name   string
		window fyne.Window
		asked  []uintptr
	}{
		{"Windows, a handle", nativeWindow{context: driver.WindowsWindowContext{HWND: 7}}, []uintptr{7}},
		{"Windows, no handle", nativeWindow{context: driver.WindowsWindowContext{}}, nil},
		{"macOS", nativeWindow{context: driver.MacWindowContext{NSWindow: 7}}, nil},
		{"X11", nativeWindow{context: driver.X11WindowContext{WindowHandle: 7}}, nil},
		{"Wayland", nativeWindow{context: driver.WaylandWindowContext{WaylandSurface: 7}}, nil},
		{"a context nobody here knows", nativeWindow{context: driver.UnknownContext{}}, nil},
		{"a window with no native side", struct{ fyne.Window }{}, nil},
	}
	for _, each := range cases {
		var asked []uintptr
		darkTitleBar(each.window, func(handle uintptr) bool {
			asked = append(asked, handle)
			return true
		})
		if !slices.Equal(asked, each.asked) {
			t.Errorf("%s: the system was asked with %v and should be asked with %v", each.name, asked, each.asked)
		}
	}
}

// The toolkit sets the bar again after every change of the system's settings,
// so the bar is asked for once on start and again after each change, and not
// once only.
func TestTheTitleBarIsAskedAgainAfterEveryChangeOfSettings(t *testing.T) {
	settings := &listened{}
	asked := 0
	keepTitleBarDark(settings, nativeWindow{context: driver.WindowsWindowContext{HWND: 7}}, func(uintptr) bool {
		asked++
		return true
	})
	if asked != 1 {
		t.Fatalf("the bar was asked for %d times on start, and the window stands before the toolkit starts", asked)
	}
	if len(settings.added) != 1 {
		t.Fatalf("%d listeners were added to the system's settings, and the toolkit's own sets the bar again "+
			"after every change", len(settings.added))
	}
	settings.added[0](settings)
	settings.added[0](settings)
	if asked != 3 {
		t.Errorf("after two changes of settings the bar was asked for %d times in all, and should be 3", asked)
	}
}
