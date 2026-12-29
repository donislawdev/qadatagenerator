package mcp

import (
	"context"
	"encoding/json/jsontext"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestexport"
	"github.com/donislawdev/qadatagenerator/internal/adapter/recipeyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
)

// The server as an app sees it is tested in internal/cli, over the real command
// line. Here is what needs a command line of its own: one that never ends, and
// one that says something no real command does.

// wronglyTold is every key the guide describes and the reader does not know, and
// the other way round.
func wronglyTold(told map[string][]keyDoc) (wrong []string) {
	for _, section := range recipeyaml.Sections() {
		var named []string
		for _, doc := range told[section.Name] {
			named = append(named, doc.key)
			if !slices.Contains(section.Keys, doc.key) {
				wrong = append(wrong, section.Name+" has no key "+doc.key)
			}
		}
		for _, key := range section.Keys {
			if !slices.Contains(named, key) {
				wrong = append(wrong, section.Name+"."+key+" is not described")
			}
		}
	}
	return wrong
}

// TestTheGuideNamesEveryKeyOfARecipe holds what an assistant is told against the
// keys the reader of recipes knows.
func TestTheGuideNamesEveryKeyOfARecipe(t *testing.T) {
	for _, wrong := range wronglyTold(recipeKeys()) {
		t.Error(wrong)
	}
	if len(recipeKeys()) != len(recipeParts) || len(recipeyaml.Sections()) != len(recipeParts) {
		t.Errorf("the guide shows %d parts, describes %d and the reader has %d", len(recipeParts), len(recipeKeys()), len(recipeyaml.Sections()))
	}
	for _, part := range recipeParts {
		if !strings.Contains(recipeGuide(), "  "+recipeKeys()[part][0].key+": ") {
			t.Errorf("the guide does not show the part %s", part)
		}
	}
	// The canary: a key taken out and one made up are both seen.
	broken := recipeKeys()
	broken["policy"][0].key = "colour"
	if wrong := wronglyTold(broken); len(wrong) != 2 {
		t.Errorf("a key taken out and one made up gave %v", wrong)
	}
}

// TestTheListsInTheFieldsAreTheOnesOfTheProgram holds the values a field offers
// against the register each of them comes from.
func TestTheListsInTheFieldsAreTheOnesOfTheProgram(t *testing.T) {
	var layers []string
	for _, expectation := range catalog.Expectations() {
		layers = append(layers, string(expectation))
	}
	slices.Sort(layers)
	want := map[string][]string{
		"requests": requests.Names(), "method": requests.Methods(), "auth": {"bearer"}, "manifest": manifestexport.Forms(),
		"expect": layers, "gender": {"female", "male"}, "per_row": {"exactly_one", "any"},
		"what": {"values", "damage", "recipe", "examples"},
	}
	seen := map[string]bool{}
	for _, in := range []any{sending{}, manifestInput{}, quickInput{}, damageInput{}, catalogInput{}} {
		for _, f := range fieldsOf(reflect.TypeOf(in)) {
			if len(f.one) == 0 {
				continue
			}
			got, wanted := slices.Sorted(slices.Values(f.one)), slices.Sorted(slices.Values(want[f.name]))
			if !slices.Equal(got, wanted) {
				t.Errorf("%s offers %v and the program has %v", f.name, got, wanted)
			}
			seen[f.name] = true
		}
	}
	if len(seen) != len(want) {
		t.Errorf("the fields with a list are %v and %d are compared", seen, len(want))
	}
}

// wrongField is what is wrong with one field of a tool, or nothing.
func wrongField(name string, about schema) string {
	says, _ := about["description"].(string)
	if name == "" || len(says) < 10 || !strings.HasSuffix(says, ".") && !strings.HasSuffix(says, `"`) {
		return fmt.Sprintf("is described as %q", says)
	}
	if about["type"] == "integer" && about["maximum"] == 0 {
		return "takes a number and has no largest one"
	}
	return ""
}

