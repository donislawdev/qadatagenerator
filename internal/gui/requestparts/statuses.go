package requestparts

import (
	"cmp"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// Statuses is the two fields that say which HTTP statuses of an application mean
// it took a record, and which that it refused one.
//
// They stand wherever the answer is written down or read: beside the requests a
// run writes, which check it, and on the screen that compares a file of answers.
type Statuses struct {
	text    i18n.Catalogue
	changed func()

	accept, reject *parts.FieldEntry
	reading        response.Reading
	// asAccept and asReject are the words that reading was read from, empty where
	// they are the usual ones, for the command that does the same in a terminal.
	asAccept, asReject string
	refused            Refusal
}

// NewStatuses is the two fields holding what statuses usually mean. changed is
// told whenever either of them is typed into.
func NewStatuses(text i18n.Catalogue, changed func()) *Statuses {
	s := &Statuses{text: text, changed: changed, reading: response.UsualReading()}
	s.accept, s.reject = s.field(response.UsualAcceptances), s.field(response.UsualRefusals)
	s.judge()
	return s
}

// field starts on what a status usually means, which also stands faintly in the
// field once it is emptied, and is what an empty one is read as.
func (s *Statuses) field(usual string) *parts.FieldEntry {
	entry := parts.NewFieldEntry()
	entry.SetText(usual)
	entry.SetPlaceHolder(usual)
	entry.OnChanged = func(string) {
		s.judge()
		s.changed()
	}
	return entry
}

// judge reads both fields again and marks the one that cannot be read.
func (s *Statuses) judge() {
	accept, wrongAccept := s.read(s.accept, i18n.RequestsAccept)
	reject, wrongReject := s.read(s.reject, i18n.RequestsReject)
	if !wrongAccept.Refused() && !wrongReject.Refused() {
		read := response.Reading{Accept: accept, Reject: reject}
		if both := read.Both(); both != 0 {
			wrongReject = Refusal{What: s.named(i18n.RequestsReject, fmt.Sprintf(s.text.T(i18n.RequestsStatusesBoth), both)),
				Instead: s.text.T(i18n.RequestsStatusesBothDo)}
		} else {
			s.reading, s.asAccept, s.asReject = read, unusual(s.accept), unusual(s.reject)
		}
	}
	s.accept.SetInvalid(wrongAccept.Refused())
	s.reject.SetInvalid(wrongReject.Refused())
	s.refused = cmp.Or(wrongAccept, wrongReject)
}

func (s *Statuses) read(entry *parts.FieldEntry, name i18n.Key) (response.Statuses, Refusal) {
	statuses, wrong, ok := response.StatusesOf(cmp.Or(strings.TrimSpace(entry.Text), entry.PlaceHolder))
	if ok {
		return statuses, Refusal{}
	}
	what := s.text.T(i18n.RequestsStatusesEmpty)
	if wrong != "" {
		what = fmt.Sprintf(s.text.T(i18n.RequestsStatusesWrong), quoted(wrong))
	}
	return response.Statuses{}, Refusal{What: s.named(name, what), Instead: s.text.T(i18n.RequestsStatusesDo)}
}

// named begins a sentence with the label of the field it is about.
func (s *Statuses) named(field i18n.Key, what string) string { return s.text.T(field) + ": " + what }

// Reading is what the statuses mean: what the fields said when both of them could
// last be read.
func (s *Statuses) Reading() response.Reading { return s.reading }

// Refusal is what is wrong with the fields, if anything is.
func (s *Statuses) Refusal() Refusal { return s.refused }

// Fields is the two fields under their labels, as wide as what they start with.
func (s *Statuses) Fields() []fyne.CanvasObject {
	wide := func(entry *parts.FieldEntry, sample string) fyne.CanvasObject {
		return paint.AtLeast(paint.FieldWidth(sample), 0, parts.Standing(parts.Field(entry)))
	}
	return []fyne.CanvasObject{
		paint.FieldLabel(s.text.T(i18n.RequestsAccept), wide(s.accept, acceptSample)),
		paint.FieldLabel(s.text.T(i18n.RequestsReject), wide(s.reject, response.UsualRefusals)),
	}
}

// acceptSample is what the width of the first field is measured from.
const acceptSample = "200,201,202"

// Note is what the two fields mean, for somebody who sees them for the first time.
func (s *Statuses) Note() fyne.CanvasObject {
	return paint.Paragraph(s.text.T(i18n.RequestsStatusesNote))
}

// OnScreen is the two fields in one row over what they mean.
func (s *Statuses) OnScreen() fyne.CanvasObject {
	return paint.Column(palette.NameStepTight, paint.Row(palette.NameStepRelated, s.Fields()...), s.Note())
}

// TakeKeyboard puts the keyboard in the first of the two fields, in the window that
// something already drawn stands in.
func (s *Statuses) TakeKeyboard(drawn fyne.CanvasObject) { parts.GiveKeyboard(drawn, s.accept) }

// Controls are what a screen puts out of reach while it works.
func (s *Statuses) Controls() []fyne.Disableable { return []fyne.Disableable{s.accept, s.reject} }

// Type types into the two fields the way a person would, for a caller with no
// keyboard.
func (s *Statuses) Type(accept, reject string) {
	s.accept.SetText(accept)
	s.reject.SetText(reject)
}

// Flags writes the two as a terminal takes them, each only where it says
// something else than what statuses usually mean. Like Reading, it keeps to the
// last ones that could be read, so the command does what the screen shows.
func (s *Statuses) Flags(line *commandline.Line) *commandline.Line {
	return line.Flag(commandline.Accept, s.asAccept).Flag(commandline.Reject, s.asReject)
}

// unusual is what a field says when that is not what it starts with.
func unusual(entry *parts.FieldEntry) string {
	if typed := strings.TrimSpace(entry.Text); typed != entry.PlaceHolder {
		return typed
	}
	return ""
}
