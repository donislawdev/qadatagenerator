package values

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// skuAt is the address of one row of a SKU column.
func skuAt(row int64) seed.Coordinate {
	return seed.Coordinate{Entity: "product", Row: row, Field: "sku", Purpose: "value"}
}

// skuIn asks for one SKU in a pattern, or in the default one when the pattern
// is nil.
func skuIn(source Source, row int64, pattern *string) (string, error) {
	req := generate.Request{Generator: SKU, At: skuAt(row)}
	if pattern != nil {
		req.Settings = []recipe.Parameter{{Name: SettingPattern, Value: *pattern}}
	}
	return source.Produce(req)
}

// The default the owner chose on 2026-12-09: three capital letters, a dash and
// five digits, such as ABC-12345.
func TestASKUNobodyDescribedIsThreeLettersADashAndFiveDigits(t *testing.T) {
	shape := regexp.MustCompile(`^[A-Z]{3}-[0-9]{5}$`)
	if shape.MatchString("ABC-1234") || shape.MatchString("abc-12345") {
		t.Fatal("the shape takes a value it should not, so it can say nothing")
	}
	source := New("en-US", "sku-default-2026-12")
	for row := int64(0); row < 500; row++ {
		value, err := skuIn(source, row, nil)
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		if !shape.MatchString(value) {
			t.Fatalf("row %d gave %q, which is not ABC-12345 in shape", row, value)
		}
	}
}

// Each place draws from its own alphabet and every other character stands as
// written, letters and digits of the pattern included. Enough rows that every
// letter and digit turns up at each drawing place.
func TestAPatternDrawsEachPlaceFromItsAlphabetAndKeepsTheRest(t *testing.T) {
	pattern := "SKU-#?*x 0"
	source := New("pl-PL", "sku-places-2026-12")
	seen := make([]map[byte]bool, len(pattern))
	for place := range seen {
		seen[place] = map[byte]bool{}
	}
	for row := int64(0); row < 2000; row++ {
		value, err := skuIn(source, row, &pattern)
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		if len(value) != len(pattern) {
			t.Fatalf("row %d gave %q, which is not as long as %q", row, value, pattern)
		}
		for place := range len(value) {
			seen[place][value[place]] = true
		}
	}
	for place := range len(pattern) {
		want := patternAlphabet(pattern[place])
		if want == "" {
			want = pattern[place : place+1]
		}
		if len(seen[place]) != len(want) {
			t.Errorf("place %d of %q took %d different characters, and draws from %q", place, pattern, len(seen[place]), want)
		}
		for character := range seen[place] {
			if !strings.ContainsRune(want, rune(character)) {
				t.Errorf("place %d of %q took %q, which is not in %q", place, pattern, character, want)
			}
		}
	}
}

// Every refusal names what is wrong, and a pattern on the edge of each is
// taken, so a refusal that fires on everything fails here as surely as one
// that fires on nothing.
func TestEveryPatternThatCannotBeDrawnIsRefusedWithItsReason(t *testing.T) {
	refused := []struct{ pattern, says string }{
		{"", "is empty"},
		{strings.Repeat("#", LongestPattern+1), "takes at most 64"},
		{`AB\#`, "backslash"},
		{"Ż-###", "'Ż'"},
		{"A\t##", `'\t'`},
		{"SKU", "has no #, ? or *"},
		{"0012", "has no #, ? or *"},
		{"=##", "formula"},
		{"+##", "formula"},
		{"-##", "formula"},
		{"@##", "formula"},
	}
	for _, c := range refused {
		err := checkPattern(c.pattern)
		if err == nil {
			t.Errorf("%q was taken, and should be refused", c.pattern)
			continue
		}
		if fault.KindOf(err) != fault.Config || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%q was refused as %v: %q, which does not say %q", c.pattern, fault.KindOf(err), err, c.says)
		}
		if fault.InsteadOf(err) == "" {
			t.Errorf("%q was refused without saying what to write instead", c.pattern)
		}
	}
	taken := []string{"#", "?", "*", strings.Repeat("*", LongestPattern), "SKU-####", " ##", "##=", "a?b#c*", "~!#"}
	for _, pattern := range taken {
		if err := checkPattern(pattern); err != nil {
			t.Errorf("%q was refused: %v", pattern, err)
		}
	}
}

// A pattern the draw refuses is refused on the first row it is asked for, so a
// path that never checked the recipe still gets the sentence rather than a
// value drawn from a pattern nobody looked at.
func TestTheDrawRefusesABadPatternItself(t *testing.T) {
	pattern := "SKU"
	if _, err := skuIn(New("en-US", "x"), 0, &pattern); err == nil || !strings.Contains(err.Error(), "has no #") {
		t.Fatalf("a pattern with nothing to draw gave %v", err)
	}
}

