package cli

import (
	"bytes"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/mutators"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/quick"
	"github.com/donislawdev/qadatagenerator/internal/quick/words"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

// The project website shows what this program says about itself: every
// command with its flags, every exit code, every generator and every kind of
// damage this build carries out. It reads them from web/data/facts/cli.json
// rather than from words written a second time, and this test writes that file
// and holds it to the program (DEC-305).
//
// Run with -update after a deliberate change, then read the diff of the file:
// it is the list of what every page showing these facts now says differently.
//
// What it does not check: the sentences the site writes around these facts,
// and the README, which TestTheReadmeShowsWhatTheProgramDoes walks.
func TestTheSiteFactsAreWhatTheProgramSays(t *testing.T) {
	now := encodeForSite(t, gatherSiteFacts(t))
	if *updateDataset {
		if err := os.WriteFile(siteFactsFile, now, 0o644); err != nil {
			t.Fatalf("cannot write %s: %v", siteFactsFile, err)
		}
		t.Logf("wrote %s. Read its diff before committing it", siteFactsFile)
		return
	}
	committed, err := os.ReadFile(siteFactsFile)
	if err != nil {
		t.Fatalf("cannot read %s, which the website is built from: %v\nWrite it with\n  %s",
			siteFactsFile, err, siteFactsRedo)
	}
	if problem := siteFactsProblem(committed, now); problem != "" {
		t.Error(problem)
	}
}

// The comparison above notices a program that gained a generator the file does
// not name, so a website that fell behind the program cannot pass.
func TestTheSiteFactsCheckNoticesAProgramThatMovedOn(t *testing.T) {
	facts := gatherSiteFacts(t)
	before := encodeForSite(t, facts)
	facts.Generators = append(facts.Generators, siteGenerator{Name: "planted", Produces: "string"})
	after := encodeForSite(t, facts)
	if siteFactsProblem(before, after) == "" {
		t.Fatal("facts naming one more generator read as the same facts, so the website " +
			"could show a list the program no longer has")
	}
	if siteFactsProblem(before, before) != "" {
		t.Fatal("the same facts were reported as different, so the check would fail every build")
	}
}

const (
	siteFactsFile = "../../web/data/facts/cli.json"
	siteFactsRedo = "go test ./internal/cli -run TestTheSiteFactsAreWhatTheProgramSays -update"
)

// siteFacts is the whole file. Every list keeps the order the program keeps,
// so the site shows them in the order the help prints them.
type siteFacts struct {
	Version    string          `json:"version"`
	Commands   []siteCommand   `json:"commands"`
	Flags      []siteFlag      `json:"flags"`
	ExitCodes  []siteExitCode  `json:"exitCodes"`
	Locales    []string        `json:"locales"`
	Generators []siteGenerator `json:"generators"`
	Shelves    []siteShelf     `json:"shelves"`
	Damage     []siteDamage    `json:"damage"`
}

// windowHeading is the heading the window shows a group under, or empty when
// its catalogue has no words for the group, so the website and the README
// stand in the window's words. A catalogue with no words answers with the key
// itself, which words.Group passes on, so that is read as none here.
func windowHeading(group quick.Group) string {
	heading := words.Group(i18n.English, group)
	if heading == string(i18n.GroupKey(group.Name(), group.Kind == quick.GroupCountry)) {
		return ""
	}
	return heading
}

// siteShelf is one group the window lists generators under, with the heading
// the window shows for it. The English website and the README take the
// heading from here, so a group renamed in the window is renamed there too.
// The window is in English only, so the Polish website words the groups itself.
type siteShelf struct {
	Name    string `json:"name"`
	Heading string `json:"heading"`
}

type siteCommand struct {
	Name      string     `json:"name"`
	Arguments string     `json:"arguments"`
	Summary   string     `json:"summary"`
	What      string     `json:"what"`
	Example   string     `json:"example"`
	Flags     []siteFlag `json:"flags"`
}

type siteFlag struct {
	Name    string `json:"name"`
	Summary string `json:"summary"`
}

type siteExitCode struct {
	Code    int    `json:"code"`
	Name    string `json:"name"`
	Meaning string `json:"meaning"`
}

// siteGenerator says where a generator can be filled. A locale it cannot be
// filled in carries the reason help prints for it.
//
// Shelf is the name of the group the window lists the generator under
// (quick.Group.Name), so that the cards of the home page and the sections of
// the page of generators group the kinds the way the program does (DEC-373).
//
// The fields from Title on are the page qadg help prints for the generator,
// read from gatherKindPage rather than from the printed text, so the card the
// website draws for a kind says what the program says (DEC-376). The two
// claims about a scheme come twice: as the window's sentence, and as a fact a
// page words or colours itself (CheckDigit, HarbourCaution). The sentences
// stay English on every language of the site (DEC-309).
type siteGenerator struct {
	Name           string            `json:"name"`
	Produces       string            `json:"produces"`
	Shelf          string            `json:"shelf"`
	Missing        map[string]string `json:"missing,omitempty"`
	Settings       []siteSetting     `json:"settings,omitempty"`
	Title          string            `json:"title"`
	Countries      []string          `json:"countries,omitempty"`
	Masks          []string          `json:"masks,omitempty"`
	Length         string            `json:"length,omitempty"`
	CheckDigit     *bool             `json:"checkDigit,omitempty"`
	Harbour        string            `json:"harbour,omitempty"`
	HarbourSaid    string            `json:"harbourSaid,omitempty"`
	HarbourCaution bool              `json:"harbourCaution,omitempty"`
	Flags          []siteFlag        `json:"flags,omitempty"`
	Example        string            `json:"example"`
	ExampleValue   string            `json:"exampleValue"`
}

// siteGeneratorOf is one generator as the website shows it, from the page
// qadg help prints for it.
func siteGeneratorOf(source values.Source, name string, group quick.Group) siteGenerator {
	page := gatherKindPage(name)
	generator := siteGenerator{
		Name: name, Produces: page.produces, Shelf: group.Name(),
		Settings: siteSettingsOf(source, name),
		Title:    page.title, Countries: page.countries, Masks: page.masks, Length: page.length,
		Flags:   siteFlagsOf(page.flags),
		Example: page.example.command, ExampleValue: page.example.value,
	}
	if page.harbour != "" {
		carried := page.carriesCheckDigit
		generator.CheckDigit = &carried
		generator.Harbour, generator.HarbourSaid = page.harbour, page.harbourSaid
		generator.HarbourCaution = page.answer == quick.HarbourNone
	}
	for _, each := range page.locales {
		if each.unavailable == "" {
			continue
		}
		if generator.Missing == nil {
			generator.Missing = map[string]string{}
		}
		generator.Missing[each.locale] = each.unavailable
	}
	return generator
}

// siteSetting is one setting a generator takes, as its declaration says it
// (DEC-367): the kind of value, the default, and the bounds of a whole number.
type siteSetting struct {
	Name    string `json:"name"`
	Kind    string `json:"kind"`
	Default string `json:"default"`
	Least   *int   `json:"least,omitempty"`
	Most    *int   `json:"most,omitempty"`
}

// siteSettingsOf are the settings of one generator in the order of their names.
func siteSettingsOf(source values.Source, generator string) []siteSetting {
	var settings []siteSetting
	for _, name := range source.SettingsOf(generator) {
		declared, _ := source.SettingOf(generator, name)
		one := siteSetting{Name: name, Kind: declared.Kind, Default: declared.Default}
		if declared.Kind == values.SettingWhole {
			one.Least, one.Most = &declared.Least, &declared.Most
		}
		settings = append(settings, one)
	}
	return settings
}

// siteDamage is one kind of damage this build carries out, as the catalog
// describes it. The example pair is the one the catalog holds to the engine.
type siteDamage struct {
	ID          string `json:"id"`
	Group       string `json:"group"`
	Summary     string `json:"summary"`
	Expectation string `json:"expectation"`
	Confidence  string `json:"confidence"`
	Before      string `json:"before"`
	After       string `json:"after"`
}

func gatherSiteFacts(t *testing.T) siteFacts {
	t.Helper()
	facts := siteFacts{Version: version.Current().Tool, Locales: values.Locales()}

	for _, doc := range commandDocs {
		command := siteCommand{
			Name:      doc.name,
			Arguments: doc.arguments,
			Summary:   doc.summary,
			What:      unwrapped(doc.what),
			Example:   doc.example,
			Flags:     siteFlagsOf(doc.flags),
		}
		facts.Commands = append(facts.Commands, command)
	}
	facts.Flags = siteFlagsOf(flagDocs)
	for _, entry := range exitTable {
		facts.ExitCodes = append(facts.ExitCodes, siteExitCode{int(entry.code), entry.name, entry.meaning})
	}

	source := values.New("", "site")
	shelves := map[string]quick.Group{}
	for _, name := range source.Names() {
		group := quick.Describe(name, facts.Locales[0]).Group
		shelves[group.Name()] = group
		generator := siteGeneratorOf(source, name, group)
		if generator.ExampleValue == "" {
			t.Fatalf("%s has no example for its card: %s", name, gatherKindPage(name).example.refused)
		}
		facts.Generators = append(facts.Generators, generator)
	}
	for _, shelf := range slices.Sorted(maps.Keys(shelves)) {
		heading := windowHeading(shelves[shelf])
		if heading == "" {
			t.Fatalf("the window has no words for the group %s, so the website cannot name it", shelf)
		}
		facts.Shelves = append(facts.Shelves, siteShelf{Name: shelf, Heading: heading})
	}

	loaded, err := catalogyaml.Load()
	if err != nil {
		t.Fatalf("cannot load the catalog: %v", err)
	}
	for _, id := range mutators.IDs() {
		entry, described := loaded.Lookup(id)
		if !described {
			t.Fatalf("%s is carried out by this build and the catalog does not describe it", id)
		}
		group, _, _ := strings.Cut(string(id), ".")
		facts.Damage = append(facts.Damage, siteDamage{
			ID:          string(id),
			Group:       group,
			Summary:     unwrapped(entry.Summary),
			Expectation: string(entry.Expectation),
			Confidence:  string(entry.Confidence),
			Before:      entry.Example.Before,
			After:       entry.Example.After,
		})
	}
	return facts
}

func siteFlagsOf(docs []flagDoc) []siteFlag {
	flags := []siteFlag{}
	for _, doc := range docs {
		flags = append(flags, siteFlag{Name: doc.shown, Summary: doc.what})
	}
	return flags
}

// unwrapped joins the lines a terminal needs into the sentences a web page
// wraps by itself.
func unwrapped(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// siteFactsProblem compares the committed file with what the program says now,
// and names the first line where they part.
func siteFactsProblem(committed, now []byte) string {
	committed = bytes.ReplaceAll(committed, []byte("\r\n"), []byte("\n"))
	if bytes.Equal(committed, now) {
		return ""
	}
	return firstDifference(filepath.ToSlash(siteFactsFile), committed, now, siteFactsRedo)
}

// firstDifference says where a file of the site first parts from what the
// program makes now, and how to write it again. Both the facts and the runs
// of the site are held this way.
func firstDifference(name string, committed, now []byte, redo string) string {
	was, is := strings.Split(string(committed), "\n"), strings.Split(string(now), "\n")
	at := 0
	for at < len(was) && at < len(is) && was[at] == is[at] {
		at++
	}
	return "the website shows what the program no longer does, first at line " +
		strconv.Itoa(at+1) + " of " + name + ":\n  file:    " +
		lineOr(was, at) + "\n  program: " + lineOr(is, at) +
		"\nWrite it again with\n  " + redo + "\nthen read the diff and commit it."
}

func lineOr(lines []string, at int) string {
	if at < len(lines) {
		return strings.TrimSpace(lines[at])
	}
	return "(the file ends here)"
}
