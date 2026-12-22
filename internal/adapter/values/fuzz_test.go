package values

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// schemeFaults are the ways a numbering scheme contradicts itself about one
// value: what it says of it, what it reads out of it and what it writes into
// it, asked through every interface of the contract the scheme implements.
func schemeFaults(scheme provider.Provider, value string, date provider.Date) []string {
	verdict := scheme.Validate(value)
	var found []string
	var say saying = func(what string, with ...any) {
		found = append(found, scheme.ID()+" of "+fmt.Sprintf("%q: ", value)+fmt.Sprintf(what, with...))
	}
	if verdict.Valid == (verdict.Reason != "") || verdict.Valid && verdict.Unsupported {
		say("the verdict says two things or nothing: %+v", verdict)
	}
	if digited, ok := scheme.(provider.CheckDigited); ok {
		checkDigitFaults(digited, value, verdict.Valid, say)
	}
	if movable, ok := scheme.(provider.UnassignedWritable); ok {
		unassignedFaults(movable, value, say)
	}
	// What a correct value becomes has to be correct too, whatever was written
	// into it.
	spoiled := func(with string) bool { return verdict.Valid && !scheme.Validate(with).Valid }
	if dated, ok := scheme.(provider.DateEncoder); ok {
		dateFaults(dated, value, date, spoiled, say)
	}
	if gendered, ok := scheme.(provider.GenderEncoder); ok {
		genderFaults(gendered, value, spoiled, say)
	}
	if printed, ok := scheme.(provider.PrintedInGroups); ok && verdict.Valid {
		if grouped := printed.Grouped(value, "|"); strings.ReplaceAll(grouped, "|", "") != value {
			say("printed in groups it is %q", grouped)
		}
	}
	return found
}

// saying records one contradiction, written the way fmt writes.
type saying func(what string, with ...any)

// unassignedFaults are the contradictions about moving a value to where no
// number is ever given out.
func unassignedFaults(movable provider.UnassignedWritable, value string, say saying) {
	for _, target := range movable.UnassignedTargets() {
		moved, err := movable.WithUnassigned(value, target)
		if err != nil {
			continue
		}
		if moved == value {
			say("moved to %s it is what it was", target)
		}
		if _, again := movable.WithUnassigned(moved, target); again == nil {
			say("%q already sits in %s and was moved there again", moved, target)
		}
	}
}

// dateFaults are the contradictions about a date written into a value.
func dateFaults(dated provider.DateEncoder, value string, date provider.Date, spoiled func(string) bool, say saying) {
	with, err := dated.WithDate(value, date)
	if err != nil {
		return
	}
	if read, known := dated.EncodedDate(with); !known || read != date {
		say("given the date %v it became %q, which reads as %v, %t", date, with, read, known)
	}
	if spoiled(with) {
		say("a correct value given the date %v became %q, which is not", date, with)
	}
}

// genderFaults are the contradictions about a gender written into a value.
func genderFaults(gendered provider.GenderEncoder, value string, spoiled func(string) bool, say saying) {
	for _, gender := range []provider.Gender{provider.Female, provider.Male} {
		with, err := gendered.WithGender(value, gender)
		if err != nil {
			continue
		}
		if read, known := gendered.EncodedGender(with); !known || read != gender {
			say("given %s it became %q, which reads as %s", gender, with, read)
		}
		if spoiled(with) {
			say("a correct value given %s became %q, which is not", gender, with)
		}
	}
}

// checkDigitFaults are the contradictions about the check digits of a value.
func checkDigitFaults(digited provider.CheckDigited, value string, valid bool, say saying) {
	at, long := digited.CheckDigits(value)
	if long && (len(at) == 0 || !slices.IsSorted(at) || at[0] < 0 || at[len(at)-1] >= len(value)) {
		say("its check digits stand at %v", at)
	}
	fixed, err := digited.WithCheckDigits(value)
	if err != nil {
		if valid {
			say("a correct value was refused its own check digits: %v", err)
		}
		return
	}
	if valid && fixed != value {
		say("a correct value given its check digits became %q", fixed)
	}
	if again, err := digited.WithCheckDigits(fixed); err != nil || again != fixed {
		say("its check digits worked out twice give %q and then %q, %v", fixed, again, err)
	}
}

// 🔴 Every scheme of the register gives one answer about any text whatever: a
// verdict with a reason, a value it wrote that it reads back, and no crash.
//
// The register is walked, so a scheme added tomorrow is fuzzed from its first
// day without a line here.
func FuzzEverySchemeAgreesWithItself(f *testing.F) {
	schemes := New("en-US", "fuzz").Schemes()
	if len(schemes) == 0 {
		f.Fatal("the register holds no scheme, so this would read nothing")
	}
	for _, scheme := range schemes {
		for row := range int64(3) {
			value, err := scheme.Generate(provider.Request{Source: seed.New("fuzz"),
				At: seed.Coordinate{Entity: "fuzz", Row: row, Field: "value", Purpose: "value"}})
			if err != nil {
				continue
			}
			f.Add(value, 1990, 4, 11)
			f.Add(value[:len(value)-1], 2024, 2, 29)
			f.Add(value+"0", 2001, 13, 0)
		}
	}
	for _, odd := range []string{"", " ", "0", "PL", "\x00", "\xff", "٩٠٠٤١١٥٨٠٢٨", "\u017ble", "--", "4111-1111 1111.1111"} {
		f.Add(odd, 0, 0, 0)
	}
	f.Fuzz(func(t *testing.T, value string, year, month, day int) {
		for _, scheme := range schemes {
			for _, found := range schemeFaults(scheme, value, provider.Date{Year: year, Month: month, Day: day}) {
				t.Error(found)
			}
		}
	})
}

