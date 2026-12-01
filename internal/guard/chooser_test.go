package guard

import (
	"strings"
	"testing"
)

// Only the chooser package opens the toolkit's file and folder dialogs
// (DEC-351).
//
// The calls the package itself makes are the proof that this read the real
// tree: a scan counting none there saw nothing, and would be green whatever
// stood anywhere else.
func TestOnlyTheChooserOpensTheToolkitsFileDialogs(t *testing.T) {
	root, err := ModuleRoot()
	if err != nil {
		t.Fatalf("cannot find the module root: %v", err)
	}
	findings, allowed, err := ToolkitChoosers(root)
	if err != nil {
		t.Fatalf("cannot read the window: %v", err)
	}
	if allowed == 0 {
		t.Errorf("the scan saw no call in %s, which opens the toolkit's dialog for a system "+
			"with no chooser, so it read nothing and its silence below means nothing", ChooserPackage)
	}
	if len(findings) > 0 {
		t.Errorf("%d call(s) open the toolkit's file dialog outside %s:\n%s",
			len(findings), ChooserPackage, strings.Join(findings, "\n"))
	}
}

// The guard sees a screen and the window program opening the toolkit's dialog,
// under another name for the package too, and lets the chooser package, a
// test and a comment through.
func TestTheChooserGuardSeesADialogOpenedElsewhere(t *testing.T) {
	root := t.TempDir()
	screen := writtenUnder(t, root, "internal/gui/screen")
	screen("guilty.go", "package screen\n\nimport \"fyne.io/fyne/v2/dialog\"\n\n"+
		"func f() { dialog.ShowFileOpen(nil, nil) }\n")
	screen("aliased.go", "package screen\n\nimport d \"fyne.io/fyne/v2/dialog\"\n\n"+
		"func g() { _ = d.NewFileSave(nil, nil) }\n")
	screen("prose.go", "package screen\n\n// Never call dialog.ShowFolderOpen here.\nfunc p() {}\n")
	screen("screen_test.go", "package screen\n\nimport \"fyne.io/fyne/v2/dialog\"\n\n"+
		"func h() { _ = dialog.NewFolderOpen(nil, nil) }\n")
	program := writtenUnder(t, root, "cmd/qadg-gui")
	program("main.go", "package main\n\nimport \"fyne.io/fyne/v2/dialog\"\n\n"+
		"func main() { dialog.ShowFolderOpen(nil, nil) }\n")
	chooser := writtenUnder(t, root, ChooserPackage)
	chooser("fallback.go", "package pick\n\nimport \"fyne.io/fyne/v2/dialog\"\n\n"+
		"func f() { _ = dialog.NewFileOpen(nil, nil) }\n")

	findings, allowed, err := ToolkitChoosers(root)
	if err != nil {
		t.Fatal(err)
	}
	if allowed != 1 {
		t.Errorf("counted %d call(s) inside %s, want the 1 written there", allowed, ChooserPackage)
	}
	want := []string{"cmd/qadg-gui/main.go:5", "internal/gui/screen/aliased.go:5", "internal/gui/screen/guilty.go:5"}
	if len(findings) != len(want) {
		t.Fatalf("found %d call(s), want %d:\n%s", len(findings), len(want), strings.Join(findings, "\n"))
	}
	for at, where := range want {
		if !strings.HasPrefix(findings[at], where+" ") {
			t.Errorf("finding %d is %q, want one at %s", at, findings[at], where)
		}
	}
}
