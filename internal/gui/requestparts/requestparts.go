// Package requestparts is the controls that ask for the records as requests to an
// API, and what a screen says about them before and after a run.
//
// Two screens write data, the one with a recipe and the one that damages a file,
// and both can write it as requests too. What differs between them is only which
// tables there are to send, so everything else is here once.
//
// Nothing here sends anything. The files are run by the tool chosen in the list.
package requestparts

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/prose"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// Refusal is why the requests cannot be written, and what to do about it.
type Refusal struct{ What, Instead string }

// Refused is a refusal of the mode, as this window says it.
func Refused(err error) Refusal {
	if err == nil {
		return Refusal{}
	}
	return Refusal{What: prose.Standalone(err.Error()), Instead: prose.Standalone(fault.InsteadOf(err))}
}

// Refused reports whether there is one.
func (r Refusal) Refused() bool { return r != Refusal{} }

// OnScreen is the refusal with the mark of a warning.
func (r Refusal) OnScreen(text i18n.Catalogue) fyne.CanvasObject {
	lines := []fyne.CanvasObject{paint.Marked(paint.IconWarn, palette.StateWarning, paint.Paragraph(r.What))}
	if r.Instead != "" {
		lines = append(lines, paint.Paragraph(text.T(i18n.TakeRefusalInstead)+": "+r.Instead))
	}
	return paint.Column(palette.NameStepTight, lines...)
}

// Sending is the controls that ask for the requests: the tool they are written
// for, and once there is one, where they go, how they are sent and what the
// answers mean.
type Sending struct {
	text    i18n.Catalogue
	changed func()
	// Clipboard is where the command that sends the requests is copied to, or nil
	// on a screen that is drawn rather than used.
	Clipboard parts.Clipboard

	tool      *parts.Select
	picked    requests.Tool
	addresses *addresses
	method    *parts.Select
	statuses  *Statuses
	token     *parts.Check
	originals *parts.Check
	// rest is everything but the list of tools, which is there only once one is
	// chosen, and holds is where a screen put it.
	rest  fyne.CanvasObject
	holds *fyne.Container

	// copied is the button beside the command that sends the requests of the last
	// run. Kept, so that drawing the card again does not take the keyboard off it.
	command string
	copied  *parts.Button
}

// New is the controls with no tool chosen. changed is told whenever any of them
// changes.
func New(text i18n.Catalogue, changed func()) *Sending {
	s := &Sending{text: text, changed: changed}
	s.addresses = newAddresses(text, changed)
	s.addresses.list([]Entity{{}})
	s.statuses = NewStatuses(text, changed)
	s.method = parts.NewSelect(requests.Methods(), func(string) { s.changed() })
	s.method.Selected = requests.Methods()[0]
	// Something is always chosen in both lists, so neither has to be as wide as
	// the words a list shows while nothing is.
	s.method.PlaceHolder = requests.Methods()[0]
	s.token = parts.NewCheck(text.T(i18n.RequestsToken), func(bool) { s.changed() })
	s.originals = parts.NewCheck(text.T(i18n.RequestsOriginals), func(bool) { s.changed() })
	s.tool = parts.NewSelect(s.choices(), s.choose)
	s.tool.Selected = text.T(i18n.TakeSettingNone)
	s.tool.PlaceHolder = s.tool.Selected
	s.copied = parts.NewButton(text.T(i18n.CommandCopy), s.copy)
	s.copied.ShowIcon(paint.IconCopy)
	s.copied.Confirmed = text.T(i18n.CommandCopied)
	s.holds = container.NewStack()
	s.lay()
	return s
}

// choices is no tool, and then every one by the name its makers give it.
func (s *Sending) choices() []string {
	named := []string{s.text.T(i18n.TakeSettingNone)}
	for _, tool := range requests.Tools() {
		named = append(named, tool.Title)
	}
	return named
}

func (s *Sending) choose(title string) {
	s.picked = requests.Tool{}
	for _, tool := range requests.Tools() {
		if tool.Title == title {
			s.picked = tool
		}
	}
	if s.Asked() {
		s.rest.Show()
	} else {
		s.rest.Hide()
	}
	s.holds.Refresh()
	s.changed()
}

func (s *Sending) lay() {
	how := paint.Row(palette.NameStepRelated, append([]fyne.CanvasObject{
		paint.FieldLabel(s.text.T(i18n.RequestsMethod), s.method.OnScreen())}, s.statuses.Fields()...)...)
	tick := func(box *parts.Check, note string) fyne.CanvasObject {
		return paint.Column(palette.NameStepHairline,
			paint.AtLeast(0, palette.ControlHeight, box.OnScreen()), paint.Paragraph(note))
	}
	s.rest = paint.Column(palette.NameStepRelated, s.addresses.box,
		paint.Column(palette.NameStepTight, how, s.statuses.Note()),
		tick(s.token, fmt.Sprintf(s.text.T(i18n.RequestsTokenNote), requests.TokenVariable)),
		tick(s.originals, s.text.T(i18n.RequestsOriginalsNote)))
	s.rest.Hide()
}