// TestEveryFieldIsDescribedAndCanBeRead looks at the struct of every tool: a
// field without a description leaves the model guessing, and a whole number
// without its largest value would be refused whatever it is.
func TestEveryFieldIsDescribedAndCanBeRead(t *testing.T) {
	fields := 0
	for _, offered := range tools() {
		properties := offered.Input.(schema)["properties"].(schema)
		for name, about := range properties {
			fields++
			if wrong := wrongField(name, about.(schema)); wrong != "" {
				t.Errorf("%s.%s %s", offered.Name, name, wrong)
			}
		}
		if offered.Description == "" || offered.Title == "" || offered.Hints.Destructive || offered.Hints.OpenWorld ||
			offered.Hints.ReadOnly != (offered.level == reads) {
			t.Errorf("%s is said to be %+v", offered.Name, offered.Tool)
		}
	}
	if fields < 40 {
		t.Errorf("only %d fields were looked at", fields)
	}
}

// begin is a session over a command line of the test, with one open folder.
func begin(t *testing.T, run Runner) (*session, string) {
	t.Helper()
	folder := t.TempDir()
	store := assistants.At(filepath.Join(t.TempDir(), "assistants.json"))
	allow(t, store, assistants.Settings{Read: true, Act: true, Folders: []string{folder}})
	return &session{store: store, cli: run, longest: 30 * time.Second, turn: make(chan struct{}, 1)}, folder
}

func allow(t *testing.T, store assistants.Store, set assistants.Settings) {
	t.Helper()
	if _, err := store.Change(func(assistants.Settings, error) (assistants.Settings, error) { return set, nil }); err != nil {
		t.Fatal(err)
	}
}

// ask makes one call the way the protocol does.
func (s *session) ask(name, arguments string) (text, refused string) {
	result := s.host().Call(context.Background(), name, jsontext.Value(arguments))
	return result.Text, result.Refused
}

// untilHalted is a command that works until it is stopped.
func untilHalted(_ Command, halt generate.Halt, _, _ io.Writer) Ending {
	for halt.Stopped() == nil {
		time.Sleep(time.Millisecond)
	}
	return Stopped
}

const smallRecipe = `{"recipe":"version: \"0.1\"\nentities:\n  a:\n    count: 3\n    fields:\n      id: { generator: uuid }\n","folder":"my set"}`

// TestACallThatTakesTooLongGivesTheCommandToThePerson lets a call run out of
// time. What it says has to be of use: the command, and where to run it.
func TestACallThatTakesTooLongGivesTheCommandToThePerson(t *testing.T) {
	s, folder := begin(t, func(command Command, halt generate.Halt, data, log io.Writer) Ending {
		if strings.Contains(strings.Join(command.Args(), " "), "--dry-run") {
			return Done
		}
		return untilHalted(command, halt, data, log)
	})
	if _, refused := s.ask("plan_dataset", smallRecipe); refused != "" {
		t.Fatal(refused)
	}
	s.longest = 50 * time.Millisecond
	_, refused := s.ask("make_files", `{"plan":"p1"}`)
	for _, wanted := range []string{"longer than one call may take", "Nothing it made is left", withoutHome(folder), "recipe.yaml", "qadg generate recipe.yaml", "--out=my set"} {
		if !strings.Contains(refused, wanted) {
			t.Errorf("the answer does not say %q: %s", wanted, refused)
		}
	}
	if _, refused := s.ask("quick_values", `{"kind":"pesel"}`); !strings.Contains(refused, "longer than one call may take") {
		t.Errorf("the next call: %s", refused)
	}
	// The canary: the same call in time is done.
	s.longest, s.cli = time.Minute, func(_ Command, _ generate.Halt, data, _ io.Writer) Ending {
		_, _ = io.WriteString(data, "done")
		return Done
	}
	if text, refused := s.ask("make_files", `{"plan":"p1"}`); refused != "" || !strings.Contains(text, "done") {
		t.Errorf("with time enough: %q %q", text, refused)
	}
	// Work that ends after its time was up and was not stopped is done, and
	// saying that nothing is left would be false.
	s.longest, s.cli = 20*time.Millisecond, func(_ Command, _ generate.Halt, data, _ io.Writer) Ending {
		time.Sleep(60 * time.Millisecond)
		_, _ = io.WriteString(data, "done late")
		return Done
	}
	if text, refused := s.ask("make_files", `{"plan":"p1"}`); refused != "" || !strings.Contains(text, "done late") {
		t.Errorf("done after its time: %q %q", text, refused)
	}
}

