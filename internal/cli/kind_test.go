package cli

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// Every generator has a page of its own, and the example on it is what the
// command it shows prints. The command is run through the program rather than
// through the mode, so a page whose example came from a different seed, locale
// or count than the line printed beside it goes red here.
func TestEveryGeneratorHasAPageWhoseExampleIsWhatItsCommandPrints(t *testing.T) {
	names := values.New("", "guard").Names()
	if len(names) == 0 {
		t.Fatal("the register carries no generator, so this walked nothing")
	}
	for _, name := range names {
		got := run(commandHelp, name)
		if got.code != 0 {
			t.Errorf("help %s ended with %d and said %q", name, got.code, got.log)
			continue
		}
		page := gatherKindPage(name)
		if !strings.HasPrefix(got.data, name+"   ") || !strings.Contains(got.data, page.produces) {
			t.Errorf("help %s does not begin with the name and say what it produces: %q", name, got.data)
		}
		if page.example.value == "" {
			t.Errorf("%s has no example: %s", name, page.example.refused)
			continue
		}
		args := strings.Fields(page.example.command)
		if len(args) < 3 || args[0] != "qadg" {
			t.Errorf("%s shows the example %q, which is not a qadg command", name, page.example.command)
			continue
		}
		printed := run(args[1:]...)
		if printed.code != 0 || strings.TrimRight(printed.data, "\n") != page.example.value {
			t.Errorf("%s shows %q under %q, and that command printed %q (exit %d)",
				name, page.example.value, page.example.command, printed.data, printed.code)
		}
	}
}

// A kind with a scheme says whether a wrong character is caught and whether a
// value could belong to somebody, and a kind with none says neither, for the
// reason quick.Harbour gives. Asked of the printed page, so a block that is
// gathered and never printed is caught as well.
func TestAPageMakesTheClaimsOfASchemeOnlyForAKindThatHasOne(t *testing.T) {
	schemed, plain := 0, 0
	for _, name := range values.New("", "guard").Names() {
		page := gatherKindPage(name)
		printed := renderKindPage(page)
		hasScheme := quick.Describe(name, quick.DefaultLocale).Scheme != ""
		if hasScheme {
			schemed++
		} else {
			plain++
		}
		says := strings.Contains(printed, kindCheckDigitHeading) && page.harbour != "" &&
			strings.Contains(printed, page.harbour+":\n")
		if says != hasScheme {
			t.Errorf("%s has a scheme: %t, and its page claims a check digit and a range: %t", name, hasScheme, says)
		}
	}
	if schemed == 0 || plain == 0 {
		t.Fatalf("this build has %d kinds with a scheme and %d without, so one half was never asked", schemed, plain)
	}
}

// The example goes to the default locale where the kind can be produced there,
// names another locale where it cannot, and says why there is none where it
// can be produced nowhere, rather than showing a command with nothing under it.
func TestTheExampleGoesWhereTheKindCanBeProduced(t *testing.T) {
	other := ""
	for _, locale := range quick.Locales() {
		if locale != quick.DefaultLocale {
			other = locale
			break
		}
	}
	if other == "" {
		t.Fatal("this build carries one locale, so there is nowhere else for an example to go")
	}
	both := []kindLocale{{locale: quick.DefaultLocale}, {locale: other}}
	if got := kindExampleOf("first_name", both); strings.Contains(got.command, "--locale") || got.value == "" {
		t.Errorf("a kind produced everywhere gets %+v", got)
	}
	away := []kindLocale{{locale: quick.DefaultLocale, unavailable: "no list"}, {locale: other}}
	if got := kindExampleOf("first_name", away); !strings.Contains(got.command, "--locale "+other) || got.value == "" {
		t.Errorf("a kind the default locale cannot produce gets %+v", got)
	}
	nowhere := []kindLocale{{locale: quick.DefaultLocale, unavailable: "no list"}, {locale: other, unavailable: "no list"}}
	if got := kindExampleOf("first_name", nowhere); got.value != "" || got.refused != kindExampleNone+"no list" {
		t.Errorf("a kind produced nowhere gets %+v", got)
	}
}

// helpNameProblems names every generator that shares its name with something
// help already answers about, which would leave its page unreachable.
func helpNameProblems(generators, subjects []string) []string {
	var problems []string
	for _, name := range generators {
		if slices.Contains(subjects, name) {
			problems = append(problems, name)
		}
	}
	return problems
}

