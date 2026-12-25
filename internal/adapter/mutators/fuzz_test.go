package mutators_test

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/mutators"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/domain/mutator"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// outcomeFaults are the ways a damage said something else than what it did to
// a value that stood in its object as written, given what it answered twice for
// the same request.
func outcomeFaults(value, written string, first, again mutator.Outcome) []string {
	var found []string
	if first != again {
		found = append(found, fmt.Sprintf("asked twice it answers %+v and %+v", first, again))
	}
	if !first.Applied() {
		if first.Reason() == "" {
			found = append(found, "it did nothing and says nothing")
		}
		return found
	}
	if utf8.ValidString(value) && !utf8.ValidString(first.Value()) {
		found = append(found, fmt.Sprintf("it left %q, which is not text", first.Value()))
	}
	return append(found, objectFaults(value, written, first)...)
}

// objectFaults are the same lies about the object the value stands in. Damage
// that says exactly what JSON it wrote has to have written JSON, or one key too
// many would take the whole record with it.
func objectFaults(value, written string, done mutator.Outcome) []string {
	member, cell := done.Member(), done.Cell()
	switch {
	case done.Body() != dataset.BodyWhole:
		return nil
	case member != nil:
		return notJSON(member.JSON)
	case cell == nil && done.Value() != value, cell != nil && cell.Gone:
		return nil
	case cell == nil, cell.JSON == written:
		return []string{"it says it damaged the value and left it as it was"}
	}
	return notJSON(cell.JSON)
}

func notJSON(text string) []string {
	if json.Valid([]byte(text)) {
		return nil
	}
	return []string{fmt.Sprintf("it wrote %q in an object, which is not JSON", text)}
}

// knobsOfEveryDamage are the settings the catalog gives each damage of the
// register.
func knobsOfEveryDamage(f *testing.F) map[catalog.ID]mutator.Parameters {
	f.Helper()
	described, err := catalogyaml.Load()
	if err != nil {
		f.Fatalf("the catalog inside this binary could not be read: %v", err)
	}
	knobs := map[catalog.ID]mutator.Parameters{}
	for _, id := range mutators.IDs() {
		entry, ok := described.Lookup(id)
		if !ok {
			f.Fatalf("%s is implemented and the catalog does not describe it", id)
		}
		knobs[id] = defaultsOf(entry)
	}
	return knobs
}

// cellOf is the column a fuzzed cell stands in: one of a provider, one of none,
// or one of dates in one format, which the damage to dates reads before it
// changes any.
func cellOf(schemes []provider.Provider, which, longest int) (recipe.FieldInfo, provider.Provider) {
	field := recipe.FieldInfo{Name: "cell", Type: "string", MaxLength: longest, HasMaxLength: longest > 0,
		InJSON: jsontext.Kind(which % 3)}
	at := which % (len(schemes) + len(columns))
	if at >= len(schemes) {
		dated := columns[at-len(schemes)]
		field.Type, field.DateFormat = dated.kind, dated.format
		return field, nil
	}
	if schemes[at] != nil {
		field.Scheme = schemes[at].ID()
	}
	return field, schemes[at]
}

// 🔴 Whatever a cell holds, every damage of the register changes it and says
// so, or leaves it and says why. The same request gets the same answer.
//
// The register is walked, so a damage added tomorrow is fuzzed from its first
// day without a line here.
func FuzzEveryDamageSaysWhatItDid(f *testing.F) {
	knobs := knobsOfEveryDamage(f)
	schemes := append([]provider.Provider{nil}, values.New("en-US", "fuzz").Schemes()...)
	for at, scheme := range schemes {
		f.Add("Świętek", "", "one", uint8(at), 0)
		f.Add("2024-02-29", "4111111111111111", "two", uint8(at), 10)
		if scheme == nil {
			continue
		}
		value, err := scheme.Generate(provider.Request{Source: seed.New("fuzz"),
			At: seed.Coordinate{Entity: "fuzz", Field: "value", Purpose: "value"}})
		if err == nil {
			f.Add(value, value, "three", uint8(at), len(value))
		}
	}
	for at, dated := range columns {
		f.Add(time.Date(2026, 12, 31, 21, 5, 9, 0, time.UTC).Format(dated.layout), "", "dates", uint8(len(schemes)+at), 0)
	}
	for _, odd := range []string{"", " ", "0", "-1.5", "true", "9007199254740999", "12/29", "123", "\x00", "\xff", "e\xcc\x81", "\xf0\x9f\x98\x80", "İı", "null"} {
		f.Add(odd, odd, "", uint8(0), 1)
	}
	f.Fuzz(func(t *testing.T, value, beside, from string, scheme uint8, longest int) {
		field, behind := cellOf(schemes, int(scheme), longest)
		// The limit is written out by a damage to the length, so it is kept to
		// what a column of a real table has.
		if longest > 10000 {
			t.Skip("no column is this long")
		}
		for _, id := range mutators.IDs() {
			target := mutator.Target{Value: value, Field: field, Source: seed.New(from), Params: knobs[id],
				At:       seed.Coordinate{Entity: "table", Row: 3, Field: "cell", Purpose: "corrupt"},
				Provider: behind, Beside: mutator.Neighbour{Value: beside, Provider: behind}}
			damage, _ := mutators.Lookup(id)
			for _, found := range outcomeFaults(value, field.InJSON.Write(value), damage.Damage(target), damage.Damage(target)) {
				t.Errorf("%s on %q of %s%s: %s", id, value, field.Scheme, field.DateFormat, found)
			}
		}
	})
}

// The check has to see each of those lies, or the target proves nothing.
func TestTheCheckOfADamageSeesEveryLieItCanTell(t *testing.T) {
	for _, honest := range []mutator.Outcome{
		mutator.Done("b"), mutator.Respelled("a", "[1]"), mutator.Reshaped(dataset.Cell{Gone: true}),
		mutator.Added(dataset.Member{Key: "k", JSON: "null"}), mutator.Rebodied(dataset.BodyEmpty),
	} {
		if found := outcomeFaults("a", `"a"`, honest, honest); len(found) != 0 {
			t.Fatalf("a damage that did what it said is called wrong: %+v, %v", honest, found)
		}
	}
	respelled, broken := mutator.Respelled("a", `"a"`), mutator.Respelled("a", "[1")
	added := mutator.Added(dataset.Member{Key: "k", JSON: "word"})
	for why, each := range map[string][2]mutator.Outcome{
		"the same JSON":    {respelled, respelled},
		"broken JSON":      {broken, broken},
		"a broken member":  {added, added},
		"another answer":   {mutator.Done("b"), mutator.Done("c")},
		"nothing changed":  {mutator.Done("a"), mutator.Done("a")},
		"no reason":        {mutator.Skipped(""), mutator.Skipped("")},
		"no reason either": {mutator.Unfit(""), mutator.Unfit("")},
		"not text":         {mutator.Done("\xff"), mutator.Done("\xff")},
	} {
		if len(outcomeFaults("a", `"a"`, each[0], each[1])) == 0 {
			t.Errorf("%s was not noticed", why)
		}
	}
}
