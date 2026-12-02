//go:build linux && !android

package portal

import (
	"context"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

// Kind is what a question asks for.
type Kind int

const (
	// File is a file that is there, to be read.
	File Kind = iota
	// Folder is a folder that is there.
	Folder
	// NewFile is a file to write, which may be there already. The portal
	// asks before one that is there is chosen.
	NewFile
)

// Sort is one kind of file offered, under the name a person reads for it.
type Sort struct {
	Name     string
	Patterns []string
}

// Question is one question to the portal.
type Question struct {
	Kind Kind
	// Parent is the window the chooser stands over, in the form the portal
	// reads (X11Parent), or nothing.
	Parent string
	Title  string
	// Sorts are offered first, and Everything, the name of every file, after
	// them. A folder is offered no kinds.
	Sorts      []Sort
	Everything string
	// In is the folder to start in, given only when it is there.
	In string
	// Name is the name offered for a NewFile.
	Name string
}

// Outcome is how a question ended.
type Outcome int

const (
	// Chosen is a path, or nothing when the person changed their mind.
	Chosen Outcome = iota
	// Elsewhere is an address that is not a file on a disk of this
	// computer, which the portal answered with.
	Elsewhere
	// Unanswered is no chooser shown, or one the portal ended without a
	// person. Whoever asked asks another way.
	Unanswered
)

// Answer is how a question ended, and the path or address it came with.
type Answer struct {
	Path    string
	Outcome Outcome
}

// X11Parent names an X11 window the way the portal reads it. A Wayland surface
// is named only through a protocol the toolkit does not speak, so a window
// there has no parent to give, and its chooser may open behind it.
func X11Parent(window uintptr) string {
	return "x11:" + strconv.FormatUint(uint64(window), 16)
}

// The names of the portal, its chooser and the request a question becomes,
// from the documentation of xdg-desktop-portal. Each is written out whole,
// because the guard on the bus reads them as written (guard.BusAllowed).
const (
	portalName       = "org.freedesktop.portal.Desktop"
	portalPath       = "/org/freedesktop/portal/desktop"
	propertiesGet    = "org.freedesktop.DBus.Properties.Get"
	chooserInterface = "org.freedesktop.portal.FileChooser"
	openFile         = "org.freedesktop.portal.FileChooser.OpenFile"
	saveFile         = "org.freedesktop.portal.FileChooser.SaveFile"
	requestInterface = "org.freedesktop.portal.Request"
	responseMember   = "Response"
	responseSignal   = "org.freedesktop.portal.Request.Response"
	requestClose     = "org.freedesktop.portal.Request.Close"
)

// folderVersion is the first version of the chooser that can choose a folder.
// An older one would show files where a folder was asked for.
const folderVersion = 3

// The answers a request ends with. Anything else is the portal ending it
// without a person.
const (
	responseChosen    = 0
	responseCancelled = 1
)

// globPattern is the kind of rule a pattern such as *.csv is.
const globPattern = 0

// signalRoom is how many signals may wait for the loop reading them. The
// connection is this question's own, so few arrive, and one more than the loop
// takes in a turn waits in a goroutine of the bus rather than being lost.
const signalRoom = 8

// closeWait is how long closing the chooser of a question a person stopped may
// take, and how long a portal still starting is waited for to say which
// request it made. A portal slower than that has nothing on the screen worth
// waiting for.
const closeWait = 2 * time.Second

// Ask puts one question to the portal and waits for its answer, or for asked
// to end, which is the person stopping choosing in the window and closes the
// chooser.
//
// It blocks: starting a portal that is not running yet can take seconds, the
// folder to start in may be on a share that answers slowly, and the answer
// comes when a person gives it. So it is called off the thread that draws.
func Ask(asked context.Context, question Question) Answer {
	// A connection of its own, never the shared one, so the only signals on
	// it are the ones this question asked for and closing it ends nothing
	// the toolkit is listening to. Without autostart, because starting a bus
	// would start a program, which this window does not do.
	bus, err := dbus.SessionBusPrivateNoAutoStartup()
	if err != nil {
		return Answer{Outcome: Unanswered}
	}
	defer func() { _ = bus.Close() }()
	if bus.Auth(nil) != nil || bus.Hello() != nil {
		return Answer{Outcome: Unanswered}
	}
	portal := bus.Object(portalName, portalPath)
	var version dbus.Variant
	if err := portal.CallWithContext(asked, propertiesGet, 0, chooserInterface, "version").Store(&version); err != nil {
		return notShown(asked)
	}
	if number, _ := version.Value().(uint32); question.Kind == Folder && number < folderVersion {
		return Answer{Outcome: Unanswered}
	}
	// Listening starts before the question is put, so an answer cannot
	// arrive in between and be missed.
	responses := make(chan *dbus.Signal, signalRoom)
	bus.Signal(responses)
	if bus.AddMatchSignal(dbus.WithMatchInterface(requestInterface), dbus.WithMatchMember(responseMember)) != nil {
		return Answer{Outcome: Unanswered}
	}
	method, options := put(question)
	// The question is put without waiting on it, because a person who stops
	// choosing before the portal has said which request it made still has a
	// chooser coming, and closing it needs that request.
	call := portal.Go(method, 0, make(chan *dbus.Call, 1), question.Parent, question.Title, options)
	var request dbus.ObjectPath
	select {
	case <-call.Done:
		if call.Err != nil || call.Store(&request) != nil {
			return Answer{Outcome: Unanswered}
		}
	case <-asked.Done():
		select {
		case <-call.Done:
			if call.Err == nil && call.Store(&request) == nil {
				closeTheChooser(bus, request)
			}
		case <-time.After(closeWait):
			// A portal this slow is still starting. The connection closes
			// on the way out, and a portal drops the requests of a caller
			// that is gone (measured with the GTK portal on 2026-12-02).
		}
		return Answer{}
	}
	for {
		select {
		case <-asked.Done():
			closeTheChooser(bus, request)
			return Answer{}
		case signal, open := <-responses:
			if !open {
				return Answer{Outcome: Unanswered}
			}
			if signal.Path == request && signal.Name == responseSignal {
				return answerOf(signal.Body)
			}
		}
	}
}

// notShown is what a question that failed before the chooser appeared ends
// with: nothing, when the person stopped choosing meanwhile, and Unanswered
// otherwise.
func notShown(asked context.Context) Answer {
	if asked.Err() != nil {
		return Answer{}
	}
	return Answer{Outcome: Unanswered}
}

// closeTheChooser closes the chooser of a request a person stopped. Its
// complaint is not heard, because a request that cannot be closed has ended
// already and left nothing on the screen.
func closeTheChooser(bus *dbus.Conn, request dbus.ObjectPath) {
	closing, done := context.WithTimeout(context.Background(), closeWait)
	defer done()
	_ = bus.Object(portalName, request).CallWithContext(closing, requestClose, 0).Err
}

// put is the method a question is put with and its options.
//
// Every file is offered after the kinds asked for. A folder is offered no
// kinds, since the portal shows only folders then. The folder to start in is
// given only when it is there, because a chooser told to start in a folder
// that is not there starts nowhere sensible.
func put(question Question) (string, map[string]dbus.Variant) {
	options := map[string]dbus.Variant{"modal": dbus.MakeVariant(true)}
	if info, err := os.Stat(question.In); err == nil && info.IsDir() {
		// The portal takes the folder as bytes ending in a zero, since a
		// name on Linux need not be text.
		options["current_folder"] = dbus.MakeVariant(append([]byte(question.In), 0))
	}
	if question.Kind == Folder {
		options["directory"] = dbus.MakeVariant(true)
		return openFile, options
	}
	if kinds := filtersOf(question.Sorts, question.Everything); len(kinds) > 0 {
		options["filters"] = dbus.MakeVariant(kinds)
		options["current_filter"] = dbus.MakeVariant(kinds[0])
	}
	if question.Kind == NewFile {
		if question.Name != "" {
			options["current_name"] = dbus.MakeVariant(question.Name)
		}
		return saveFile, options
	}
	return openFile, options
}

// filter is one kind of file the way the portal reads it: a name and the rules
// a file matches by. The order of the fields is the order on the bus.
type filter struct {
	Name  string
	Rules []rule
}

type rule struct {
	Kind    uint32
	Pattern string
}

// filtersOf is the kinds of file offered, and every file after them.
//
// The portal matches a pattern by case, where a name ending in .CSV is as much
// a file of columns as one ending in .csv, so each pattern is offered in both.
// A name mixing the two is reached under every file.
func filtersOf(sorts []Sort, everything string) []filter {
	if len(sorts) == 0 {
		return nil
	}
	kinds := make([]filter, 0, len(sorts)+1)
	for _, sort := range sorts {
		rules := make([]rule, 0, 2*len(sort.Patterns))
		for _, pattern := range sort.Patterns {
			rules = append(rules, rule{Kind: globPattern, Pattern: strings.ToLower(pattern)},
				rule{Kind: globPattern, Pattern: strings.ToUpper(pattern)})
		}
		kinds = append(kinds, filter{Name: sort.Name, Rules: rules})
	}
	return append(kinds, filter{Name: everything, Rules: []rule{{Kind: globPattern, Pattern: "*"}}})
}

// answerOf reads the answer a request ended with: its status and what was
// chosen. A body of any other shape is the portal not answering as documented.
func answerOf(body []any) Answer {
	if len(body) != 2 {
		return Answer{Outcome: Unanswered}
	}
	status, isStatus := body[0].(uint32)
	results, isResults := body[1].(map[string]dbus.Variant)
	if !isStatus || !isResults {
		return Answer{Outcome: Unanswered}
	}
	switch status {
	case responseChosen:
		addresses, _ := results["uris"].Value().([]string)
		if len(addresses) == 0 {
			return Answer{}
		}
		if path, onDisk := pathOf(addresses[0]); onDisk {
			return Answer{Path: path}
		}
		return Answer{Path: addresses[0], Outcome: Elsewhere}
	case responseCancelled:
		return Answer{}
	default:
		return Answer{Outcome: Unanswered}
	}
}

// pathOf is the path a file address names on this computer, and whether it
// names one.
//
// The address is read as an address, so %2B is a plus and a plus stays one,
// where reading it as a query would turn a plus into a space. An address with
// a host other than this computer, or another scheme, is a place the portal
// could not hand over as a file.
func pathOf(address string) (string, bool) {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Scheme != "file" || (parsed.Host != "" && parsed.Host != "localhost") ||
		!filepath.IsAbs(parsed.Path) {
		return "", false
	}
	return filepath.Clean(parsed.Path), true
}
