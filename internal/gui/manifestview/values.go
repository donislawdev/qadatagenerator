package manifestview

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// valuesOf is what was there and what took its place.
//
// Each half is shown only when the manifest carries it, because an empty string
// is a value one entry of the catalog produces on purpose and the model keeps a
// flag to tell that from nothing recorded. When it carries both, they are
// written as a pair, because only the pair tells whether an accent stored as a
// character of its own has to be written out (pairShown), and the part of each
// that damage changed is marked (changedMiddle). A value of eleven digits with
// its last one changed looked the same as the one before it at a glance.
//
// Damage to the JSON of a record is shown the way it was written there and
// without marks around it. The value of a number put in quotes is the number it
// was, so a pair of values would read as nothing having changed, and the quotes
// that did change would be taken for the marks of this line.
func valuesOf(text i18n.Catalogue, defect manifest.Defect) Line {
	if defect.JSONAfter != "" {
		return jsonOf(text, defect)
	}
	var before, after string
	if defect.HasValueBefore && defect.HasValueAfter {
		before, after = pairShown(defect.ValueBefore, defect.ValueAfter)
	} else {
		before, after = visible(defect.ValueBefore), visible(defect.ValueAfter)
	}
	phrase := ""
	var marked []Mark
	changedBefore, changedAfter := changedMiddle(before, after)
	if defect.HasValueBefore {
		phrase = text.T(i18n.ManifestEntryBefore) + " "
		marked = appendMark(marked, len(phrase)+len(`"`), changedBefore)
		phrase += quoted(before)
	}
	if defect.HasValueAfter {
		if phrase != "" {
			phrase += separator
		}
		phrase += text.T(i18n.ManifestEntryAfter) + " "
		marked = appendMark(marked, len(phrase)+len(`"`), changedAfter)
		phrase += quoted(after)
	}
	if phrase == "" {
		return Line{}
	}
	// A value without its other half has nothing it changed from or to, so
	// nothing in it is marked.
	if !defect.HasValueBefore || !defect.HasValueAfter {
		marked = nil
	}
	return Line{Text: phrase, Color: palette.TextAccent, Marked: marked}
}

// jsonOf is what was there and the exact JSON that took its place.
func jsonOf(text i18n.Catalogue, defect manifest.Defect) Line {
	phrase := ""
	if defect.HasValueBefore {
		phrase = text.T(i18n.ManifestEntryBefore) + " " + quoted(visible(defect.ValueBefore)) + separator
	}
	phrase += text.T(i18n.ManifestEntryJSON) + " " + visible(defect.JSONAfter)
	return Line{Text: phrase, Color: palette.TextAccent}
}

// appendMark adds the changed part of one value, placed where the value starts
// in the line, and nothing when the change took nothing away from this value.
func appendMark(marked []Mark, at int, changed Mark) []Mark {
	if changed.From == changed.To {
		return marked
	}
	return append(marked, Mark{From: at + changed.From, To: at + changed.To})
}

// quoted puts a value, already written as the screen shows it, in marks so that
// an empty one and a missing one do not look the same on screen, which is the
// whole reason the model keeps them apart.
func quoted(shown string) string { return "\"" + shown + "\"" }

// visible writes every character that draws nothing as its code point.
//
// # Why the screen has to show what the data does not
//
// The damage that puts an invisible character into a value exists to make two
// values that look the same compare different. Shown as they are, the before
// and the after of that damage are the same words on this screen, and the one
// thing the entry is about cannot be seen where a person goes to look for it.
// The same is true of a zero byte, a tab, a no break space and the controls
// that reverse the direction of the text after them, which would also turn
// the rest of the line around.
//
// The space keeps its own shape, because it is seen as a gap. The notation is
// the one Unicode uses for a code point, and it is not translated for the same
// reason a number is not.
func visible(value string) string {
	if strings.IndexFunc(value, drawsNothing) < 0 {
		return value
	}
	var built strings.Builder
	for _, r := range value {
		if drawsNothing(r) {
			writeCodePoint(&built, r)
			continue
		}
		built.WriteRune(r)
	}
	return built.String()
}

// writeCodePoint writes one character in the notation Unicode uses for a code
// point, which is the one notation this screen has for a character that cannot
// be told apart by looking at it.
func writeCodePoint(built *strings.Builder, r rune) {
	fmt.Fprintf(built, "<U+%04X>", r)
}

// drawsNothing reports a control, format or separator character other than the
// ordinary space.
func drawsNothing(r rune) bool {
	return r != ' ' && unicode.In(r, unicode.Cc, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Zs)
}
