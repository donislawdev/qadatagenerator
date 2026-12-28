package values

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/dateform"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Every setting of this build is declared whole for its kind, its default
// passes its own rule, and a name has one kind whichever generator takes it
// (DEC-366, DEC-367).
func TestEverySettingIsCompleteForItsKind(t *testing.T) {
	declared := map[string][]setting{}
	for generator, known := range producers {
		declared[generator] = known.settings
	}
	for _, gap := range settingGaps(declared) {
		t.Error(gap)
	}
	// The canary: each way a declaration can be broken is found.
	planted := map[string][]setting{
		"no_kind":   {{name: "a", fallback: "x", check: func(string) error { return nil }, longest: 1, takes: patternTakes}},
		"no_check":  {{name: "b", kind: SettingText, fallback: "x", longest: 1, takes: patternTakes}},
		"no_bounds": {{name: "c", kind: SettingWhole, fallback: "5", least: 9, most: 1}},
		"bad_fall":  {{name: "d", kind: SettingWhole, fallback: "40", least: 4, most: 31}},
		"one":       {{name: "e", kind: SettingWhole, fallback: "4", least: 4, most: 31}},
		"two":       {skuPattern, {name: "e", kind: SettingText, fallback: "x", check: func(string) error { return nil }, longest: 1, takes: patternTakes}},
		"no_list":   {{name: "f", kind: SettingChoice, fallback: "x"}},
		"twice":     {{name: "g", kind: SettingChoice, fallback: "x", choices: []string{"x", "y", "x"}}},
		"off_list":  {{name: "h", kind: SettingChoice, fallback: "z", choices: []string{"x", "y"}}},
		"list_a":    {{name: "i", kind: SettingChoice, fallback: "x", choices: []string{"x", "y"}}},
		"list_b":    {{name: "i", kind: SettingChoice, fallback: "x", choices: []string{"x"}}},
		"offer_bad": {formatSetting("j", dateform.Date, "YYYY", "nonsense")},
		"offer_dup": {formatSetting("k", dateform.Date, "YYYY", "MM", "MM")},
		"offer_def": {{name: "l", kind: SettingText, fallback: "x", check: func(string) error { return nil }, longest: 1,
			takes: patternTakes, suggested: []string{"y", "x"}}},
	}
	if gaps := settingGaps(planted); len(gaps) != 12 {
		t.Errorf("twelve broken declarations gave %d findings: %v", len(gaps), gaps)
	}
}

// settingGaps is every way the declarations fail their kinds.
func settingGaps(declared map[string][]setting) []string {
	var gaps []string
	met := meanings{kinds: map[string]string{}, lists: map[string][]string{}}
	for _, generator := range slices.Sorted(maps.Keys(declared)) {
		for _, one := range declared[generator] {
			where := generator + " " + one.name
			if gap := kindGap(one); gap != "" {
				gaps = append(gaps, where+gap)
				continue
			}
			if err := one.verdict(one.fallback); err != nil {
				gaps = append(gaps, where+" refuses its own default: "+err.Error())
			}
			if gap := offerGap(one); gap != "" {
				gaps = append(gaps, where+gap)
			}
			gaps = append(gaps, met.twoMeanings(generator, one)...)
		}
	}
	return gaps
}

// meanings are the kind and the offered values of every setting met so far, by
// its name.
type meanings struct {
	kinds map[string]string
	lists map[string][]string
}

// twoMeanings is what a setting says otherwise than one of its name met before,
// and remembers it. A name means one thing (DEC-366), and the window offers a
// choice from the list every generator taking it shares (SettingNamed).
func (m meanings) twoMeanings(generator string, one setting) []string {
	var gaps []string
	if earlier, seen := m.kinds[one.name]; seen && earlier != one.kind {
		gaps = append(gaps, one.name+" is "+earlier+" for one generator and "+one.kind+" for "+generator)
	}
	offers := slices.Concat(one.choices, one.suggested)
	if earlier, seen := m.lists[one.name]; seen && !slices.Equal(earlier, offers) {
		gaps = append(gaps, one.name+" offers "+strings.Join(earlier, " ")+" for one generator and "+
			strings.Join(offers, " ")+" for "+generator)
	}
	m.kinds[one.name], m.lists[one.name] = one.kind, offers
	return gaps
}

// offerGap is what is wrong with the values a text setting offers ready to pick,
// empty when nothing: the default stands first, each is offered once, and each
// is one the setting takes.
func offerGap(one setting) string {
	if len(one.suggested) == 0 {
		return ""
	}
	if one.suggested[0] != one.fallback {
		return " offers " + one.suggested[0] + " before its default"
	}
	if len(slices.Compact(slices.Sorted(slices.Values(one.suggested)))) != len(one.suggested) {
		return " offers a value twice"
	}
	for _, offered := range one.suggested {
		if err := one.verdict(offered); err != nil {
			return " offers a value it refuses: " + err.Error()
		}
	}
	return ""
}