// A generator named like a command or like the word generators would never
// get its page, because help answers those first. The canary plants one.
func TestNoGeneratorIsNamedLikeSomethingHelpAlreadyAnswers(t *testing.T) {
	if len(helpNameProblems([]string{"pesel", commandQuick}, helpSubjects())) != 1 {
		t.Fatal("the check did not find a generator planted under the name of a command")
	}
	if problems := helpNameProblems(values.New("", "guard").Names(), helpSubjects()); len(problems) > 0 {
		t.Errorf("these generators are named like a command or a word of help: %v", problems)
	}
}

// settingDocProblems compares the words of the settings with the settings this
// build declares, in both directions.
func settingDocProblems(docs map[string]settingDoc, declared []string) []string {
	var problems []string
	for _, name := range declared {
		if doc, found := docs[name]; !found || doc.value == "" || doc.what == "" {
			problems = append(problems, "the setting "+name+" has no words on the command line")
		}
	}
	for name := range docs {
		if !slices.Contains(declared, name) {
			problems = append(problems, "the command line words "+name+", which no generator takes")
		}
	}
	return problems
}

// Every setting has its words on the command line and nothing else does. The
// help of quick names whose each setting is, read from the register.
func TestEverySettingIsWordedOnceOnTheCommandLine(t *testing.T) {
	planted := map[string]settingDoc{"colour": {"<name>", "A colour."}}
	if len(settingDocProblems(planted, []string{"pattern"})) != 2 {
		t.Fatal("the check passed words for a setting nobody declares, or a setting with none")
	}
	for _, problem := range settingDocProblems(settingDocs, quick.SettingNames()) {
		t.Error(problem)
	}
	got := run(commandHelp, commandQuick)
	for _, name := range quick.SettingNames() {
		line := commandline.Setting(name) + " " + settingDocs[name].value
		for _, taker := range quick.TakersOf(name) {
			if !strings.Contains(got.data, line) || !strings.Contains(got.data, taker) {
				t.Errorf("the help of quick does not list %q as a setting of %s", line, taker)
			}
		}
	}
}

// A paragraph is broken between words at the width of the help, and a word
// wider than a line stands alone rather than being cut.
func TestAParagraphIsBrokenBetweenWordsAtTheWidthOfTheHelp(t *testing.T) {
	long := strings.Repeat("word ", 60)
	for _, line := range strings.Split(wrapped(long), "\n") {
		if utf8.RuneCountInString(line) > helpWidth || !strings.HasPrefix(line, "  ") {
			t.Errorf("the line %q is wider than %d or not set in", line, helpWidth)
		}
	}
	wide := strings.Repeat("x", helpWidth+10)
	if got := wrapped("a " + wide + " b"); got != "  a\n  "+wide+"\n  b" {
		t.Errorf("a word wider than a line was not left whole on a line of its own: %q", got)
	}
	if got := wrapped(""); got != "  " {
		t.Errorf("nothing reads %q", got)
	}
}

// The things a sentence names are joined the way English joins them.
func TestThingsAreNamedTheWayASentenceNamesThem(t *testing.T) {
	for _, each := range []struct {
		things []string
		said   string
	}{
		{nil, ""},
		{[]string{"sku"}, "sku"},
		{[]string{"isbn", "sku"}, "isbn and sku"},
		{[]string{"a", "b", "c"}, "a, b and c"},
	} {
		if got := joinedAnd(each.things); got != each.said {
			t.Errorf("%v reads %q, where it has to read %q", each.things, got, each.said)
		}
	}
}

// A flag a kind reads in some locales only says which, and the page of a kind
// that reads it everywhere does not. Found from the register rather than named,
// so the guard follows the kinds rather than today's surname.
func TestAFlagReadInSomeLocalesOnlySaysWhich(t *testing.T) {
	partial := 0
	for _, name := range values.New("", "guard").Names() {
		var readIn []string
		for _, locale := range quick.Locales() {
			if quick.Reads(name, quick.RoleGender, locale) {
				readIn = append(readIn, locale)
			}
		}
		if len(readIn) == 0 {
			continue
		}
		page := renderKindPage(gatherKindPage(name))
		only := fmt.Sprintf(kindReadOnlyIn, joinedAnd(readIn))
		if len(readIn) < len(quick.Locales()) {
			partial++
			if !strings.Contains(page, only) {
				t.Errorf("%s reads --gender in %v only and its page does not say %q", name, readIn, only)
			}
		} else if strings.Contains(page, "Read in ") {
			t.Errorf("%s reads --gender everywhere and its page names a locale", name)
		}
	}
	if partial == 0 {
		t.Fatal("no kind reads --gender in some locales only, so this guard looked at nothing")
	}
}
