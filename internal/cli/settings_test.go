package cli

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// quick takes the pattern as a flag named after the setting, and every value
// is drawn in it.
func TestQuickDrawsInThePatternItIsGiven(t *testing.T) {
	got := run("quick", "sku", "--pattern", "PL-??-##", "--count", "20", "--seed", "s")
	if got.code != 0 {
		t.Fatalf("the run ended with %d: %s", got.code, got.log)
	}
	shape := regexp.MustCompile(`^PL-[A-Z]{2}-[0-9]{2}$`)
	lines := strings.Split(strings.TrimSpace(got.data), "\n")
	if len(lines) != 20 {
		t.Fatalf("asked for 20 values and got %d: %q", len(lines), got.data)
	}
	for _, line := range lines {
		if !shape.MatchString(strings.TrimSpace(line)) {
			t.Errorf("%q is not in the pattern PL-??-##", line)
		}
	}
}

// A pattern the generator refuses, and a pattern given to a generator that
// takes none, are both refused before a value is written, with the code of a
// bad flag and what to do instead.
func TestQuickRefusesAPatternItCannotUse(t *testing.T) {
	for _, c := range []struct {
		args []string
		says []string
	}{
		{[]string{"quick", "sku", "--pattern", "SKU"}, []string{"--pattern cannot be used", `"SKU" has no #`, labelTry}},
		{[]string{"quick", "sku", "--pattern", ""}, []string{"--pattern cannot be used", "is empty"}},
		{[]string{"quick", "first_name", "--pattern", "###"}, []string{"--pattern is not a setting of first_name", labelAllowed + "sku"}},
	} {
		got := run(c.args...)
		if got.code != int(codeUsage) || got.data != "" {
			t.Errorf("%v ended with %d and wrote %q", c.args, got.code, got.data)
		}
		for _, said := range c.says {
			if !strings.Contains(got.log, said) {
				t.Errorf("%v does not say %q: %q", c.args, said, got.log)
			}
		}
	}
}

// A setting of two words is typed with a hyphen, as every other flag of two
// words is, and a refusal names it the way it is typed. What somebody typed as
// a value is quoted back as it was, underscore and all.
func TestASettingOfTwoWordsIsTypedAndNamedWithAHyphen(t *testing.T) {
	got := run("quick", "card_expiry", "--first-year", "2031", "--last-year", "2031", "--year-digits", "4",
		"--count", "5", "--seed", "s")
	if got.code != 0 {
		t.Fatalf("the run ended with %d: %s", got.code, got.log)
	}
	shape := regexp.MustCompile(`^(0[1-9]|1[0-2])/2031$`)
	for _, line := range strings.Split(strings.TrimSpace(got.data), "\n") {
		if !shape.MatchString(strings.TrimSpace(line)) {
			t.Errorf("%q is not a month of 2031 with the year written whole", line)
		}
	}
	for _, c := range []struct {
		args []string
		says []string
	}{
		{[]string{"--first-year", "2035", "--last-year", "2031"}, []string{
			"--last-year cannot be used: first-year is 2035 and last-year is 2031", labelTry + "write a first-year that is not after last-year"}},
		{[]string{"--first-year", "1999"}, []string{
			"--first-year cannot be used: first-year is 1999", "from 2000 to 2099, or leave first-year out for 2030"}},
		{[]string{"--first-year", "last_year"}, []string{`first-year is "last_year"`}},
	} {
		got := run(append([]string{"quick", "card_expiry"}, c.args...)...)
		if got.code != int(codeUsage) || got.data != "" {
			t.Errorf("%v ended with %d and wrote %q", c.args, got.code, got.data)
		}
		for _, said := range c.says {
			if !strings.Contains(got.log, said) {
				t.Errorf("%v does not say %q: %q", c.args, said, got.log)
			}
		}
	}
}

// A setting is a flag of quick named after it, so a setting named like a flag
// every command has would take that flag over. One named like a flag of quick
// itself stops the program as the flags are declared, which the first line
// here would do.
func TestNoSettingIsNamedLikeAFlagQuickAlreadyHas(t *testing.T) {
	own := declareQuick(flag.NewFlagSet("quick", flag.ContinueOnError))
	if len(own.settings) == 0 || len(own.settings) != len(quick.SettingNames()) {
		t.Fatalf("quick declares %d setting flags for %d settings", len(own.settings), len(quick.SettingNames()))
	}
	var taken []string
	for _, doc := range append(append([]flagDoc{}, crossCuttingFlagDocs...), reportFlagDocs...) {
		taken = append(taken, doc.names...)
	}
	if !slices.Contains(taken, "--json") || !slices.Contains(taken, "--version") {
		t.Fatal("the flags this test holds the settings against are not where it looks")
	}
	for _, name := range quick.SettingNames() {
		if slices.Contains(taken, commandline.Setting(name)) {
			t.Errorf("the setting %s is named like a flag quick already has", name)
		}
	}
}

// A pattern the generator refuses is refused by validate and by generate in
// the same words, with the configuration code, and generate writes nothing.
// Both verbs read the recipe through their own door, so each is asked here.
func TestARefusedPatternStopsValidateAndGenerateAlike(t *testing.T) {
	path := recipeFile(t, `version: "0.1"
entities:
  product:
    count: 3
    fields:
      sku: { generator: sku, pattern: "SKU" }
`)
	out := filepath.Join(t.TempDir(), "out")
	said := `the pattern "SKU" has no #, ? or *`
	for _, verb := range [][]string{{"validate", path}, {"generate", path, "--out", out}} {
		got := run(verb...)
		if got.code != int(codeConfig) || !strings.Contains(got.log, said) {
			t.Errorf("%s ended with %d and said %q", verb[0], got.code, got.log)
		}
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Errorf("generate refused the recipe and still made %s: %v", out, err)
	}
}

// A pattern sku takes is read by both verbs, so neither reports it as a
// declaration nobody checked, while a pattern beside a first name still is.
func TestAPatternTheGeneratorTakesIsNotReportedAsUnchecked(t *testing.T) {
	path := recipeFile(t, `version: "0.1"
entities:
  product:
    count: 3
    fields:
      sku: { generator: sku, pattern: "PL-??-####" }
      name: { generator: first_name, pattern: "###" }
`)
	out := filepath.Join(t.TempDir(), "out")
	for _, verb := range [][]string{{"validate", path}, {"generate", path, "--out", out}} {
		got := run(verb...)
		if got.code != 0 {
			t.Fatalf("%s ended with %d: %q", verb[0], got.code, got.log)
		}
		if strings.Contains(got.log, "fields.sku.pattern") || !strings.Contains(got.log, "fields.name.pattern") {
			t.Errorf("%s reported the unchecked settings as %q", verb[0], got.log)
		}
	}
}
