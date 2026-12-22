package guard

import (
	"fmt"
	"sort"
)

// Linked is one package that a build puts into a program, whoever wrote it.
type Linked struct {
	Path string
	// Module is the module it comes from, and empty for the standard library.
	Module  string
	Imports []string
}

// carriedByEveryProgram are the packages the standard library brings into
// every Go program through os and the runtime. They reach everything the
// operating system does, which is why our own files may not import them
// (OpensTheWorld), and finding them in a finished program says nothing.
var carriedByEveryProgram = map[string]bool{
	"syscall":     true,
	cgoPackage:    true,
	unsafePackage: true,
}

// WaysOutOf reports every package in a finished program that can leave this
// machine or start another program.
//
// # What it adds to Network
//
// Network reads the imports written in our own files. A module that opens a
// socket somewhere inside itself is invisible to it, and the promise is about
// the whole program: no server, no account, no telemetry, no update check. So
// this one is handed everything the compiler links.
func WaysOutOf(program []Linked) []string {
	var findings []string
	for _, pkg := range program {
		if OpensTheWorld(pkg.Path) && !carriedByEveryProgram[pkg.Path] {
			findings = append(findings, pkg.Path+" is linked in, and it can leave this machine or start another program")
		}
	}
	sort.Strings(findings)
	return findings
}

// WindowWaysOut are the modules that carry a way out into the window, and what
// each one does with it.
//
// The window links a toolkit that can fetch over the network, and that price
// was accepted on 2026-08-12 on condition that nothing of ours asks it to
// (ToolkitNetworkNames). This list is what that acceptance covers. A module
// that starts bringing one after an update is a new question, and without the
// list nobody would be asked it.
var WindowWaysOut = map[string]string{
	"fyne.io/fyne/v2": "reads a resource from an address it is given, and starts the program of the system that opens " +
		"an address or shows a notification. ToolkitNetwork refuses every call of ours that would ask for either, " +
		"outside the two files that open a page or a folder",
	"github.com/godbus/dbus/v5": "speaks to the message bus of a Linux desktop over a socket on this machine, and asks " +
		"launchd on macOS where that socket is. Our one file that uses it is held by BusAllowed",
	"github.com/jeandeaual/go-locale": "asks macOS which languages a person reads, by starting its command for settings",
	"golang.org/x/sys": "names the type of an IP address in its description of the calls into Windows, " +
		"and opens nothing on its own",
}

// opensConnections reports whether a package is one a module uses to leave the
// machine. It is narrower than OpensTheWorld, which also refuses our files the
// calls into the system, because every module that touches a window makes
// those, and a list naming all of them would say nothing.
func opensConnections(importPath string) bool {
	switch {
	case carriedByEveryProgram[importPath], within(importPath, systemCalls):
		return false
	case within(importPath, "golang.org/x/net/html"):
		// It reads the text of a page and fetches nothing.
		return false
	}
	return OpensTheWorld(importPath)
}

// UnlistedWaysOut compares the modules that carry a way out into a set of
// builds with the register, both ways. ours is this module, whose own files
// are held by Network.
func UnlistedWaysOut(builds [][]Linked, ours string, register map[string]string) []string {
	carried := waysOutCarried(builds, ours)
	var findings []string
	for module, how := range carried {
		if register[module] == "" {
			findings = append(findings, fmt.Sprintf("%s brings a way out of this machine into the window (%s), and "+
				"guard.WindowWaysOut does not say what it does with it", module, how))
		}
	}
	for module := range register {
		if carried[module] == "" {
			findings = append(findings, module+" is listed in guard.WindowWaysOut and brings no way out, so the entry has to go")
		}
	}
	sort.Strings(findings)
	return findings
}

// waysOutCarried is every module in the builds, ours left out, that carries a way
// out, with one import that shows it.
func waysOutCarried(builds [][]Linked, ours string) map[string]string {
	carried := map[string]string{}
	for _, program := range builds {
		for _, pkg := range program {
			if pkg.Module == "" || pkg.Module == ours {
				continue
			}
			for _, importPath := range pkg.Imports {
				if opensConnections(importPath) {
					carried[pkg.Module] = pkg.Path + " imports " + importPath
				}
			}
		}
	}
	return carried
}
