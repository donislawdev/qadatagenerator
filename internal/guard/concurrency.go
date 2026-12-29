package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"sort"
	"strconv"
)

// ConcurrencyAllowed lists the files permitted to start or coordinate
// concurrent work.
//
// It stood empty until the first command that writes files existed, which is
// what this guard was installed to make visible. The day it happened, putting
// the file here was a deliberate act rather than a line that slipped in, and
// the reason is written below rather than left to whoever finds the entry.
//
// # Why the one entry is here
//
// A signal is delivered to a program on a goroutine the runtime owns, so
// noticing one cannot be done without concurrency. The file listed keeps every
// concurrent thing about that in one place: it turns a signal into an answer to
// a question, and the run itself decides where to stop and removes its own
// temporary files on its own goroutine. Nothing else in the product knows a
// signal exists.
//
// # Why the second entry is here
//
// The toolkit draws on one thread, and a button is pressed on it. A run that
// damaged somebody else's file on that thread would hold it for as long as the
// file takes: the window would stop repainting, stop answering the keyboard and
// stop offering the way to stop the run. The three things a screen owes a person
// during a run are exactly the three that thread has to be free for, so this one
// is not a choice about speed.
//
// The file listed keeps every concurrent thing about that in one place, the way
// the first one does for signals. It starts the goroutine, hands the answer back
// through the toolkit's own call for it, and turns a person pressing a button
// into an answer the run asks for between records. The screens themselves stay
// single threaded and nothing else in the window knows a goroutine exists.
//
// Two entries, one per surface, and each one is the same shape: work that cannot
// be done where it was asked for, isolated in a file with nothing else in it. A
// third deserves the same paragraph, and if the paragraph is hard to write the
// concurrency is probably in the wrong place.
//
// 🔴 That second entry moved on 2026-09-01, from internal/gui/takeview to a
// package of its own, and the move is the point rather than a tidying. Two more
// things in the window turned out to need the same treatment and neither of them
// is on the screen that runs: reading somebody's file, which held the drawing
// thread for the length of the file on every screen that opens one, and noticing
// that the system has asked this program to stop, which the window did not do at
// all. Filing each beside the screen that wants it would have grown this list by
// one entry per screen, and a list nobody can read in one sitting is a list that
// stops being read. The entry is still one file, still one surface, and the
// paragraph above is still the whole of what it allows.
//
// # Why the third entry is here, and why it is not that shape
//
// 🔴 It starts no work at all, and saying otherwise would be the first step
// towards a list that grows by resemblance. It shares something, which is the
// other half of what this guard watches, so it is written out rather than filed
// beside the two above.
//
// A word list becomes a value by drawing an index inside its length, so a run
// asks for the whole list once per cell and used to read and split the file
// every time. Measured on 2026-08-26: one hundred thousand rows of four columns
// took 11.7 seconds with three word lists and 0.28 seconds without any, and a
// single surname cost 3695 string allocations. The lists are compiled into the
// binary and never change while it runs, so reading one twice is work with no
// answer attached.
//
// What is shared is a map from a locale and a name to a list. It is mutable in
// that entries are added to it, and its contents are not: every writer for a
// key stores an equal list, because the bytes come from the same embedded file
// and the parse is a pure function of them. So the rule the architecture states
// holds in the sense that matters here, which is that no output can depend on
// which goroutine got there first. That is the claim, and it is a claim about
// this code rather than a property the type gives for free.
//
// 🔴 The lists handed out are shared, so no caller may write through one or
// append to one without copying first. The one caller that filters a list does
// it through a zero capacity reslice, which forces the append to allocate. A
// test stands in front of that, because the change that would break it is one
// character long and nothing else would notice.
//
// 🔴 Since 2026-12-14 the same file also builds the registers of reference
// data, corpus.Once, and this paragraph is what lets it rather than a
// resemblance (DEC-371). A register is built out of the lists, the first time a
// value asks for it, so that a start of the program no longer pays 41 ms and
// 25 MB for postal codes nobody asked for. The claim is the one above, one
// level up: the build is a pure function of the embedded bytes, it runs once
// whichever goroutine asks first and the others wait for it, and what it builds
// is never written after. One function here keeps every register of every
// provider out of this list, where one file per register would have grown it
// by resemblance.
//
// # Why the fourth entry is here, and why it is not in the third file
//
// It starts no work either. It remembers which entries of a word list fit a
// limit on length, because a field with a limit used to measure the whole list
// once per value (found by an outside review on 2026-10-22). The limit comes
// from whoever wrote the recipe or typed it into a window, so a memory kept for
// the whole process beside the lists in the third file would be keyed by input
// and would grow with every limit somebody tried. It is kept by one source of
// values instead, which lives for one run, and it is gone with it.
//
// The lock is there because a source is a value. Its copies share the memory,
// and nothing in the type stops a copy from reaching another goroutine. On
// 2026-10-28 no source was used by two goroutines, read at every place one is
// made, and a rule saying it never will be has nothing enforcing it. The answer
// for a key is a pure function of the list and the limit, so no output can
// depend on which goroutine asked first.
//
// # Why the fifth entry is here
//
// It starts one goroutine on a thread of its own and waits for it to end. That
// thread shows the dialog Windows draws when the window stops and nobody hears
// its error channel (B-413). A dialog like that keeps every window of its
// thread answering while it waits, and after a panic the toolkit's window still
// lives on the main thread, so a dialog shown there would call back into a
// toolkit that has just failed. It shares nothing but the two texts of the
// dialog, written before the goroutine starts and never again, and no output of
// the product passes through it.
//
// # Why the sixth entry is here
//
// It asks the file chooser of a Linux desktop and waits for a person to answer,
// which takes as long as they take (DEC-351). It waits on two channels, the
// signals of a connection to the bus it opened for that one question and the
// window saying the person stopped choosing, and closes the connection before
// it returns, so nothing it started outlives the question. It shares nothing:
// the question goes in as a value and the answer comes back as one. The
// goroutine it runs on is the window's own reading goroutine
// (background.ReadInBackground), so this file starts none.
//
// # Why the seventh entry is here
//
// It asks the file chooser of Windows, which the same reading goroutine waits
// on (DEC-351). The dialog has to run on a thread set up for COM and held for
// it, and a goroutine of the window's own is not that, so the file starts one
// goroutine, holds it to its thread for good, and waits for the one answer it
// sends. Holding it for good is the point: the goroutine ends on that thread,
// and Go ends the thread with it, together with any window the shell left on
// it. It shares nothing: the question goes in as a value and the answer, or a
// fault, comes back as one.
//
// # Why the entries of the server for AI assistants are here
//
// An app sends calls side by side, cancels one while it works, and may stop
// reading at any moment, so the server has to listen while it works
// (DEC-406). In internal/mcp/protocol one goroutine reads, one writes the
// answers, one the log, and each call has its own. They share the list of the
// calls that run, behind a lock, and lines handed over by a channel. In
// internal/mcp one place, a channel of one, lets a single command run at a time,
// and beside it one goroutine asks every second whether the person still allows
// it. The list of plans has a lock.
//
// No data the product makes depends on any of this: a command runs whole on the
// goroutine of its call, by the same code a terminal runs.
//
// # Why a guard rather than a rule in a document
//
// The architecture already says the result is assembled by row number and
// never by whichever goroutine finished first, and that nothing mutable is
// shared. Those sentences have no enforcement, and a rule with no enforcement
// is a sentence that outlives the decade unchanged.
//
// The race detector catches a race that a test actually triggers. This catches
// the code that could have one before any test has to be lucky. The two answer
// different halves of the same question and neither replaces the other.
//
// # What it does not cover
//
// Adding a file here says a person thought about it. It does not say they were
// right. The rules the architecture states, that the output is ordered by row
// and that nothing mutable is shared, are still on whoever writes the code.
var ConcurrencyAllowed = map[string]bool{
	"internal/cli/signals.go":                    true,
	"internal/gui/background/background.go":      true,
	"internal/adapter/provider/corpus/corpus.go": true,
	"internal/adapter/values/fitted.go":          true,
	"cmd/qadg-gui/console_windows.go":            true,
	"internal/adapter/chooser/portal_linux.go":   true,
	"internal/adapter/chooser/dialog_windows.go": true,
	"internal/mcp/mcp.go":                        true,
	"internal/mcp/plans.go":                      true,
	"internal/mcp/turn.go":                       true,
	"internal/mcp/protocol/log.go":               true,
	"internal/mcp/protocol/server.go":            true,
	"internal/mcp/protocol/wire.go":              true,
}

