package requestparts

import (
	"fmt"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// Entity is one table whose records could be sent, and the one they belong to,
// empty when they belong to none.
type Entity struct{ Name, Parent string }

// addresses is a field for the address of every table, so that a person fills in
// a list that names their tables rather than remembering how to write one.
//
// A field stays the same object for as long as its table is there, because the
// tables come from a recipe judged again on every letter, and a field built again
// would lose what was typed into it and the keyboard standing on it.
type addresses struct {
	text    i18n.Catalogue
	changed func()

	entities []Entity
	fields   map[string]*parts.FieldEntry
	off      bool
	box      *fyne.Container
}

func newAddresses(text i18n.Catalogue, changed func()) *addresses {
	return &addresses{text: text, changed: changed, fields: map[string]*parts.FieldEntry{},
		box: container.NewStack()}
}

// list makes the fields follow the tables there are now.
//
// A table that was renamed keeps its field: the one that stood in its place is
// gone and this one is new. Otherwise every letter typed into the name of a table
// would empty the address written for it.
func (a *addresses) list(entities []Entity) {
	if slices.Equal(entities, a.entities) {
		return
	}
	before := a.entities
	a.entities = slices.Clone(entities)
	for at, entity := range a.entities {
		if a.fields[entity.Name] != nil || at >= len(before) || a.has(before[at].Name) {
			continue
		}
		if entry := a.fields[before[at].Name]; entry != nil {
			a.fields[entity.Name] = entry
			delete(a.fields, before[at].Name)
		}
	}
	a.draw()
}

func (a *addresses) has(name string) bool {
	return slices.ContainsFunc(a.entities, func(entity Entity) bool { return entity.Name == name })
}

// listed is the tables that have a field.
func (a *addresses) listed() []Entity {
	return a.entities[:min(len(a.entities), palette.AddressFieldsShown)]
}

func (a *addresses) draw() {
	rows := make([]fyne.CanvasObject, 0, len(a.listed())+1)
	for _, entity := range a.listed() {
		label := a.text.T(i18n.RequestsAddress)
		if len(a.entities) > 1 {
			label = fmt.Sprintf(a.text.T(i18n.RequestsAddressOf), entity.Name)
		}
		entry := a.field(entity.Name)
		entry.SetPlaceHolder(a.hint(entity))
		rows = append(rows, paint.FieldLabel(label, parts.Standing(parts.Field(entry))))
	}
	if left := len(a.entities) - len(a.listed()); left > 0 {
		rows = append(rows, paint.Paragraph(fmt.Sprintf(a.text.T(i18n.RequestsAddressMore), left)))
	}
	a.box.Objects = []fyne.CanvasObject{paint.Column(palette.NameStepRelated, rows...)}
	a.box.Refresh()
}

// hint stands faintly in an empty field: an address to follow, or for a table
// that belongs to another one what happens to its records without one.
func (a *addresses) hint(entity Entity) string {
	if entity.Parent != "" {
		return fmt.Sprintf(a.text.T(i18n.RequestsAddressInside), entity.Parent)
	}
	return requests.ExampleFor(entity.Name)
}

func (a *addresses) field(entity string) *parts.FieldEntry {
	if entry := a.fields[entity]; entry != nil {
		return entry
	}
	entry := parts.NewFieldEntry()
	entry.OnChanged = func(typed string) {
		entry.SetInvalid(wrong(typed) != nil)
		a.changed()
	}
	if a.off {
		entry.Disable()
	}
	a.fields[entity] = entry
	return entry
}

// typed is the addresses there are, each with the name of its table unless there
// is only the one table to send.
func (a *addresses) typed() []string {
	var said []string
	for _, entity := range a.listed() {
		address := a.of(entity.Name)
		if address == "" {
			continue
		}
		if len(a.entities) > 1 {
			address = entity.Name + "=" + address
		}
		said = append(said, address)
	}
	return said
}

func (a *addresses) of(entity string) string {
	if entry := a.fields[entity]; entry != nil {
		return strings.TrimSpace(entry.Text)
	}
	return ""
}

// unfinished reports whether there is no address yet: none typed at all, or one
// with nothing in it but the way it starts.
func (a *addresses) unfinished() bool {
	none := true
	for _, entity := range a.listed() {
		address := a.of(entity.Name)
		if address != "" && requests.AddressBegun(address) {
			return true
		}
		none = none && address == ""
	}
	return none
}

// wrong is why an address cannot be used, once there is enough of it to say so.
func wrong(typed string) error {
	if address := strings.TrimSpace(typed); address != "" && !requests.AddressBegun(address) {
		return requests.CheckAddress(address)
	}
	return nil
}

// refusal is what is wrong with the first address that cannot be used.
func (a *addresses) refusal() Refusal {
	for _, entity := range a.listed() {
		if err := wrong(a.of(entity.Name)); err != nil {
			return Refused(err)
		}
	}
	return Refusal{}
}

// Contract check. The fields come and go with the tables of a recipe, so a screen
// is handed the list rather than the fields of the moment.
var _ fyne.Disableable = (*addresses)(nil)

func (a *addresses) reach(usable bool) {
	a.off = !usable
	for _, entry := range a.fields {
		if usable {
			entry.Enable()
			continue
		}
		entry.Disable()
	}
}

// Enable gives every field back.
func (a *addresses) Enable() { a.reach(true) }

// Disable puts every field out of reach, and the ones made until Enable too.
func (a *addresses) Disable() { a.reach(false) }

// Disabled reports whether the fields are out of reach.
func (a *addresses) Disabled() bool { return a.off }

// quoted is a word somebody typed, in a sentence.
func quoted(word string) string { return fault.Quoted(word) }
