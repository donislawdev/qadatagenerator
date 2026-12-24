package requestparts

import (
	"os"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/gui/fynetheme"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// The real theme, because everything here is drawn with paint, which asks it for
// sizes by name.
func TestMain(m *testing.M) {
	application := test.NewApp()
	application.Settings().SetTheme(fynetheme.Current())
	os.Exit(m.Run())
}

// said is every word drawn in some objects.
func said(objects ...fyne.CanvasObject) string {
	var words []string
	for _, object := range objects {
		switch typed := object.(type) {
		case *widget.Label:
			words = append(words, typed.Text)
		case *canvas.Text:
			words = append(words, typed.Text)
		case *widget.RichText:
			words = append(words, typed.String())
		case *fyne.Container:
			words = append(words, said(typed.Objects...))
		}
	}
	return strings.Join(words, "\n")
}

// sending is the controls with a tool chosen, and how many times they said that
// something changed.
func sending(t *testing.T, tool string) (*Sending, *int) {
	t.Helper()
	told := 0
	s := New(i18n.English, func() { told++ })
	s.ChooseTool(tool)
	if !s.Asked() || told != 1 {
		t.Fatalf("choosing %s left asked %v and was told %d times", tool, s.Asked(), told)
	}
	return s, &told
}

// The line for a terminal and what the run is asked for say the same thing, and
// a control left where it started adds nothing to the line.
func TestTheLineSaysWhatTheControlsAskFor(t *testing.T) {
	s, _ := sending(t, requests.K6)
	line := func() string { return s.Flags(commandline.New(commandline.Generate)).String() }
	if bare := line(); !strings.HasSuffix(bare, commandline.Requests+" "+requests.K6) {
		t.Errorf("a tool and nothing else reads %q", bare)
	}
	s.UseAddress("", "http://localhost/a")
	s.UseMethod("PUT")
	s.UseStatuses("201", "4xx")
	s.Tick(true, true)
	for _, part := range []string{
		commandline.URL + " http://localhost/a", commandline.Method + " PUT", commandline.Accept + " 201",
		commandline.Reject + " 4xx", commandline.Auth + " " + requests.Bearer, commandline.SendOriginal,
	} {
		if !strings.Contains(line(), part) {
			t.Errorf("the line does not carry %q: %q", part, line())
		}
	}
	wanted := s.Wanted()
	if wanted.Tool != requests.K6 || !slices.Equal(wanted.Addresses, []string{"http://localhost/a"}) ||
		wanted.Method != "PUT" || wanted.Auth != requests.Bearer || !wanted.Originals ||
		wanted.Statuses.VerdictOf(200) != response.Errored || wanted.Statuses.VerdictOf(404) != response.Rejected {
		t.Errorf("the run is asked for %+v", wanted)
	}
	s.tool.SetSelected(i18n.English.T(i18n.TakeSettingNone))
	if s.Asked() || strings.Contains(line(), "--") || s.Wanted().Tool != "" {
		t.Errorf("with no tool the line is %q and the run is asked for %+v", line(), s.Wanted())
	}
}

// An address somebody has only begun to type is not refused, one that cannot be
// used is, and either way nothing is asked for until there is one.
func TestAnAddressIsRefusedOnlyOnceThereIsEnoughOfIt(t *testing.T) {
	s, _ := sending(t, requests.Curl)
	for _, c := range []struct {
		typed               string
		unfinished, refused bool
	}{
		{"", true, false}, {"  ", true, false}, {"h", true, false}, {"HTTPS://", true, false},
		{"http://localhost:8080/a", false, false}, {"localhost", false, true}, {"ftp://host", false, true},
	} {
		s.UseAddress("", c.typed)
		if s.Unfinished() != c.unfinished || s.Refusal().Refused() != c.refused {
			t.Errorf("%q: unfinished %v, refused %v", c.typed, s.Unfinished(), s.Refusal())
		}
		if ready := !c.unfinished && !c.refused; s.Ready() != ready || (s.Wanted().Tool != "") != ready {
			t.Errorf("%q: ready %v and asked for %+v", c.typed, s.Ready(), s.Wanted())
		}
	}
}

// Every table has a field for its address, a table that is renamed takes what was
// typed with it, and a long recipe gets a sentence in place of a wall of fields.
func TestTheAddressesFollowTheTables(t *testing.T) {
	s, _ := sending(t, requests.Curl)
	s.List([]Entity{{Name: "customer"}, {Name: "order", Parent: "customer"}})
	s.UseAddress("customer", "http://localhost/c")
	if drawn := said(s.addresses.box); !strings.Contains(drawn, "Address for customer") ||
		!strings.Contains(drawn, "Address for order") {
		t.Errorf("two tables are drawn as %q", drawn)
	}
	if hint := s.addresses.field("order").PlaceHolder; !strings.Contains(hint, "customer") {
		t.Errorf("the field of a table that goes inside another says %q", hint)
	}
	if s.List([]Entity{{Name: "customer"}, {Name: "order", Parent: "customer"}}) || s.List(nil) {
		t.Error("the same tables, or none while a recipe cannot be read, changed what is asked for")
	}
	if !s.List([]Entity{{Name: "client"}, {Name: "order", Parent: "client"}}) {
		t.Error("a renamed table with an address was not said to change what is asked for")
	}
	if got := s.Wanted().Addresses; !slices.Equal(got, []string{"client=http://localhost/c"}) {
		t.Errorf("after the renaming the run is asked for %q", got)
	}

	many := make([]Entity, palette.AddressFieldsShown+3)
	for at := range many {
		many[at] = Entity{Name: "t" + strings.Repeat("x", at)}
	}
	s.List(many)
	if fields := len(s.addresses.listed()); fields != palette.AddressFieldsShown ||
		!strings.Contains(said(s.addresses.box), ": 3.") {
		t.Errorf("%d tables get %d fields and %q", len(many), fields, said(s.addresses.box))
	}
}

// A field made while a run goes on is out of reach like the ones beside it.
func TestAFieldForANewTableIsOutOfReachDuringARun(t *testing.T) {
	s, _ := sending(t, requests.Curl)
	for _, control := range s.Controls() {
		control.Disable()
	}
	s.List([]Entity{{Name: "a"}, {Name: "b"}})
	if !s.addresses.field("b").Disabled() {
		t.Error("a table that appeared during a run can be typed about")
	}
	for _, control := range s.Controls() {
		control.Enable()
	}
	if s.addresses.field("b").Disabled() {
		t.Error("the field stayed out of reach after the run")
	}
}

// Statuses that cannot be read are refused by the name of their field, and the
// last ones that could be read go on meaning what they meant.
func TestStatusesThatCannotBeReadLeaveTheLastOnesStanding(t *testing.T) {
	told := 0
	s := NewStatuses(i18n.English, func() { told++ })
	s.Type("201", "409")
	if s.Refusal().Refused() || s.Reading().VerdictOf(409) != response.Rejected || told == 0 {
		t.Fatalf("usable statuses: refused %v, 409 is %v, told %d", s.Refusal(), s.Reading().VerdictOf(409), told)
	}
	for _, c := range []struct{ accept, reject, field, says string }{
		{"20", "409", "Accepted statuses", "20"}, {"201", "4xx,", "Rejected statuses", ""},
		{"2xx", "201", "Rejected statuses", "201"},
	} {
		s.Type(c.accept, c.reject)
		if wrong := s.Refusal(); !strings.HasPrefix(wrong.What, c.field) || !strings.Contains(wrong.What, c.says) ||
			wrong.Instead == "" {
			t.Errorf("%q and %q are answered with %+v", c.accept, c.reject, wrong)
		}
		if s.Reading().VerdictOf(409) != response.Rejected {
			t.Errorf("%q and %q lost what 409 meant", c.accept, c.reject)
		}
	}
	s.Type("", "")
	if s.Refusal().Refused() || s.Reading().VerdictOf(200) != response.Accepted {
		t.Errorf("two empty fields are refused %v rather than read the usual way", s.Refusal())
	}
	if line := s.Flags(commandline.New(commandline.Verify)).String(); strings.Contains(line, commandline.Accept) {
		t.Errorf("two empty fields add to the line: %q", line)
	}
}

// What a run left is said with the command that sends it, which the button beside
// it copies, and a token is asked for before that command.
func TestWhatToDoWithTheRequestsOfARun(t *testing.T) {
	for _, tool := range requests.Tools() {
		s, _ := sending(t, tool.Name)
		copied := &shelf{}
		s.Clipboard = copied
		made := Made{Sends: requests.Settings{Tool: tool, Bearer: true}, Dir: "runs", All: 7, Originals: 2, Damaged: true}
		drawn := said(s.After(made)...)
		_, command := made.Sends.Run()
		first := strings.Index(drawn, "environment variable "+requests.TokenVariable+" first")
		at := strings.Index(drawn, "Open a terminal")
		here := strings.Index(drawn, i18n.English.T(i18n.RequestsSendTokenHere))
		if !strings.Contains(drawn, "7 requests for "+tool.Title) {
			t.Errorf("%s: the card does not count the requests: %q", tool.Name, drawn)
		}
		// A command with a place for the token is explained after it, and one that
		// reads the token from somewhere needs it there before it is run.
		if strings.Contains(command, "<token>") {
			if first >= 0 || here < at {
				t.Errorf("%s: the token goes into the command and the card says %q", tool.Name, drawn)
			}
		} else if here >= 0 || first < 0 || at < first {
			t.Errorf("%s: the token is read from a variable and the card says %q", tool.Name, drawn)
		}
		if compares := strings.Contains(drawn, "Check results"); compares != (tool.Results != "") {
			t.Errorf("%s: the card sends to Check results %v, and the tool writes %q", tool.Name, compares, tool.Results)
		}
		s.copied.Tapped(&fyne.PointEvent{})
		if copied.held != command {
			t.Errorf("%s: the button copied %q, want %q", tool.Name, copied.held, command)
		}
	}
	if s, _ := sending(t, requests.Curl); len(s.After(Made{})) != 0 || len(s.Before(Told{Copies: true})) != 0 {
		t.Error("a run without requests has something said about them")
	}
}

// shelf is a clipboard that remembers.
type shelf struct{ held string }

func (s *shelf) SetContent(content string) { s.held = content }
func (s *shelf) Content() string           { return s.held }