// kindGap is what a declaration lacks for its kind, empty when nothing.
func kindGap(one setting) string {
	switch one.kind {
	case SettingText:
		if one.check == nil || one.longest <= 0 || one.takes == nil {
			return " is text and does not say how it is checked, how long it is or what it takes"
		}
	case SettingWhole:
		if one.least > one.most {
			return " takes whole numbers from above its top"
		}
	case SettingChoice:
		if len(one.choices) == 0 {
			return " is a choice with nothing to choose from"
		}
		if len(slices.Compact(slices.Sorted(slices.Values(one.choices)))) != len(one.choices) {
			return " lists one of its choices twice"
		}
	default:
		return " has no kind"
	}
	return ""
}

// A choice takes the words of its list as written and nothing else, and its
// refusal names the setting, the value, every choice and the default. Its field
// is as long as the longest word and takes only the letters the words hold.
func TestAChoiceSettingTakesItsListAndNothingElse(t *testing.T) {
	for _, taken := range cardGrouping.choices {
		if err := cardGrouping.verdict(taken); err != nil {
			t.Errorf("%q was refused: %v", taken, err)
		}
	}
	for _, refused := range []string{"", "Spaces", " spaces", "space", "tabs"} {
		err := cardGrouping.verdict(refused)
		if err == nil {
			t.Errorf("%q was taken, and is not one of %v", refused, cardGrouping.choices)
			continue
		}
		says, instead := err.Error(), fault.InsteadOf(err)
		if fault.KindOf(err) != fault.Config || !strings.Contains(says, "grouping") ||
			!strings.Contains(says, "none, spaces, hyphens") || !strings.Contains(instead, "leave grouping out for none") {
			t.Errorf("%q was refused as %v: %q, instead %q", refused, fault.KindOf(err), says, instead)
		}
	}
	shape := cardGrouping.spec()
	if shape.Kind != SettingChoice || shape.Longest != len("hyphens") || shape.Default != groupingNone ||
		!slices.Equal(shape.Choices, cardGrouping.choices) {
		t.Errorf("the spec is %+v", shape)
	}
	for character, takes := range map[rune]bool{'s': true, 'y': true, 'z': false, 'S': false, ' ': false} {
		if shape.Takes(character) != takes {
			t.Errorf("the field takes %q: %v, and should %v", character, !takes, takes)
		}
	}
	// The list offered is a copy, so a surface sorting it cannot reorder the
	// declaration.
	shape.Choices[0] = "changed"
	if cardGrouping.choices[0] != groupingNone {
		t.Error("changing the offered list changed the declaration")
	}
}

// A whole number is taken between its bounds and in base ten, and anything
// else is refused with the setting, the value, the bounds and the default.
func TestAWholeNumberSettingTakesItsBoundsAndNothingElse(t *testing.T) {
	cost := setting{name: "cost", kind: SettingWhole, fallback: "4", least: 4, most: 31}
	for _, taken := range []string{"4", "10", "31", "010"} {
		if err := cost.verdict(taken); err != nil {
			t.Errorf("%q was refused: %v", taken, err)
		}
	}
	for _, refused := range []string{"3", "32", "-4", "", "abc", "10.5", " 10", "1e1"} {
		err := cost.verdict(refused)
		if err == nil {
			t.Errorf("%q was taken, and is not a whole number from 4 to 31", refused)
			continue
		}
		says, instead := err.Error(), fault.InsteadOf(err)
		if fault.KindOf(err) != fault.Config || !strings.Contains(says, "cost") ||
			!strings.Contains(says, "from 4 to 31") || !strings.Contains(instead, "leave cost out for 4") {
			t.Errorf("%q was refused as %v: %q, instead %q", refused, fault.KindOf(err), says, instead)
		}
	}
}

// The field a surface draws for it takes the characters such a number has.
func TestTheFieldOfAWholeNumberTakesItsCharacters(t *testing.T) {
	shape := setting{name: "cost", kind: SettingWhole, fallback: "4", least: 4, most: 31}.spec()
	if shape.Kind != SettingWhole || shape.Least != 4 || shape.Most != 31 || shape.Longest != 2 || shape.Default != "4" {
		t.Errorf("the spec is %+v", shape)
	}
	for character, takes := range map[rune]bool{'0': true, '9': true, '-': false, '+': false, 'a': false, ' ': false} {
		if shape.Takes(character) != takes {
			t.Errorf("the field takes %q: %v, and should %v", character, !takes, takes)
		}
	}
	below := setting{name: "shift", kind: SettingWhole, fallback: "0", least: -100, most: 5}.spec()
	if !below.Takes('-') || below.Longest != 4 {
		t.Errorf("a setting reaching below zero gave %+v and takes '-' %v", below, below.Takes('-'))
	}
}

// A setting name shared by surfaces is offered the way every generator taking
// it shares it, without any one generator's default.
func TestASettingNamedIsWhatEveryGeneratorTakingItShares(t *testing.T) {
	shape, found := SettingNamed(SettingPattern)
	if !found || shape.Kind != SettingText || shape.Longest != LongestPattern || shape.Takes == nil || shape.Default != "" {
		t.Errorf("the pattern is offered as %+v, found %v", shape, found)
	}
	if _, found := SettingNamed("no-such-setting"); found {
		t.Error("a setting nobody declares was found")
	}
	if New("", "").WholeNumber(SKU, SettingPattern) {
		t.Error("the pattern of a SKU is said to take a whole number")
	}
}
