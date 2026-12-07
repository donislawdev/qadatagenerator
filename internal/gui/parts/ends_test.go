package parts

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// Ctrl+End puts the caret past the last character of the recipe and Ctrl+Home
// before the first, so a character typed after either lands there and not
// where the caret was (UX-GUI-024). The shortcut goes in the way the driver
// hands it over, as a custom shortcut, because that is what reached the field
// and did nothing. A selection ends, the way it does when the caret moves
// with any other key.
func TestCtrlHomeAndCtrlEndGoToTheEndsOfTheRecipe(t *testing.T) {
	editor, _, _, _ := editorBetween(t, "version: \"0.1\"\nseed: one\nlocale: en-US", fyne.NewSize(400, 300))
	placeCaret(editor, len("version: \"0.1\"\nse"))

	editor.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyEnd, Modifier: fyne.KeyModifierShortcutDefault})
	editor.TypedRune('!')
	if want := "version: \"0.1\"\nseed: one\nlocale: en-US!"; editor.Text != want {
		t.Errorf("Ctrl+End then a character made %q, want %q", editor.Text, want)
	}

	editor.TypedShortcut(&fyne.ShortcutSelectAll{})
	editor.TypedShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyHome, Modifier: fyne.KeyModifierShortcutDefault})
	if editor.SelectedText() != "" {
		t.Errorf("Ctrl+Home left %q selected", editor.SelectedText())
	}
	editor.TypedRune('#')
	if want := "#version: \"0.1\"\nseed: one\nlocale: en-US!"; editor.Text != want {
		t.Errorf("Ctrl+Home then a character made %q, want %q", editor.Text, want)
	}
}

// Which shortcuts go to an end: Ctrl or Cmd, whichever the system uses for its
// shortcuts, with Home and End everywhere, and with the arrows up and down on
// a Mac only. The canary is a key held with Alt, which must go nowhere, so a
// reading that answers every shortcut fails here.
func TestOnlyTheShortcutsOfTheSystemGoToTheEnds(t *testing.T) {
	cases := []struct {
		key        fyne.KeyName
		modifier   fyne.KeyModifier
		mac        bool
		last, goes bool
	}{
		{fyne.KeyHome, fyne.KeyModifierShortcutDefault, false, false, true},
		{fyne.KeyEnd, fyne.KeyModifierShortcutDefault, false, true, true},
		{fyne.KeyUp, fyne.KeyModifierShortcutDefault, true, false, true},
		{fyne.KeyDown, fyne.KeyModifierShortcutDefault, true, true, true},
		{fyne.KeyUp, fyne.KeyModifierShortcutDefault, false, false, false},
		{fyne.KeyDown, fyne.KeyModifierShortcutDefault, false, false, false},
		{fyne.KeyEnd, fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift, false, false, false},
		{fyne.KeyEnd, fyne.KeyModifierAlt, false, false, false},
	}
	for _, each := range cases {
		last, goes := endKeys(&desktop.CustomShortcut{KeyName: each.key, Modifier: each.modifier}, each.mac)
		if goes != each.goes || (goes && last != each.last) {
			t.Errorf("%v with %v (Mac %v) goes %v to the last %v, want %v and %v",
				each.key, each.modifier, each.mac, goes, last, each.goes, each.last)
		}
	}
}
