package cli

import (
	"maps"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// placesOnTheDisk are the flags whose value names a place to write to, or one
// that assistants may write to from then on.
//
// 🔴 They are never handed a fuzzed value. The commands here run for real, so
// one would write into whatever directory of the person running the tests the
// fuzzer came up with.
var placesOnTheDisk = map[string]bool{"--out": true, "--junit": true, "--folder": true}

// placeholders are what the help shows for a value that is not such a place. A
// flag shown with anything else stops the test until somebody says which of the
// two it is.
var placeholders = map[string]bool{"<char>": true, "<form>": true, "<generator>": true, "<how>": true,
	"<list>": true, "<name>": true, "<number>": true, "<share>": true, "<text>": true, "<pattern>": true,
	"<female|male>": true, "<YYYY-MM-DD>": true, "<brand>": true, "<format>": true, "<year>": true,
	"<grouping>": true, "<digits>": true, "<which>": true, "<HH:mm>": true, "<offset>": true,
	"<tool>": true, "<address>": true, "<statuses>": true}

// typed is one flag of one command that takes a value.
type typed struct{ verb, flag string }

// everyTyped lists the flags a value is typed after, out of the register the
// help is printed from, so a flag added tomorrow is fuzzed from its first day.
func everyTyped(t testing.TB) []typed {
	t.Helper()
	var all []typed
	for _, verb := range commandDocs {
		for _, flag := range verb.flags {
			_, shown, takes := strings.Cut(flag.shown, " ")
			if !takes || placesOnTheDisk[flag.names[0]] {
				continue
			}
			if !placeholders[shown] {
				t.Fatalf("%s %s: say in placesOnTheDisk or in placeholders whether its value is a place to write to",
					verb.name, flag.shown)
			}
			all = append(all, typed{verb.name, flag.names[0]})
		}
	}
	return all
}

// manyValues finds a count that would only take time: quick writes as many
// values as it is asked for.
var manyValues = regexp.MustCompile(`[0-9]{4}`)

// asksForMany reports whether a value typed after this flag is such a count.
func (one typed) asksForMany(value string) bool {
	return one.flag == "--count" && manyValues.MatchString(value)
}

// seedOddLocales starts the fuzzing from every kind in a locale that names no
// language and in one that names no country.
//
// The fuzzing found a bank code that ended as an internal defect in both,
// because that kind alone takes its country from the locale.
func seedOddLocales(f *testing.F, flags []typed, generators []string) {
	f.Helper()
	locale, count := slices.Index(flags, typed{commandQuick, "--locale"}), slices.Index(flags, typed{commandQuick, "--count"})
	if locale < 0 || count < 0 {
		f.Fatal("quick has no --locale or no --count, so no kind is asked for in an odd locale")
	}
	for which := range generators {
		for _, odd := range []string{"0", "pl"} {
			f.Add(uint8(locale), odd, uint8(count), "3", uint8(which))
		}
	}
}

// seedSettings starts the fuzzing from every setting of every kind at its
// default, and from the hash that is slow on purpose.
func seedSettings(f *testing.F, flags []typed, generators []string) {
	f.Helper()
	at := func(flag string) uint8 {
		return uint8(slices.IndexFunc(flags, func(one typed) bool { return one.flag == flag }))
	}
	for _, name := range quick.SettingNames() {
		for _, taker := range quick.TakersOf(name) {
			setting, _ := quick.SettingOf(taker, name)
			flag := settingFlagDocsOf(taker)[slices.Index(quick.SettingsOf(taker), name)].names[0]
			f.Add(at(flag), setting.Default, at("--count"), "3", uint8(slices.Index(generators, taker)))
		}
	}
	f.Add(at("--cost"), "31", at("--count"), "1", uint8(slices.Index(generators, "bcrypt")))
}

// seedRequests starts the fuzzing from a run that writes requests, for each tool.
// They need two flags at once, and the fuzzer would hardly find the pair.
func seedRequests(f *testing.F, flags []typed) {
	f.Helper()
	for _, verb := range []string{commandGenerate, commandCorrupt} {
		tool, address := slices.Index(flags, typed{verb, "--requests"}), slices.Index(flags, typed{verb, "--url"})
		if tool < 0 || address < 0 {
			f.Fatalf("%s has no --requests or no --url, so no requests are asked for", verb)
		}
		for _, name := range requests.Names() {
			f.Add(uint8(tool), name, uint8(address), "http://localhost/o?a=1", uint8(0))
		}
	}
}

// slowestRun is how long one run may take before it is stopped. The fuzzer ends
// a run that takes ten seconds and calls it a crash, and one password hash at a
// cost of 31, which --cost takes, is hours of work on purpose.
const slowestRun = 2 * time.Second

// stopAt is the end of a run at a moment.
type stopAt struct{ at time.Time }

func (s *stopAt) Stopped() error {
	if time.Now().Before(s.at) {
		return nil
	}
	return fault.New(fault.Interrupted, "this run took too long")
}

// 🔴 Whatever somebody types after a flag, the command takes it or refuses it
// in words. The two commands that write do write, into a directory of the test.
//
// A dry run would be safer still and would have missed the empty seed, which
// failed only after the whole file had been damaged.
func FuzzTheValueOfEveryFlagIsAnswered(f *testing.F) {
	flags := everyTyped(f)
	generators := values.New("", "").Names()
	for which := range flags {
		for _, value := range []string{"", " ", "0", "-1", "json", "L2,L3", "100%", "pl-PL", "\x00", "\xff", "=", "--help"} {
			f.Add(uint8(which), value, uint8(which), value, uint8(0))
		}
	}
	seedOddLocales(f, flags, generators)
	seedSettings(f, flags, generators)
	seedRequests(f, flags)
	recipe, dir := policyRecipe(f), f.TempDir()
	results := documentIn(f, dir, "results.csv", []byte("row,status\n1,422\n"))
	promised := manifestFor(f, dir, catalog.Rejection, catalog.Hard)
	source := documentIn(f, dir, "source.csv", []byte("id,name,card\n1,Anna,4111111111111111\n2,Ewa,378282246310005\n"))
	described := documentIn(f, dir, "openapi.yaml", []byte(shopAPI))
	before := map[string][]string{
		commandGenerate: {"--out", filepath.Join(dir, "generated"), "--overwrite"},
		commandCorrupt:  {"--layers", "L2", "--rows", "100%", "--out", filepath.Join(dir, "damaged"), "--overwrite"},
	}
	f.Fuzz(func(t *testing.T, first uint8, value string, second uint8, other string, generator uint8) {
		one, two := flags[int(first)%len(flags)], flags[int(second)%len(flags)]
		if one.asksForMany(value) || two.asksForMany(other) {
			t.Skip("this many values would only take time")
		}
		given := append([]string{one.verb}, before[one.verb]...)
		given = append(given, one.flag, value)
		if two.verb == one.verb {
			given = append(given, two.flag, other)
		}
		given = append(given, map[string][]string{commandGenerate: {recipe}, commandCorrupt: {source},
			commandVerify: {promised, results}, commandInspect: {"44051401359"}, commandRecipe: {described},
			commandQuick: {generators[int(generator)%len(generators)]}}[one.verb]...)
		slow := &stopAt{time.Now().Add(slowestRun)}
		got, allowed := invoke(Environment{Halt: slow}, given...), []exitCode{codeOK, codeUsage, codeConfig, codeData, codeInvalid}
		if slow.Stopped() != nil {
			allowed = append(allowed, codeInterrupted)
		}
		if one.verb == commandVerify {
			allowed = append(allowed, codeExpectation)
		}
		for _, found := range endingFaults(got, allowed...) {
			t.Errorf("%q: %s", given, found)
		}
	})
}

// harmless are the commands that open no file and write none, whatever stands
// after them.
var harmless = map[string]bool{commandQuick: true, commandInspect: true, commandHelp: true}

// 🔴 Whatever the whole line of arguments is, it is answered in words.
//
// Only lines naming no command that opens a file are run. The others would
// open whatever the fuzzer came up with: a device that waits for the keyboard,
// or a path on another machine.
func FuzzEveryLineOfArgumentsIsAnswered(f *testing.F) {
	for _, line := range [][]string{{}, {"--help"}, {"-h"}, {"--version", "--json"}, {"--license", "--quiet"}, {"--quiet", "--verbose"},
		{commandHelp, "generators"}, {commandHelp, commandCorrupt}, {commandHelp, "pesel"}, {"--"}, {"-"}, {""}, {"---x"}, {"--=x"},
		{"--json", commandQuick, "iban", "--seed", "1"}, {commandQuick, "pesel", "--gender=female", "--birth-date", "2000-02-29"},
		{commandQuick, "--", "city"}, {"quik"}, {commandInspect, "4111111111111111", "--kind=card"}, {commandInspect, "--json", "a", "b"},
		{commandInspect, "-"}, {"--no-color=x"}, {commandQuick, "city", "--seed", "a", "--seed", "b"}, {"\xff\x00"}} {
		f.Add(strings.Join(line, "\n"))
	}
	opens := map[string]bool{}
	for _, verb := range commandDocs {
		opens[verb.name] = !harmless[verb.name]
	}
	f.Fuzz(func(t *testing.T, line string) {
		given := strings.Split(line, "\n")
		if slices.ContainsFunc(given, func(one string) bool { return opens[one] }) && given[0] != commandHelp {
			t.Skip("this command opens files")
		}
		if strings.Contains(line, "count") && manyValues.MatchString(line) {
			t.Skip("this many values would only take time")
		}
		got := run(given...)
		for _, found := range endingFaults(got, codeOK, codeUsage, codeConfig, codeData, codeInvalid) {
			t.Errorf("%q: %s", given, found)
		}
	})
}

// Every command that takes a value after a flag is reached, and no flag naming
// a place to write to is. Without the first the targets could fuzz nothing, and
// without the second they could write anywhere.
func TestTheFuzzedFlagsAreEveryFlagButThePlacesToWriteTo(t *testing.T) {
	reached := map[string]int{}
	for _, one := range everyTyped(t) {
		reached[one.verb]++
		if placesOnTheDisk[one.flag] {
			t.Errorf("%s %s is fuzzed and names a place to write to", one.verb, one.flag)
		}
	}
	want := []string{commandCorrupt, commandGenerate, commandInspect, commandQuick, commandRecipe, commandVerify}
	if got := slices.Sorted(maps.Keys(reached)); !slices.Equal(got, want) {
		t.Errorf("the fuzzed commands are %v, want %v", got, want)
	}
	for flag := range placesOnTheDisk {
		if !strings.Contains(renderedHelp(t), flag+" ") {
			t.Errorf("%s is kept away from the fuzzer and no command has it any more", flag)
		}
	}
}

// renderedHelp is the help of the commands that write, or let others do it.
func renderedHelp(t *testing.T) string {
	t.Helper()
	all := ""
	for _, name := range []string{commandGenerate, commandCorrupt, commandVerify, commandMCP} {
		all += run(commandHelp, name).data
	}
	return all
}
