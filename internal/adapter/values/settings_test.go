package values

import (
	"maps"
	"slices"
	"strings"
	"testing"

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
	}
	if gaps := settingGaps(planted); len(gaps) != 5 {
		t.Errorf("five broken declarations gave %d findings: %v", len(gaps), gaps)
	}
}

// settingGaps is every way the declarations fail their kinds.
func settingGaps(declared map[string][]setting) []string {
	var gaps []string
	kinds := map[string]string{}
	for _, generator := range slices.Sorted(maps.Keys(declared)) {
		for _, one := range declared[generator] {
			where := generator + " " + one.name
			switch one.kind {
			case SettingText:
				if one.check == nil || one.longest <= 0 || one.takes == nil {
					gaps = append(gaps, where+" is text and does not say how it is checked, how long it is or what it takes")
					continue
				}
			case SettingWhole:
				if one.least > one.most {
					gaps = append(gaps, where+" takes whole numbers from above its top")
					continue
				}
			default:
				gaps = append(gaps, where+" has no kind")
				continue
			}
			if err := one.verdict(one.fallback); err != nil {
				gaps = append(gaps, where+" refuses its own default: "+err.Error())
			}
			if earlier, seen := kinds[one.name]; seen && earlier != one.kind {
				gaps = append(gaps, one.name+" is "+earlier+" for one generator and "+one.kind+" for "+generator)
			}
			kinds[one.name] = one.kind
		}
	}
	return gaps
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
	shape := cost.spec()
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
	if !found || shape.Kind != SettingText || shape.Longest != patternLongest || shape.Takes == nil || shape.Default != "" {
		t.Errorf("the pattern is offered as %+v, found %v", shape, found)
	}
	if _, found := SettingNamed("no-such-setting"); found {
		t.Error("a setting nobody declares was found")
	}
	if New("", "").WholeNumber(SKU, SettingPattern) {
		t.Error("the pattern of a SKU is said to take a whole number")
	}
}
