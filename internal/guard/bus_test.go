package guard

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The rule applied to the repository: one file speaks to the session bus, for
// the names and the strings its entry lists. Asked first with no allowance,
// the scan has to report that file, or the rule would pass by reading nothing.
func TestOnlyThePortalChooserSpeaksToTheBus(t *testing.T) {
	root, err := ModuleRoot()
	if err != nil {
		t.Fatalf("cannot find the module root: %v", err)
	}
	findings, err := BusUse(root, nil)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if !strings.Contains(strings.Join(findings, "\n"), "chooser_linux.go imports "+busPackage) {
		t.Fatalf("with no allowance the scan did not report the file that speaks to the bus, so it is not "+
			"reaching it: %v", findings)
	}
	findings, err = BusUse(root, BusAllowed)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("the session bus is spoken to where it may not be:\n%s\n\n"+
			"guard.BusAllowed says which file may speak to it, what it may take from godbus and every string "+
			"it may write. Widening it is a decision about the promise that nothing here reaches outside "+
			"this machine or starts a program.", strings.Join(findings, "\n"))
	}
}

// A file nobody allowed, a string an allowed file writes beyond its entry, and
// a listed string it no longer writes are each a finding. A name beyond the
// entry is the gate the other allowances share, and is seen there.
func TestTheBusScannerSeesAFileAMethodAndAStaleWord(t *testing.T) {
	dir := t.TempDir()
	writeGo(t, filepath.Join(dir, "other.go"), "package sample\n\nimport _ \"github.com/godbus/dbus/v5\"\n")
	writeGo(t, filepath.Join(dir, "asks.go"), `package sample

import "github.com/godbus/dbus/v5"

func ask(bus *dbus.Conn) error {
	return bus.Object("org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop").
		Call("org.freedesktop.portal.OpenURI.OpenURI", 0).Err
}
`)
	allowed := map[string]Bus{"asks.go": {Names: []string{"Conn"},
		Words: []string{"org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop", "version"}}}
	findings, err := BusUse(dir, allowed)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	expected := []string{
		`asks.go no longer writes "version", so its entry in guard.BusAllowed is stale`,
		`asks.go writes "org.freedesktop.portal.OpenURI.OpenURI", which its entry in guard.BusAllowed does not list`,
		"other.go imports " + busPackage + ", and only the files in guard.BusAllowed may",
	}
	if !slices.Equal(findings, expected) {
		t.Fatalf("found\n%s\nexpected\n%s", strings.Join(findings, "\n"), strings.Join(expected, "\n"))
	}
}
