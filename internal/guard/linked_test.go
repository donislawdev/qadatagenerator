package guard

import (
	"strings"
	"testing"
)

// linkedInto asks the compiler what each shipped build of a program links.
func linkedInto(t *testing.T, pkg string) [][]Linked {
	t.Helper()
	root, err := ModuleRoot()
	if err != nil {
		t.Fatalf("cannot find the module root: %v", err)
	}
	var builds [][]Linked
	for _, program := range noticedPrograms {
		if program.pkg != pkg {
			continue
		}
		for _, target := range program.targets {
			var linked []Linked
			for _, one := range listPackages(t, root, program, target) {
				entry := Linked{Path: one.ImportPath, Imports: one.Imports}
				if one.Module != nil {
					entry.Module = one.Module.Path
				}
				linked = append(linked, entry)
			}
			builds = append(builds, linked)
		}
	}
	if len(builds) == 0 {
		t.Fatalf("no build of %s is shipped, so this would check nothing", pkg)
	}
	return builds
}

// The command line program has nothing in it that could reach another machine
// or start another program, in every build that ships and with every module it
// links counted.
func TestNothingInTheCommandLineProgramCanLeaveThisMachine(t *testing.T) {
	for _, program := range linkedInto(t, "./cmd/qadg") {
		if findings := WaysOutOf(program); len(findings) != 0 {
			t.Errorf("the promise of no outgoing connections is broken, and that is a decision for the owner:\n%s",
				strings.Join(findings, "\n"))
		}
	}
}

// Every module that carries a way out into the window is known, with what it
// does with it.
func TestEveryWayOutInTheWindowIsKnown(t *testing.T) {
	if findings := UnlistedWaysOut(linkedInto(t, "./cmd/qadg-gui"), module, WindowWaysOut); len(findings) != 0 {
		t.Errorf("the window and guard.WindowWaysOut disagree:\n%s", strings.Join(findings, "\n"))
	}
}

func TestAWayOutInsideAModuleIsSeenInTheFinishedProgram(t *testing.T) {
	clean := []Linked{
		{Path: "os"}, {Path: "syscall"}, {Path: "unsafe"}, {Path: "net/url"},
		{Path: "golang.org/x/sys/cpu", Module: "golang.org/x/sys"},
		{Path: "example.org/netlink", Module: "example.org/netlink"},
	}
	if findings := WaysOutOf(clean); len(findings) != 0 {
		t.Fatalf("a program with no way out was refused: %v", findings)
	}
	for _, planted := range []string{"net", "net/http", "os/exec", "plugin", "golang.org/x/net/http2",
		"golang.org/x/sys/windows", "vendor/golang.org/x/net/dns/dnsmessage"} {
		findings := WaysOutOf(append(clean, Linked{Path: planted}))
		if len(findings) != 1 || !strings.HasPrefix(findings[0], planted+" is linked in") {
			t.Errorf("%s in the program gave %v", planted, findings)
		}
	}
}

func TestTheRegisterOfWaysOutIsReadBothWays(t *testing.T) {
	register := map[string]string{"example.org/toolkit": "it fetches what it is asked for"}
	windows := []Linked{
		{Path: module + "/internal/gui", Module: module, Imports: []string{"net/http"}},
		{Path: "net/http", Imports: []string{"net"}},
		{Path: "example.org/pages", Module: "example.org/pages", Imports: []string{"golang.org/x/net/html", "syscall"}},
	}
	mac := []Linked{{Path: "example.org/toolkit/open", Module: "example.org/toolkit", Imports: []string{"os/exec"}}}

	if findings := UnlistedWaysOut([][]Linked{windows, mac}, module, register); len(findings) != 0 {
		t.Fatalf("a window that brings only what is listed was refused: %v", findings)
	}
	if findings := UnlistedWaysOut([][]Linked{windows}, module, register); len(findings) != 1 ||
		!strings.HasPrefix(findings[0], "example.org/toolkit is listed") {
		t.Errorf("an entry nothing needs gave %v", findings)
	}
	added := append(mac, Linked{Path: "example.org/new/client", Module: "example.org/new", Imports: []string{"net"}})
	if findings := UnlistedWaysOut([][]Linked{windows, added}, module, register); len(findings) != 1 ||
		!strings.HasPrefix(findings[0], "example.org/new brings a way out of this machine into the window (example.org/new/client imports net)") {
		t.Errorf("a module that started bringing one gave %v", findings)
	}
}