// lying is a scheme that contradicts itself in every way the check above asks
// about.
type lying struct{}

func (lying) ID() string                                                 { return "lying" }
func (lying) Capabilities() []capability.Name                            { return nil }
func (lying) Generate(provider.Request) (string, error)                  { return "", nil }
func (lying) Validate(string) provider.Verdict                           { return provider.Verdict{Valid: true, Reason: "no"} }
func (lying) CheckDigits(value string) ([]int, bool)                     { return []int{len(value)}, true }
func (lying) WithCheckDigits(value string) (string, error)               { return value + "0", nil }
func (lying) UnassignedTargets() []string                                { return []string{"nowhere"} }
func (lying) WithUnassigned(value, _ string) (string, error)             { return value, nil }
func (lying) EncodedDate(string) (provider.Date, bool)                   { return provider.Date{}, true }
func (lying) WithDate(value string, _ provider.Date) (string, error)     { return value, nil }
func (lying) EncodedGender(string) (provider.Gender, bool)               { return provider.Unknown, false }
func (lying) WithGender(value string, _ provider.Gender) (string, error) { return value, nil }
func (lying) Grouped(value, _ string) string                             { return value + "x" }

// The check has to see each of those, or the target proves nothing.
func TestTheCheckOfASchemeSeesEveryWayItCanContradictItself(t *testing.T) {
	said := strings.Join(schemeFaults(lying{}, "12", provider.Date{Year: 1990, Month: 1, Day: 1}), "\n")
	for _, wanted := range []string{"says two things", "check digits stand at", "given its check digits became",
		"worked out twice", "it is what it was", "moved there again", "given the date", "given female", "given male",
		"printed in groups"} {
		if !strings.Contains(said, wanted) {
			t.Errorf("nothing said %q in:\n%s", wanted, said)
		}
	}
}

// Whatever somebody writes as a pattern, it is refused with words or every
// value has its shape: the places drawn from their alphabets, the rest as
// written, and no two numbers of the domain giving one value.
func FuzzAPatternDrawsWhatItSays(f *testing.F) {
	for _, seed := range []string{"???-#####", "#", "*", "", " ", "=#", "+?", "a", `\#`, "ż#", "\x00#", "#####################",
		strings.Repeat("*", patternLongest), strings.Repeat("#", patternLongest+1), "A-#?*z 0"} {
		f.Add(seed, int64(0), int64(1))
	}
	f.Fuzz(func(t *testing.T, pattern string, row, other int64) {
		source := New("en-US", "fuzz")
		value, err := skuIn(source, row, &pattern)
		if err != nil {
			if fault.KindOf(err) != fault.Config {
				t.Errorf("%q was refused as %v: %v", pattern, fault.KindOf(err), err)
			}
			return
		}
		if !drawnFromPattern(value, pattern) {
			t.Errorf("%q gave %q", pattern, value)
		}
		domain, counted := source.DomainOf(generate.Request{Generator: SKU, At: skuAt(row),
			Settings: []recipe.Parameter{{Name: SettingPattern, Value: pattern}}})
		if !counted {
			return
		}
		one, another := abs(row)%domain.Size, abs(other)%domain.Size
		first, second := domain.At(one), domain.At(another)
		if !drawnFromPattern(first, pattern) || (one == another) != (first == second) {
			t.Errorf("%q has %q at %d and %q at %d", pattern, first, one, second, another)
		}
	})
}

// abs is a number without its sign, and nought for the one number that has no
// positive counterpart.
func abs(number int64) int64 { return max(number, -number, 0) }

// drawnFromPattern reports whether a value could have come from a pattern, read
// from what the pattern promises a person rather than from the code drawing it.
func drawnFromPattern(value, pattern string) bool {
	if len(value) != len(pattern) {
		return false
	}
	for at := range len(value) {
		got := value[at]
		digit, letter := got >= '0' && got <= '9', got >= 'A' && got <= 'Z'
		fits := got == pattern[at]
		switch pattern[at] {
		case '#':
			fits = digit
		case '?':
			fits = letter
		case '*':
			fits = digit || letter
		}
		if !fits {
			return false
		}
	}
	return true
}

func TestTheCheckOfAPatternRefusesAValueOfAnotherShape(t *testing.T) {
	if !drawnFromPattern("AB-19", "?*-*#") {
		t.Fatal("a value of the pattern was refused")
	}
	for _, value := range []string{"AB-1", "AB-199", "1B-19", "AB+19", "Ab-19", "AB-1X"} {
		if drawnFromPattern(value, "?*-*#") {
			t.Errorf("%q was taken for a value of ?*-*#", value)
		}
	}
}
