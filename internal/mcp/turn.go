package mcp

import (
	"context"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Command is one command of the command line, put together by a tool.
//
// The verb and the names of the flags are written in this package and never come
// from the model. A value goes behind an equals sign and an argument behind two
// dashes, so neither can be read as a flag.
type Command struct {
	Verb  string
	Flags []string
	Rest  []string
	// Stdin is what the command reads where an argument is -.
	Stdin string
	// From is the folder its paths are counted from.
	From string
}

// Args is the command as the command line reads it.
func (c Command) Args() []string {
	args := append([]string{c.Verb}, c.Flags...)
	return append(append(args, "--"), c.Rest...)
}

// flag adds a flag with its value, or nothing for a value nobody gave.
func (c *Command) flag(name, value string) {
	if value != "" {
		c.Flags = append(c.Flags, name+"="+value)
	}
}

// with is the command with one more switch, leaving the command as it was.
func (c Command) with(name string) Command {
	c.Flags = append([]string{name}, c.Flags...)
	return c
}

// typed is the command as a person types it. A recipe that came as text has to
// be in a file by then, and file is what it is called.
func (c Command) typed(file string) string {
	words := []string{"qadg", c.Verb}
	for _, rest := range c.Rest {
		if rest == commandline.StandardInput {
			rest = file
		}
		words = append(words, commandline.Word(rest))
	}
	for _, flag := range c.Flags {
		words = append(words, commandline.Word(flag))
	}
	return strings.Join(words, " ")
}

// Ending is how a command ended.
type Ending int

const (
	// Refused is a command that did not do what it was asked. Its log says why.
	Refused Ending = iota
	// Done is a command that did it, a finding about somebody's data included: a
	// wrong number that inspect was asked about is an answer.
	Done
	// Stopped is a command ended by the halt it was given.
	Stopped
)

// Runner runs a command inside this process. What the command prints goes to
// data and to log, and halt is asked whether to go on.
type Runner func(command Command, halt generate.Halt, data, log io.Writer) Ending

// Why a call that was working is stopped.
var (
	errTooLong   = errors.New("it was still working after its time was up")
	errTakenBack = errors.New("the person took the permission back")
)

// stopped is a command that was stopped, and why.
type stopped struct{ why error }

func (e *stopped) Error() string {
	switch {
	case errors.Is(e.why, errTakenBack):
		return "This was stopped, because the person took the permission back while it was working. Nothing it made is left."
	case errors.Is(e.why, errTooLong):
		return "This was stopped, because it takes longer than one call may take. Nothing it made is left."
	default:
		return "This was stopped, because the connection is closing. Nothing it made is left."
	}
}

func (e *stopped) Unwrap() error { return e.why }

// halting is the question whether a call has ended, as the engine asks it.
type halting func() error

// Stopped is asked between rows, so it does nothing but look.
func (ended halting) Stopped() error {
	if ended() == nil {
		return nil
	}
	return fault.New(fault.Interrupted, "stopped from outside")
}

// looksAgain is how often a command at work is held against the permission.
const looksAgain = time.Second

// working does what takes a processor or a lot of memory, one at a time: an app
// sends calls side by side. What the person allows is asked again after the wait
// and all the while the work goes on, so taking it back ends it.
func (c *call) working(ctx context.Context, work func(ctx context.Context) (string, error)) (string, error) {
	ctx, release, err := c.take(ctx)
	if err != nil {
		return "", err
	}
	defer release()
	text, err := work(ctx)
	if err != nil && ctx.Err() != nil {
		// Whatever it was in the middle of, this is why it ended. Work that was
		// done by then is done, and its answer says what it left.
		return "", &stopped{why: context.Cause(ctx)}
	}
	return text, err
}

// command is a call that is one command and nothing else.
func (c *call) command(ctx context.Context, command Command) (string, error) {
	return c.working(ctx, func(ctx context.Context) (string, error) { return c.runs(ctx, command) })
}

// runs runs one command and gives what it said, the data before the log. Only
// inside working.
func (c *call) runs(ctx context.Context, command Command) (string, error) {
	var data, log strings.Builder
	switch c.cli(command, halting(ctx.Err), &data, &log) {
	case Done:
		return joined(data.String(), log.String()), nil
	case Stopped:
		return "", &stopped{why: context.Cause(ctx)}
	default:
		return "", refusal(joined(log.String(), data.String()))
	}
}

// take waits for the turn of this call, and gives a context that ends with the
// permission.
func (c *call) take(ctx context.Context) (context.Context, func(), error) {
	select {
	case c.turn <- struct{}{}:
	case <-ctx.Done():
		return nil, nil, &stopped{why: context.Cause(ctx)}
	}
	if !c.still() {
		<-c.turn
		return nil, nil, &stopped{why: errTakenBack}
	}
	ctx, end := context.WithCancelCause(ctx)
	watched := make(chan struct{})
	go func() {
		defer close(watched)
		c.watch(ctx, end)
	}()
	return ctx, func() { end(nil); <-watched; <-c.turn }, nil
}

// watch ends the work when the person takes the permission back.
func (c *call) watch(ctx context.Context, end context.CancelCauseFunc) {
	again := time.NewTicker(looksAgain)
	defer again.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-again.C:
			if !c.still() {
				end(errTakenBack)
				return
			}
		}
	}
}

// joined is the parts of an answer that say something, a line apart.
func joined(parts ...string) string {
	var kept []string
	for _, part := range parts {
		if strings.TrimSpace(part) != "" {
			kept = append(kept, strings.Trim(part, "\r\n"))
		}
	}
	return strings.Join(kept, "\n")
}