// Under stands the rest of the controls under the line of the screen that holds
// the list of tools, which is Chooser. The rest takes no room at all until a tool
// is chosen, not even the distance between two lines, because most runs ask for
// none and the button that starts them stands right under.
func (s *Sending) Under(line fyne.CanvasObject) fyne.CanvasObject {
	s.holds = paint.Column(palette.NameStepRelated, line, s.rest)
	return s.holds
}

// Chooser is the list of tools under its label, for the line a screen puts it in.
func (s *Sending) Chooser() fyne.CanvasObject {
	return paint.FieldLabel(s.text.T(i18n.RequestsFor), s.tool.OnScreen())
}

// Controls are what a run puts out of reach.
func (s *Sending) Controls() []fyne.Disableable {
	return append([]fyne.Disableable{s.tool, s.addresses, s.method, s.token, s.originals}, s.statuses.Controls()...)
}

// List says which tables there are to send, and reports whether that changed what
// is asked for: an address written for a table goes with it when it is renamed.
func (s *Sending) List(entities []Entity) bool {
	if len(entities) == 0 {
		return false
	}
	before := s.addresses.typed()
	s.addresses.list(entities)
	return s.Asked() && !slices.Equal(before, s.addresses.typed())
}

// Asked reports whether a tool is chosen.
func (s *Sending) Asked() bool { return s.picked.Name != "" }

// Unfinished reports whether a tool is chosen and there is no address yet.
func (s *Sending) Unfinished() bool { return s.Asked() && s.addresses.unfinished() }

// Refusal is what is wrong with what was typed, if anything is.
func (s *Sending) Refusal() Refusal {
	if !s.Asked() {
		return Refusal{}
	}
	return cmp.Or(s.addresses.refusal(), s.statuses.Refusal())
}

// Ready reports whether the run may start as far as the requests go.
func (s *Sending) Ready() bool { return !s.Unfinished() && !s.Refusal().Refused() }

// Wanted is what the controls ask for, and nothing until it can be asked for.
func (s *Sending) Wanted() requests.Wanted {
	if !s.Asked() || !s.Ready() {
		return requests.Wanted{}
	}
	return requests.Wanted{Tool: s.picked.Name, Addresses: s.addresses.typed(), Method: s.method.Selected,
		Auth: s.auth(), Statuses: s.statuses.Reading(), Originals: s.originals.Checked}
}

func (s *Sending) auth() string {
	if s.token.Checked {
		return requests.Bearer
	}
	return ""
}

// Flags writes what the controls ask for as a terminal takes it. An address that
// is missing is left out, and the terminal then says so.
func (s *Sending) Flags(line *commandline.Line) *commandline.Line {
	if !s.Asked() {
		return line
	}
	line.Flag(commandline.Requests, s.picked.Name)
	for _, address := range s.addresses.typed() {
		line.Flag(commandline.URL, address)
	}
	if s.method.Selected != requests.Methods()[0] {
		line.Flag(commandline.Method, s.method.Selected)
	}
	return s.statuses.Flags(line).Flag(commandline.Auth, s.auth()).
		Switch(commandline.SendOriginal, s.originals.Checked)
}

// Missing asks for the address, in place of the answer a run cannot give without
// one. It is a request rather than a warning, because nothing is wrong yet.
func (s *Sending) Missing() fyne.CanvasObject {
	return paint.Paragraph(fmt.Sprintf(s.text.T(i18n.RequestsAddressNeed), requests.ExampleAddress))
}

// ChooseTool picks a tool by its name, or none for a name no tool has, UseAddress
// types an address for a table, and UseMethod, UseStatuses and Tick set the rest,
// the way a person would. They are for a caller with no keyboard: the guard that
// holds what every screen draws, and the probe that renders them.
func (s *Sending) ChooseTool(name string) {
	if tool, known := requests.Named(name); known {
		s.tool.SetSelected(tool.Title)
		return
	}
	s.tool.SetSelected(s.text.T(i18n.TakeSettingNone))
}

// UseAddress: see ChooseTool. The table of a file is not named.
func (s *Sending) UseAddress(entity, address string) { s.addresses.field(entity).SetText(address) }

// UseStatuses: see ChooseTool.
func (s *Sending) UseStatuses(accept, reject string) { s.statuses.Type(accept, reject) }

// UseMethod: see ChooseTool.
func (s *Sending) UseMethod(method string) { s.method.SetSelected(method) }