// concurrencyPackages are imports whose whole purpose is coordinating work
// between goroutines.
//
// context is deliberately absent. Cancellation travels through it, but a
// context on its own starts nothing and shares nothing, and refusing it would
// push somebody towards a worse way of passing deadlines around.
//
// os/signal is here for a reason found while writing the first entry in the
// list above. It hands a program values from a goroutine of its own, and one of
// its functions builds the whole arrangement without the caller writing go,
// chan or select anywhere. Concurrency would then enter through a file that
// looks entirely ordinary, which is the one thing this guard exists to stop.
//
// time is not here, because nearly every file may need a duration, and the one
// function of it that starts work elsewhere is reported by name instead:
// time.AfterFunc runs the function it is handed on a goroutine of its own, with
// no go written anywhere. The same day, 2026-11-12, waiting on a channel and
// sending on one became findings as well. A ticker or a timer hands out a
// channel the file never declares, so until then a file could wait on one and
// pass. Found while writing the first timer of the product, the way os/signal
// was found while writing the first signal.
var concurrencyPackages = map[string]bool{
	"sync":        true,
	"sync/atomic": true,
	"os/signal":   true,
}

// Concurrency reports every place that starts or coordinates concurrent work
// outside the files allowed to.
//
// It reads the syntax tree rather than the text, so the word chan in a comment
// and the phrase go func inside a message are not findings. A guard that fires
// on prose gets switched off, and one switched off is worse than absent
// because nobody notices the day it stops looking.
func Concurrency(root string, allowed map[string]bool) ([]string, error) {
	var findings []string

	// A test may start a goroutine, because proving that something is safe under
	// concurrency needs concurrency to prove it with, and this walk leaves tests
	// out.
	walkErr := eachProductFile(root, ".", func(path, name string) error {
		if allowed[name] {
			return nil
		}
		found, err := concurrencyIn(path, name)
		findings = append(findings, found...)
		return err
	})
	if walkErr != nil {
		return nil, walkErr
	}

	sort.Strings(findings)
	return findings, nil
}

