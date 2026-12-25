package draft

import (
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/yamltext"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

// usualCount is how many bodies a recipe asks for: enough for the damage of a
// fifth of them to be of several kinds, and few enough to send by hand.
const usualCount = 50

// widest is how long a line of a comment is at most.
const widest = 96

// inFields is the indent of what stands under fields: in a table.
const inFields = "      "

// page is the recipe as a person reads it.
//
// The reader of recipes counts brackets and dashes before it reads anything, in
// quoted text and in comments too, and refuses a file with many that are never
// closed. A pattern of a description can hold as many as it likes. So the few
// recipes that are refused for it are written once more with those marks out of
// the way: as escapes in a value, and left out of a comment.
func page(order Order, locale string, tables []*table, marksAway bool) string {
	on := writer{marksAway: marksAway}
	name := order.Operation.Name()
	if order.Operation.ID != "" {
		name += " (" + order.Operation.Address() + ")"
	}
	on.comment("", "The body of "+fault.Named(name)+", made from "+fault.Named(filepath.Base(order.Document.Name()))+".")
	on.comment("", "")
	on.comment("", "This is a first version, so look it over before you use it. A comment above a field says what the "+
		"recipe could not follow.")
	on.line("version: " + yamltext.Quote(version.Recipe))
	on.line("locale: " + yamltext.Write(locale))
	on.line("entities:")
	for _, table := range tables {
		on.table(table)
	}
	on.line("output:")
	on.line("  format: json")
	on.line("")
	on.comment("", "To see whether the API refuses data that is wrong, take the # off the four lines below. The manifest "+
		"then says of every damaged record what the API should do with it.")
	for _, line := range []string{"policy:", "  layers: [L0, L1, L2, L3]", "  rows: 20%", "  per_row: exactly_one"} {
		// No space after the #, so that taking it off leaves the lines where a
		// recipe has them.
		on.line("#" + line)
	}
	return on.String()
}

type writer struct {
	strings.Builder
	marksAway bool
}

// markEscapes are the marks the reader of recipes counts, as escapes. In two
// pieces, for the reason jsontext gives.
var markEscapes = strings.NewReplacer("[", `\`+"u005b", "]", `\`+"u005d", "{", `\`+"u007b", "}", `\`+"u007d",
	"-", `\`+"u002d")

var noMarks = strings.NewReplacer("[", " ", "]", " ", "{", " ", "}", " ", "- ", " ")

// quote is a text in quotation marks, for a value.
func (w *writer) quote(text string) string {
	if w.marksAway {
		return markEscapes.Replace(yamltext.Quote(text))
	}
	return yamltext.Quote(text)
}

// name is a text for a key, in quotation marks only when it needs them.
func (w *writer) name(text string) string {
	if plain := yamltext.Write(text); plain == text {
		return plain
	}
	return w.quote(text)
}

func (w *writer) line(text string) { _, _ = w.WriteString(text + "\n") }

// comment writes a sentence over as many lines as it needs. A name inside it
// came from the description, and fault.Named left no line end in it that could
// close the comment and begin a line of the recipe.
func (w *writer) comment(indent, text string) {
	if w.marksAway {
		text = noMarks.Replace(text)
	}
	line := indent + "#"
	for word := range strings.FieldsSeq(text) {
		if utf8.RuneCountInString(line)+1+utf8.RuneCountInString(word) > widest && line != indent+"#" {
			w.line(line)
			line = indent + "#"
		}
		line += " " + word
	}
	w.line(line)
}

func (w *writer) table(of *table) {
	w.line("  " + w.name(of.name) + ":")
	if of.parent == "" {
		w.line("    count: " + number(usualCount))
	} else {
		w.line("    belongs_to: { " + w.name(of.parent) + ": " + number(of.from) + "-" + number(of.to) + " }")
	}
	w.line("    fields:")
	for _, column := range of.columns {
		for _, said := range column.says {
			w.comment(inFields, said)
		}
		w.line(inFields + w.name(column.field.Name) + ": { " + strings.Join(w.settings(column.field), ", ") + " }")
	}
	if len(of.set) > 0 {
		w.comment(inFields, "Left out, because only the API sets them: "+strings.Join(of.set, ", ")+".")
	}
	for _, out := range of.out {
		said := "Left out: " + out.Name + " " + out.Why + "."
		if out.Required {
			said = "Left out, although the API requires it: " + out.Name + " " + out.Why + "."
		}
		w.comment(inFields, said)
	}
}

// settings are the keys of a field, in the order the examples write them.
func (w *writer) settings(field recipe.Field) []string {
	var said []string
	say := func(key, value string) { said = append(said, key+": "+value) }
	if field.Generator != "" {
		say("generator", field.Generator)
	}
	if field.Type != "" {
		say("type", field.Type)
	}
	for _, setting := range field.Parameters {
		say(setting.Name, w.quote(setting.Value))
	}
	if len(field.Values) > 0 {
		quoted := make([]string, 0, len(field.Values))
		for _, value := range field.Values {
			quoted = append(quoted, w.quote(value))
		}
		say("values", "["+strings.Join(quoted, ", ")+"]")
	}
	if field.MinValue != "" {
		say("min_value", field.MinValue)
	}
	if field.MaxValue != "" {
		say("max_value", field.MaxValue)
	}
	if field.Required {
		say("required", "true")
	}
	if field.HasMaxLength {
		say("max_length", number(field.MaxLength))
	}
	return said
}