// Tick: see ChooseTool.
func (s *Sending) Tick(token, originals bool) {
	s.token.SetChecked(token)
	s.originals.SetChecked(originals)
}

// Fill sets what the description of an API says about sending the records of a
// table. The tool is not one of them, and neither is anything a person decides.
func (s *Sending) Fill(entity, address, method string, token bool) {
	s.UseAddress(entity, address)
	s.UseMethod(method)
	s.token.SetChecked(token)
}

// Told is what one run would send, and what a person should know before it does.
type Told struct {
	Sends requests.Settings
	// NotSent is the tables whose records reach no request.
	NotSent []string
	// Damages says the run damages records, without which there is none to send a
	// second time.
	Damages bool
	// Copies says the records are somebody's own rather than made up here.
	Copies bool
}

// Before is what a screen says about the requests above the button.
func (s *Sending) Before(told Told) []fyne.CanvasObject {
	if !told.Sends.Asked() {
		return nil
	}
	var said []fyne.CanvasObject
	warn := func(words string) {
		said = append(said, paint.Marked(paint.IconWarn, palette.StateWarning, paint.Paragraph(words)))
	}
	if len(told.NotSent) > 0 {
		said = append(said, paint.Column(palette.NameStepHairline,
			paint.Fact(s.text.T(i18n.RequestsNotSent), shortList(told.NotSent)),
			paint.Paragraph(s.text.T(i18n.RequestsNotSentDo))))
	}
	for _, address := range told.Sends.To {
		if secret := address.SecretIn(); secret != "" {
			warn(fmt.Sprintf(s.text.T(i18n.RequestsSecret), address.Entity, secret))
		}
	}
	if told.Sends.Originals && !told.Damages {
		warn(s.text.T(i18n.RequestsNoDamage))
	}
	if told.Copies {
		warn(s.text.T(i18n.RequestsCopies))
	}
	return said
}

// shortList is names in a sentence, at most as many as there are fields for.
func shortList(names []string) string {
	if len(names) <= palette.AddressFieldsShown {
		return fault.Listed(names)
	}
	return strings.Join(names[:palette.AddressFieldsShown], ", ") + ", ..."
}

// Made is the requests a run left behind.
type Made struct {
	Sends requests.Settings
	// Dir is the folder of the run.
	Dir string
	// All is how many there are, and Originals how many of them send a damaged
	// record once more as it was.
	All, Originals int
	// Damaged says there is a manifest to compare the answers with.
	Damaged bool
}

// After is what to do with the requests a run left: how many there are, the
// command that sends them with a button to copy it, and where the answers go.
func (s *Sending) After(made Made) []fyne.CanvasObject {
	if !made.Sends.Asked() {
		return nil
	}
	tool := made.Sends.Tool
	many := fmt.Sprintf(s.text.T(i18n.RequestsSendMade),
		s.text.Counted(made.All, i18n.RequestsCountOne, i18n.RequestsCountMany), tool.Title)
	if made.Originals > 0 {
		many += " " + fmt.Sprintf(s.text.T(i18n.RequestsSendOriginals), made.Originals)
	}
	within, command := made.Sends.Run()
	s.command = command
	lines := []fyne.CanvasObject{paint.Caption(s.text.T(i18n.RequestsSend)), paint.Paragraph(many)}
	if made.Sends.Bearer && !made.Sends.TokenInCommand() {
		lines = append(lines, paint.Paragraph(fmt.Sprintf(s.text.T(i18n.RequestsSendToken), requests.TokenVariable)))
	}
	lines = append(lines,
		paint.Paragraph(fmt.Sprintf(s.text.T(i18n.RequestsSendRun), filepath.Join(made.Dir, within))),
		paint.Code(command),
		paint.Lead(s.copied.OnScreen(), paint.Spacer()))
	if made.Sends.TokenInCommand() {
		lines = append(lines, paint.Paragraph(s.text.T(i18n.RequestsSendTokenHere)))
	}
	switch {
	case tool.Results == "":
		lines = append(lines, paint.Paragraph(fmt.Sprintf(s.text.T(i18n.RequestsSendChecks), tool.Title)))
	case made.Damaged:
		lines = append(lines, paint.Paragraph(fmt.Sprintf(s.text.T(i18n.RequestsSendCompare),
			tool.Results, manifestjson.Name, tool.Results)))
	}
	if tool.Window {
		lines = append(lines, paint.Paragraph(fmt.Sprintf(s.text.T(i18n.RequestsSendOpen), tool.Files[0], tool.Title)))
	}
	return []fyne.CanvasObject{paint.Column(palette.NameStepTight, lines...)}
}

// copy puts the command in the clipboard and says that it did.
func (s *Sending) copy() {
	if s.Clipboard == nil || s.command == "" {
		return
	}
	s.Clipboard.SetContent(s.command)
	s.copied.Confirm()
}
