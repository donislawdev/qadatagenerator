package protocol

import (
	"context"
	"encoding/json/jsontext"
	"runtime/debug"
	"slices"
	"time"
)

// mostCalls is how many tool calls run at once.
const mostCalls = 4

func (s *Server) inUse(i id) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, used := s.calls[i]
	return used
}

// call starts a tool on a goroutine of its own, so a long one never holds up a
// ping or a cancel.
func (s *Server) call(ctx context.Context, m message, version string) *Error {
	name, _ := m.params.text("name")
	if !slices.ContainsFunc(s.host.Tools, func(t Tool) bool { return t.Name == name }) {
		return errorf(codeInvalidParams, "there is no tool %q: tools/list names every tool", Clean(name, 60))
	}
	arguments := m.params["arguments"]
	if arguments == nil || arguments.Kind() == 'n' {
		arguments = jsontext.Value("{}")
	}
	ctx, cancel := context.WithCancel(ctx)
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.calls) >= mostCalls {
		cancel()
		return errorf(codeBusy, "%d tool calls are already running: wait for one to finish", mostCalls)
	}
	s.calls[m.id] = cancel
	s.running.Go(func() {
		// The id stays taken until the answer is on its way, not only worked
		// out: until then it is still in use and the call still counts.
		defer func() {
			cancel()
			s.mu.Lock()
			delete(s.calls, m.id)
			s.mu.Unlock()
		}()
		s.run(ctx, m, name, arguments, version)
	})
	return nil
}

// run runs a tool and sends what it came to. A call the client cancelled gets
// no answer, as the specification wants.
func (s *Server) run(ctx context.Context, m message, name string, arguments jsontext.Value, version string) {
	started := time.Now()
	result, broken := s.guarded(ctx, name, arguments)
	took := time.Since(started).Milliseconds()
	switch {
	case ctx.Err() != nil:
		s.log.Say("%s: cancelled, nothing sent (%d ms)", name, took)
	case broken:
		s.send(refusal(m.id, errorf(codeInternal, "the tool %s failed inside this program. The log of the server says why", name), ""))
	case result.Refused != "":
		s.log.Say("%s: refused, %s (%d ms)", name, Clean(result.Refused, 160), took)
		s.send(answer(m.id, complete(object{"content": said(result.Refused), "isError": true}, version, s.info(), false)))
	default:
		s.log.Say("%s: answered (%d ms)", name, took)
		s.send(answer(m.id, complete(object{"content": said(result.Text)}, version, s.info(), false)))
	}
}

// said is an answer as every client takes one. The specification has a second
// place for the same answer as an object, and it is left out on purpose: an app
// may hand the model both, which doubles what each call costs.
//
// What no screen shows goes out spelled as an escape, so the model reads that
// it is there and not what it says.
func said(text string) []object {
	return []object{{"type": "text", "text": string(escaped([]byte(text), unseen))}}
}

// guarded runs a tool so that a fault in it ends the call and not the server.
func (s *Server) guarded(ctx context.Context, name string, arguments jsontext.Value) (result Result, broken bool) {
	defer func() {
		if fault := recover(); fault != nil {
			broken = true
			s.log.Say("%s: failed: %v\n%s", name, fault, debug.Stack())
		}
	}()
	return s.host.Call(ctx, name, arguments), false
}