// TestCommandsRunOneAtATime sends calls side by side, the way an app does.
func TestCommandsRunOneAtATime(t *testing.T) {
	var now, most, ran atomic.Int32
	s, _ := begin(t, func(Command, generate.Halt, io.Writer, io.Writer) Ending {
		most.Store(max(most.Load(), now.Add(1)))
		time.Sleep(5 * time.Millisecond)
		now.Add(-1)
		ran.Add(1)
		return Done
	})
	var all sync.WaitGroup
	for range 8 {
		all.Go(func() {
			if _, refused := s.ask("quick_values", `{"kind":"pesel"}`); refused != "" {
				t.Error(refused)
			}
		})
	}
	all.Wait()
	if most.Load() != 1 || ran.Load() != 8 {
		t.Errorf("%d commands ran and at most %d at once", ran.Load(), most.Load())
	}
}

// TestTheLatestPlansAreKept plans more than one connection remembers.
func TestTheLatestPlansAreKept(t *testing.T) {
	var p plans
	for range keptPlans + 2 {
		p.add(plan{})
	}
	for id, there := range map[string]bool{"p1": false, "p2": false, "p3": true, " P52 ": true, "p53": false, "": false} {
		if _, err := p.find(id); (err == nil) != there {
			t.Errorf("the plan %q: %v", id, err)
		}
	}
}

// TestAnAnswerIsCutWhereItSaysSo hands over an answer longer than an app takes.
func TestAnAnswerIsCutWhereItSaysSo(t *testing.T) {
	long := strings.Repeat("\u0105", longestAnswer)
	got := cut(long)
	kept, note, found := strings.Cut(got, "\n")
	if !found || !strings.Contains(note, "cut here") || !strings.HasPrefix(long, kept) || len(kept) > longestAnswer || len(kept) < longestAnswer-3 {
		t.Errorf("%d bytes were kept and the note is %q", len(kept), note)
	}
	if whole := long[:longestAnswer]; cut(whole) != whole {
		t.Error("an answer of the longest length was cut")
	}
}

// TestAWholeNumberIsReadHoweverItIsWritten holds what plain promises.
func TestAWholeNumberIsReadHoweverItIsWritten(t *testing.T) {
	for number, want := range map[string]string{
		"300": "300", "300.0": "300", "3e2": "300", "3.0E+2": "300", "30000e-2": "300", "-20.0": "-20", "0.0": "0", "-0": "0",
		"0.99999999999999999": "0.99999999999999999", "1e-4000": "1e-4000", "1e400": "1e400", "2.5": "2.5",
		"1e99999999999999999999": "1e99999999999999999999", "44051401359": "44051401359",
	} {
		if got := plain(number); got != want {
			t.Errorf("%s is read as %s, want %s", number, got, want)
		}
	}
}

// TestOneTextIsAListOfIt is the one shape besides a list that a list is read
// from.
func TestOneTextIsAListOfIt(t *testing.T) {
	for given, want := range map[string]string{
		`{"url":"http://localhost/a"}`: "[http://localhost/a]", `{"url":["a","b"]}`: "[a b]", `{"url":[]}`: "[]",
		`{"url":7}`: "url must be a list.", `{"url":[7]}`: "url[0] must be text.", `{"url":{"a":"b"}}`: "url must be a list.",
	} {
		var in sending
		got := ""
		if err := read(jsontext.Value(given), &in); err != nil {
			got = err.Error()
		} else {
			got = fmt.Sprint(in.URL)
		}
		if got != want {
			t.Errorf("%s gave %s, want %s", given, got, want)
		}
	}
}

