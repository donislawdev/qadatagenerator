// Package mcp lets an AI assistant app on this computer use the program through
// the Model Context Protocol: ask what it can make, plan a run, make the files
// and read what a run left (DEC-406).
//
// # A tool is a command of the command line
//
// Nearly every tool puts the arguments of a command together, runs that command
// inside this process and hands its words to the model. So an assistant is
// checked, refused and answered exactly as a person in a terminal is, and a new
// refusal of the command line is here the same day. This package adds what a
// command does not say: the first rows of a dataset, the damage this build
// knows, and the entries of a manifest a page at a time.
//
// # What is its own
//
// Who may do what. Nothing is allowed until the person says so
// (internal/assistants), that is read again at every call, and every path an
// assistant gives is held to the folders the person opened (places.go). What the
// model asks for may come from a page or a file it read, so all of it is hostile
// until shown otherwise.
//
// The shape of the server comes from Testing Files Generator, a sister project
// by the same author under the same license.
package mcp

import (
	"context"
	"encoding/json/jsontext"
	"io"
	"slices"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/mcp/protocol"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

// Connection is what one server is started with.
type Connection struct {
	// Store says what the person allows.
	Store Permission
	// Run is the command line. It is handed in because the command line starts
	// this server, so this package cannot know it.
	Run Runner
	// In and Out are the assistant app's end, Log is where a person looks to see
	// what was asked for.
	In       io.Reader
	Out, Log io.Writer
	// Longest is how long one call may work, and longestCall when it is zero.
	Longest time.Duration
}

// Permission is what the person allows, to be read. The type has no way to
// change it, so nothing in this package can.
type Permission interface {
	Load() (assistants.Settings, error)
}

// longestCall is how long one call may work before it is stopped. The shortest
// patience measured among the assistant apps is the 60 seconds of Codex, and an
// answer saying what to do instead has to fit in before that.
const longestCall = 45 * time.Second

// Serve answers one assistant app until it closes its end or ctx ends.
func Serve(ctx context.Context, con Connection) {
	log := protocol.NewLog(con.Log)
	s := &session{store: con.Store, cli: con.Run, longest: con.Longest, turn: make(chan struct{}, 1)}
	if s.longest == 0 {
		s.longest = longestCall
	}
	log.Say("started, version %s", version.Tool)
	protocol.Serve(ctx, s.host(), con.In, con.Out, log)
	log.End(time.Second)
}

// session is one connection to one assistant app.
type session struct {
	store   Permission
	cli     Runner
	longest time.Duration
	// turn holds one entry while a command runs, so that they run one at a time.
	turn chan struct{}
	// plans is what this connection planned.
	plans plans
}

// host is the session as the protocol serves it.
func (s *session) host() protocol.Host {
	offered := tools()
	host := protocol.Host{
		Name: assistants.ServerName, Title: "QA Data Generator", Version: version.Tool,
		Instructions: instructions, Prompts: prompts(), Say: say,
		Call: func(ctx context.Context, name string, arguments jsontext.Value) protocol.Result {
			i := slices.IndexFunc(offered, func(t offer) bool { return t.Name == name })
			return s.answer(ctx, offered[i], arguments)
		},
	}
	for _, t := range offered {
		host.Tools = append(host.Tools, t.Tool)
	}
	return host
}

// level is what the person has to have allowed for a tool to run.
type level int

const (
	reads level = iota + 1
	acts
)

// has reports whether the settings allow this level.
func (l level) has(set assistants.Settings) bool {
	return set.Read && (l == reads || set.Act)
}

// allowed is what the person allows right now. A file that cannot be read is
// asked again before it counts as a no: another program, a scanner or a backup,
// may be holding it for a moment, and a run would be stopped for that.
func (s *session) allowed() (assistants.Settings, error) {
	set, err := s.store.Load()
	for range 2 {
		if err == nil {
			break
		}
		time.Sleep(50 * time.Millisecond)
		set, err = s.store.Load()
	}
	return set, err
}

// call is one call of a tool.
type call struct {
	*session
	level level
	// set is what was allowed when the call began.
	set assistants.Settings
}

// still reports whether the call is still allowed: the same level, and every
// folder that was open when it began.
func (c *call) still() bool {
	set, err := c.allowed()
	if err != nil || !c.level.has(set) {
		return false
	}
	for _, folder := range c.set.Folders {
		if !slices.Contains(set.Folders, folder) {
			return false
		}
	}
	return true
}

// folders is the folders open to this call.
func (c *call) folders() folders { return c.set.Folders }

// answer runs one call and turns what it came to into what the protocol sends.
// It is the one place every call goes through, so what the person allows is
// asked here and nowhere else.
func (s *session) answer(ctx context.Context, t offer, arguments jsontext.Value) protocol.Result {
	set, err := s.allowed()
	switch {
	case err != nil:
		return protocol.Result{Refused: turnedOff + " " + sentence(err) + "."}
	case !set.Read:
		return protocol.Result{Refused: turnedOff}
	case !t.level.has(set):
		return protocol.Result{Refused: mayNotAct}
	}
	ctx, done := context.WithTimeoutCause(ctx, s.longest, errTooLong)
	defer done()
	text, err := t.run(ctx, &call{session: s, level: t.level, set: set}, arguments)
	if err != nil {
		return protocol.Result{Refused: sentence(err)}
	}
	return protocol.Result{Text: withoutHome(cut(text))}
}

// longestAnswer is the most characters of an answer. An app puts the whole of it
// before the model, who pays for every one, and Claude Code cuts what is longer
// than 25 000 tokens on its own, without saying what was lost.
const longestAnswer = 40_000

// cut is an answer of at most longestAnswer characters, which says so where it
// is cut.
func cut(text string) string {
	if len(text) <= longestAnswer {
		return text
	}
	kept := text[:longestAnswer]
	// Not in the middle of a character, and rather at the end of a line.
	for len(kept) > 0 && text[len(kept)]&0xC0 == 0x80 {
		kept = kept[:len(kept)-1]
	}
	return kept + "\n[The answer is cut here, because it is too long. Ask for less at a time.]"
}

const (
	turnedOff = "AI assistants are not allowed to use QA Data Generator on this computer. Ask the person to allow it: " +
		"in a terminal with qadg mcp allow read --folder <dir>, or in the window on the Settings screen. " +
		"It works from the next call, with no restart."
	mayNotAct = "The person lets assistants ask and read, and not make files. Ask them to allow it: " +
		"in a terminal with qadg mcp allow act --folder <dir>, or in the window on the Settings screen. " +
		"It works from the next call, with no restart."
)