func concurrencyIn(path, name string) ([]string, error) {
	fileSet := token.NewFileSet()
	parsed, err := parser.ParseFile(fileSet, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}

	var findings []string
	at := func(node ast.Node, what string) {
		findings = append(findings, fmt.Sprintf("%s:%d %s", name, fileSet.Position(node.Pos()).Line, what))
	}

	for _, spec := range parsed.Imports {
		unquoted, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		if concurrencyPackages[unquoted] {
			at(spec, "imports "+unquoted)
		}
	}
	timeName, err := importedAs(parsed, "time")
	if err != nil {
		return nil, err
	}

	ast.Inspect(parsed, func(node ast.Node) bool {
		if what := startsWork(node, timeName); what != "" {
			at(node, what)
		}
		return true
	})
	return findings, nil
}

// startsWork is what one piece of a file does with work running side by side, or
// nothing. timeName is the name the file imports time under.
func startsWork(node ast.Node, timeName string) string {
	const later = "runs a function on a goroutine of its own"
	switch n := node.(type) {
	case *ast.GoStmt:
		return "starts a goroutine"
	case *ast.ChanType:
		return "declares a channel"
	case *ast.SelectStmt:
		return "waits on several channels"
	case *ast.SendStmt:
		return "sends on a channel"
	case *ast.UnaryExpr:
		if n.Op == token.ARROW {
			return "waits on a channel"
		}
	case *ast.SelectorExpr:
		if selectorOf(n, timeName, "AfterFunc") {
			return later
		}
	case *ast.Ident:
		if timeName == "." && n.Name == "AfterFunc" {
			return later
		}
	}
	return ""
}