// TestTheHomeFolderIsShortened looks at the ways a path stands in an answer.
func TestTheHomeFolderIsShortened(t *testing.T) {
	home := filepath.Join(t.TempDir(), "Ann")
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	slashed, doubled := filepath.ToSlash(home), strings.ReplaceAll(home, `\`, `\\`)
	for text, want := range map[string]string{
		"in " + home + ", and " + slashed + "/a.csv": "in ~, and ~/a.csv",
		`{"path":"` + doubled + `"}`:                 `{"path":"~"}`,
		strings.ToUpper(home) + ":":                  "~:",
		home + "a " + home + "-old " + home + "_x":   home + "a " + home + "-old " + home + "_x",
		"nothing here":                               "nothing here",
	} {
		if got := withoutHome(text); got != want {
			t.Errorf("%q became %q, want %q", text, got, want)
		}
	}
	if got := fromHome("~/data"); got != home+"/data" {
		t.Errorf("~/data is %q", got)
	}
	for _, path := range []string{"~ann/data", "a/~/b", "~x"} {
		if got := fromHome(path); got != path {
			t.Errorf("%q became %q", path, got)
		}
	}
}

// FuzzWhereAPathLeads looks for a path that is taken and lies outside the open
// folder.
func FuzzWhereAPathLeads(f *testing.F) {
	root := f.TempDir()
	open := filepath.Join(root, "open")
	for _, dir := range []string{open, filepath.Join(root, "private")} {
		if err := os.Mkdir(dir, 0o755); err != nil {
			f.Fatal(err)
		}
	}
	for _, path := range []string{"", ".", "a/b.csv", "../private", `..\private`, "a/../../private", open, open + "/a", root, "~/a", "C:a", "//a/b",
		`\\?\C:\a`, "NUL", "a/con", "a\x00b", "a:b", "...", "a//b", "./-a", "a ", "a."} {
		f.Add(path)
	}
	f.Fuzz(func(t *testing.T, path string) {
		at, err := folders{open}.place(path)
		if err != nil {
			if strings.TrimSpace(err.Error()) == "" {
				t.Fatalf("%q is refused without a word", path)
			}
			return
		}
		inside, err := filepath.Rel(open, at.full())
		if err != nil || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) || !filepath.IsLocal(inside) {
			t.Fatalf("%q leads to %s", path, at.full())
		}
	})
}

// FuzzACallIsReadOrRefusedInWords hands every tool arguments of any shape. The
// command line behind it does nothing, so this is about the reading alone.
func FuzzACallIsReadOrRefusedInWords(f *testing.F) {
	all := tools()
	for i, arguments := range []string{"{}", "null", "[]", "7", `{"kind":"pesel","count":1e1}`, `{"values":[1,"a",true,null,[]]}`,
		`{"settings":{"brand":"visa","":""}}`, `{"what":"values"}`, `{"file":"a","folder":"b","layers":["L2"],"types":{"a":"b"}}`, `{"page":-1,"path":"x"}`} {
		f.Add(uint8(i), arguments)
	}
	f.Fuzz(func(t *testing.T, which uint8, arguments string) {
		if !jsontext.Value(arguments).IsValid() {
			t.Skip()
		}
		s, _ := begin(t, func(command Command, _ generate.Halt, _, log io.Writer) Ending {
			for _, flag := range command.Flags {
				if !strings.HasPrefix(flag, "--") {
					t.Errorf("%q stands where a flag does", flag)
				}
			}
			_, _ = fmt.Fprint(log, "x")
			return Refused
		})
		text, refused := s.ask(all[int(which)%len(all)].Name, arguments)
		if (text == "") == (refused == "") {
			t.Fatalf("answered %q and refused %q", text, refused)
		}
	})
}