// Every value of a pattern is as long as the pattern, so a field too short for
// it has no value to give and is refused before a row, by the plan reading an
// empty domain, in the words of the draw.
func TestAPatternLongerThanItsFieldIsRefused(t *testing.T) {
	source := New("en-US", "sku-short-2026-12")
	req := generate.Request{Generator: SKU, At: skuAt(0), MaxLength: 8, HasMaxLength: true, Unit: string(recipe.Characters)}
	if _, err := source.Produce(req); err == nil || !strings.Contains(fault.InsteadOf(err), "raise max_length to 9") {
		t.Fatalf("a field of 8 under the default pattern of 9 gave %v", err)
	}
	if domain, known := source.DomainOf(req); !known || domain.Size != 0 {
		t.Fatalf("the domain of a field too short for its pattern was %d values, known %v", domain.Size, known)
	}
	req.MaxLength = 9
	if _, err := source.Produce(req); err != nil {
		t.Fatalf("a field of exactly the length of the pattern was refused: %v", err)
	}
}

// The domain holds every value of the pattern once, the values drawn are among
// them, and its size is the product of what each place draws from.
func TestThePatternDomainHoldsEveryValueOnce(t *testing.T) {
	source := New("en-US", "sku-domain-2026-12")
	for _, c := range []struct {
		pattern string
		size    int64
	}{{"#", 10}, {"?", 26}, {"*", 36}, {"P?#", 260}, {"#-#", 100}} {
		pattern := c.pattern
		req := generate.Request{Generator: SKU, At: skuAt(0),
			Settings: []recipe.Parameter{{Name: SettingPattern, Value: pattern}}}
		domain, known := source.DomainOf(req)
		if !known || domain.Size != c.size {
			t.Fatalf("%q has a domain of %d, known %v, and should have %d", pattern, domain.Size, known, c.size)
		}
		every := map[string]bool{}
		for index := range domain.Size {
			value := domain.At(index)
			if every[value] {
				t.Fatalf("%q holds %q twice", pattern, value)
			}
			every[value] = true
		}
		for row := int64(0); row < 200; row++ {
			value, err := skuIn(source, row, &pattern)
			if err != nil || !every[value] {
				t.Fatalf("%q drew %q (%v), which its domain does not hold", pattern, value, err)
			}
		}
	}
	if domain, _ := source.DomainOf(generate.Request{Generator: SKU, At: skuAt(0)}); domain.Size != 26*26*26*100000 {
		t.Errorf("the default pattern holds %d values, and holds 26^3 * 10^5", domain.Size)
	}
}

// Past what an int64 counts the domain is left unknown, which a unique column
// reads as "draw again" rather than as a number that wrapped round.
func TestAPatternTooWideToCountLeavesItsDomainUnknown(t *testing.T) {
	source := New("en-US", "x")
	for _, c := range []struct {
		places int
		known  bool
	}{{12, true}, {13, false}, {LongestPattern, false}} {
		req := generate.Request{Generator: SKU, At: skuAt(0),
			Settings: []recipe.Parameter{{Name: SettingPattern, Value: strings.Repeat("*", c.places)}}}
		if _, known := source.DomainOf(req); known != c.known {
			t.Errorf("%d places of * gave a domain known %v, and should be %v", c.places, known, c.known)
		}
	}
}

// Every setting is declared once for its generator, and the value it falls
// back on is one its own check takes, so a request that says nothing can
// always be drawn. The list of names is the union of the declarations.
func TestEverySettingIsDeclaredOnceAndItsDefaultIsTaken(t *testing.T) {
	source := New("en-US", "x")
	var union []string
	for _, generator := range source.Names() {
		names := source.SettingsOf(generator)
		if !slices.IsSorted(names) || len(slices.Compact(slices.Clone(names))) != len(names) {
			t.Errorf("%s declares %v, which is not sorted or names a setting twice", generator, names)
		}
		for _, name := range names {
			takesItsDefault(t, source, generator, name)
		}
		union = append(union, names...)
	}
	slices.Sort(union)
	if union = slices.Compact(union); !slices.Equal(union, SettingNames()) {
		t.Errorf("the settings of every generator are %v, and SettingNames says %v", union, SettingNames())
	}
	if !slices.Contains(source.SettingsOf(SKU), SettingPattern) {
		t.Error("sku takes no pattern, so this test checks nothing about one")
	}
}

// takesItsDefault holds a generator to the default of a setting it lists.
func takesItsDefault(t *testing.T, source Source, generator, name string) {
	t.Helper()
	fallback, takes := source.SettingDefault(generator, name)
	if !takes {
		t.Errorf("%s lists %s and has no default for it", generator, name)
	}
	if err := source.CheckSetting(generator, name, fallback); err != nil {
		t.Errorf("%s refuses its own default %s %q: %v", generator, name, fallback, err)
	}
}

// A setting the generator does not take is refused by name, rather than
// checked against the language of somebody else's.
func TestASettingTheGeneratorDoesNotTakeIsRefusedByName(t *testing.T) {
	source := New("en-US", "x")
	err := source.CheckSetting(FirstName, SettingPattern, "###")
	if err == nil || !strings.Contains(err.Error(), "first_name takes no setting called \"pattern\"") {
		t.Fatalf("a pattern given to a first name gave %v", err)
	}
	if _, takes := source.SettingDefault(FirstName, SettingPattern); takes {
		t.Fatal("a first name claims a default pattern")
	}
}
