package guard

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
)

// BusAllowed names the files that may speak to the session bus of a Linux
// desktop, with the names each takes from godbus and every string it writes.
//
// # Why the bus is gated
//
// The session bus reaches every service of the desktop: the portal that opens
// an address in the browser, the notifications, and the manager of a person's
// services, which starts any program it is asked to. A file free to call it
// could do what the network rule and SpawnAllowed refuse, while importing
// nothing either of them looks for. So a file speaking to the bus is named
// here, with the names it may take from godbus, as a file is in UnsafeAllowed.
//
// # Why every string, and not only the names
//
// What a file asks of the bus is never a name of godbus. It is a service, an
// object and a method, and each of them is a string. So the entry lists every
// string the file writes, in both directions: a string nobody listed is a
// finding, and so is a listed one the file no longer writes. A method nobody
// listed is then a string nobody listed, and widening what the file asks for
// is an edit to this list rather than a line nobody notices.
//
// # What it does not do
//
// It reads the tree as written, like the guards beside it. A string built at
// run time from parts that are not strings, as bytes or runes, is invisible
// here, and so is a call made with a value handed in from another file.
var BusAllowed = map[string]Bus{
	// The file chooser of the desktop portal, asked for a file or a folder
	// when a person presses a button for one, and nothing else (DEC-351).
	"internal/adapter/portal/chooser_linux.go": {
		Names: []string{"SessionBusPrivateNoAutoStartup", "Conn", "Call", "Variant", "MakeVariant", "Signal",
			"WithMatchInterface", "WithMatchMember", "ObjectPath"},
		Words: []string{
			"org.freedesktop.portal.Desktop", "/org/freedesktop/portal/desktop",
			"org.freedesktop.DBus.Properties.Get", "org.freedesktop.portal.FileChooser",
			"org.freedesktop.portal.FileChooser.OpenFile", "org.freedesktop.portal.FileChooser.SaveFile",
			"org.freedesktop.portal.Request", "Response", "org.freedesktop.portal.Request.Response",
			"org.freedesktop.portal.Request.Close",
			"version", "modal", "current_folder", "directory", "filters", "current_filter", "current_name",
			"uris", "*", "x11:", "file", "localhost",
		},
	},
}

// Bus is what one file may do with the session bus.
type Bus struct {
	// Names are the names the file may take from godbus.
	Names []string
	// Words are every string the file writes, the services, objects and
	// methods of the bus among them.
	Words []string
}

// busPackage is the import being controlled: the client of the bus the toolkit
// already brings into the window on Linux.
const busPackage = "github.com/godbus/dbus/v5"

// BusUse reports every place that speaks to the session bus outside what the
// list allows, in both directions. namedGate.use says what each kind of
// finding means, and wordsWritten what an allowed file is held to beyond its
// names.
func BusUse(root string, allowed map[string]Bus) ([]string, error) {
	names := make(map[string][]string, len(allowed))
	for file, entry := range allowed {
		names[file] = entry.Names
	}
	gate := namedGate{importPath: busPackage, list: "BusAllowed",
		beyondNames: func(parsed *ast.File, name string) []string {
			return wordsWritten(parsed, name, allowed[name].Words)
		}}
	return gate.use(root, names)
}

// wordsWritten reports every string a file writes that listed does not hold,
// and every one listed that the file no longer writes. The paths of its
// imports are not strings it writes, and the empty string names nothing on
// the bus, so neither is held to the list.
func wordsWritten(parsed *ast.File, name string, listed []string) []string {
	allowed := make(map[string]bool, len(listed))
	for _, word := range listed {
		allowed[word] = true
	}
	written := map[string]bool{}
	var findings []string
	ast.Inspect(parsed, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.ImportSpec:
			return false
		case *ast.BasicLit:
			if typed.Kind != token.STRING {
				return true
			}
			word, err := strconv.Unquote(typed.Value)
			if err != nil {
				word = typed.Value
			}
			if word == "" {
				return true
			}
			written[word] = true
			if !allowed[word] {
				findings = append(findings, fmt.Sprintf("%s writes %q, which its entry in guard.BusAllowed does not list",
					name, word))
			}
		}
		return true
	})
	for _, word := range listed {
		if !written[word] {
			findings = append(findings, fmt.Sprintf("%s no longer writes %q, so its entry in guard.BusAllowed is stale",
				name, word))
		}
	}
	return findings
}
