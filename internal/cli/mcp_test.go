package cli

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/examples"
	"github.com/donislawdev/qadatagenerator/internal/adapter/mutators"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
)

// longestMCPAnswer is the most an answer that lists what the program has may
// weigh. The model pays for every character of it.
const longestMCPAnswer = 24 << 10

// TestAnAssistantIsToldOfEverythingThisBuildMakes asks the server about every
// kind of value and of damage this build has. One added tomorrow has to be on
// the other end without anybody touching the server.
func TestAnAssistantIsToldOfEverythingThisBuildMakes(t *testing.T) {
	c := startMCP(t, true, false)
	list := func(what string) string {
		text := c.must("list_catalog", map[string]any{"what": what})
		if len(text) > longestMCPAnswer {
			t.Errorf("the list of %s weighs %d bytes", what, len(text))
		}
		return text
	}
	kinds, damage, shown := list("values"), list("damage"), list("examples")
	list("recipe")
	names, built := values.New("", "").Names(), mutators.IDs()
	toldOf(c, kinds, names, "Produces:")
	toldOf(c, damage, built, "A correct application:")
	entries, err := examples.Recipes.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := strings.TrimSuffix(entry.Name(), ".yaml")
		if !strings.Contains(shown, name+": ") {
			t.Errorf("an assistant is not told of the example %s: %s", name, shown)
		}
		text := c.must("describe", map[string]any{"name": name})
		if again := c.must("plan_dataset", map[string]any{"recipe": text}); !strings.Contains(again, "a check and a preview") {
			t.Errorf("the example %s is not a recipe the server takes", name)
		}
	}
	if len(names) < 30 || len(built) < 20 || len(entries) < 2 {
		t.Fatalf("%d kinds, %d kinds of damage and %d examples, so this test no longer reads the registries", len(names), len(built), len(entries))
	}
	// The canary: a name no build has is refused by the same call.
	if text := c.refusal("describe", map[string]any{"name": "nosuchkind"}); !strings.Contains(text, "list_catalog") {
		t.Errorf("the refusal does not say where to look: %s", text)
	}
}

// toldOf holds the names of a register against the list an assistant is given
// and against what it is told of each of them, which has to carry the name and
// the words given.
func toldOf[T ~string](c *mcpClient, listed string, names []T, words string) {
	c.t.Helper()
	for _, name := range names {
		told := c.must("describe", map[string]any{"name": string(name)})
		if !strings.Contains(listed, string(name)) || !strings.Contains(told, string(name)) || !strings.Contains(told, words) {
			c.t.Errorf("an assistant is not told of %s", name)
		}
	}
}

// flagsForAnAssistant is what stands for each command and each flag on the side
// of an assistant: a tool, a field of a tool, or why there is none.
var flagsForAnAssistant = map[string]string{
	"validate": "plan_dataset", "generate": "make_files", "corrupt": "make_files", "verify": "verify_results",
	"quick": "quick_values", "inspect": "check_values", "recipe": "draft_recipe", "help": "list_catalog",
	"mcp": "none: what an assistant may do is said by a person",

	"generate --out": "plan_dataset.folder", "generate --dry-run": "plan_dataset", "generate --manifest": "plan_dataset.manifest",
	"generate --seed":    "none: the recipe says it, and the recipe of an assistant is its own to change",
	"generate --format":  "none: the recipe says it",
	"generate --dialect": "none: the recipe says it",
	"corrupt --out":      "plan_damage.folder", "corrupt --dry-run": "plan_damage",
	"verify --junit": "none: a report for a build server, which runs the command itself",

	"generate --overwrite": "none: an assistant never writes over a file (DEC-406)",
	"corrupt --overwrite":  "none: an assistant never writes over a file (DEC-406)",
	"verify --overwrite":   "none: an assistant never writes over a file (DEC-406)",
}

// commandsAndFlags is every command and every flag of its own, as in "quick" and
// "quick --count".
func commandsAndFlags() (names []string) {
	for _, doc := range commandDocs {
		names = append(names, doc.name)
		for _, flag := range doc.flags {
			names = append(names, doc.name+" "+flag.names[0])
		}
	}
	return names
}

// placeForAnAssistant is the tool, the field or the reason that stands for a
// command or a flag. A flag nothing is said of stands for the field with its
// name, and one of a kind of value for a setting.
func placeForAnAssistant(name string, takes func(tool, field string) bool) string {
	if place, said := flagsForAnAssistant[name]; said {
		return place
	}
	verb, flag, isFlag := strings.Cut(name, " --")
	if verb == commandMCP {
		return flagsForAnAssistant[commandMCP]
	}
	if !isFlag {
		return ""
	}
	tool, plans := map[string]string{commandGenerate: "plan_dataset", commandCorrupt: "plan_damage"}[verb]
	if !plans {
		tool = flagsForAnAssistant[verb]
	}
	field := strings.ReplaceAll(flag, "-", "_")
	if verb == commandQuick && !takes(tool, field) {
		field = "settings"
	}
	return tool + "." + field
}

// TestEveryCommandAndFlagHasItsPlaceOnTheSideOfAnAssistant is parity for the
// third surface: a new command or flag has to be given a tool, a field or a
// reason.
func TestEveryCommandAndFlagHasItsPlaceOnTheSideOfAnAssistant(t *testing.T) {
	c := startMCP(t, true, false)
	tools := c.tools()
	takes := func(tool, field string) bool {
		entry := tools[tool]
		return entry != nil && (field == "" || entry["inputSchema"].(map[string]any)["properties"].(map[string]any)[field] != nil)
	}
	used := map[string]bool{}
	for _, name := range commandsAndFlags() {
		place := placeForAnAssistant(name, takes)
		used[name] = true
		tool, field, _ := strings.Cut(place, ".")
		if !strings.HasPrefix(place, "none: ") && !takes(tool, field) {
			t.Errorf("qadg %s stands for %q on the side of an assistant, and there is no such tool or field. "+
				"Add it, or say in flagsForAnAssistant why there is none", name, place)
		}
	}
	for name := range flagsForAnAssistant {
		if !used[name] {
			t.Errorf("flagsForAnAssistant names %q and there is no such command or flag", name)
		}
	}
}

// mcpWords is everything the server puts in front of a model before anybody
// asks it anything.
const mcpWords = "testdata/mcp-words.json"

// TestTheWordsAModelReadsChangeOnlyOnPurpose holds the instructions, the tools,
// the fields and the prompts against a file. These words decide what a model
// does on somebody's computer, so a change of them is seen in a review and never
// comes along with another one. The names and the fields are a contract as well:
// people write prompts and rules around them.
func TestTheWordsAModelReadsChangeOnlyOnPurpose(t *testing.T) {
	c := startMCP(t, true, true)
	all := map[string]any{}
	for _, method := range []string{"server/discover", "tools/list", "prompts/list"} {
		result, bad := c.ask(method, nil)
		if bad != nil {
			t.Fatal(bad)
		}
		delete(result, "_meta")
		all[method] = result
	}
	sent, err := json.Marshal(all)
	if err != nil {
		t.Fatal(err)
	}
	if len(sent) > 24<<10 {
		t.Errorf("everything a model is told before it starts weighs %d bytes, and it is paid for in every conversation", len(sent))
	}
	if n := len(all["server/discover"].(map[string]any)["instructions"].(string)); n > 2000 {
		t.Errorf("the instructions are %d characters long, and an app may cut them at 2000", n)
	}
	for _, p := range all["prompts/list"].(map[string]any)["prompts"].([]any) {
		prompt := p.(map[string]any)
		blanks := map[string]any{}
		for _, a := range prompt["arguments"].([]any) {
			name := a.(map[string]any)["name"].(string)
			blanks[name] = "<" + name + ">"
		}
		result, bad := c.ask("prompts/get", map[string]any{"name": prompt["name"], "arguments": blanks})
		if bad != nil {
			t.Fatal(bad)
		}
		delete(result, "_meta")
		all["prompts/get "+prompt["name"].(string)] = result
	}
	got, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	if *updateDataset {
		if err := os.WriteFile(mcpWords, got, 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	kept, err := os.ReadFile(mcpWords)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != strings.ReplaceAll(string(kept), "\r\n", "\n") {
		t.Errorf("the words a model reads changed. When that was the point, run "+
			"go test ./internal/cli -run TestTheWordsAModelReadsChangeOnlyOnPurpose -update "+
			"and read the difference in %s once more as somebody who would misuse them", mcpWords)
	}
}

// TestWhatAnAssistantMakesIsWhatTheTerminalMakes carries out a plan, saves its
// recipe, and runs the command the answer gives. Both have to leave the same
// data.
func TestWhatAnAssistantMakesIsWhatTheTerminalMakes(t *testing.T) {
	c := startMCP(t, true, true)
	plan := planOf(t, c.must("plan_dataset", map[string]any{"recipe": mcpRecipe, "folder": "set", "requests": "curl",
		"url": []string{"http://localhost:3000/customers"}, "manifest": "gherkin"}))
	made := c.must("make_files", map[string]any{"plan": plan})
	for _, file := range []string{"customer.csv", "expectation-manifest.json", "expectation-manifest.feature", "run-note.json"} {
		if !strings.Contains(made, "  "+file+" (") {
			t.Errorf("the answer does not name %s: %s", file, made)
		}
	}
	saved := c.must("save_recipe", map[string]any{"plan": plan, "path": "recipes/shop.yaml"})
	_, typed, _ := strings.Cut(saved, ": qadg ")
	args := strings.Fields(typed)
	if !slices.Contains(args, "--out=set") || !slices.Contains(args, "--requests=curl") {
		t.Fatalf("the command is not the one of the plan: %s", saved)
	}
	args[slices.Index(args, "--out=set")] = "--out=by-hand"
	t.Chdir(c.folder)
	if got := run(args...); got.code != 0 {
		t.Fatalf("qadg %v ended with %d: %s", args, got.code, got.log)
	}
	for _, file := range []string{"customer.csv", "expectation-manifest.feature"} {
		theirs, err := os.ReadFile(filepath.Join(c.folder, "set", file))
		if err != nil {
			t.Fatal(err)
		}
		if ours, err := os.ReadFile(filepath.Join(c.folder, "by-hand", file)); err != nil || string(ours) != string(theirs) {
			t.Errorf("%s of the terminal is not the one of the assistant: %v", file, err)
		}
	}
}

// TestWhatIsMadeNamesNoFolderOfThePerson opens a folder inside the home folder,
// where the name of the account stands in every full path, and looks for it in
// all that comes back and in all that is written.
func TestWhatIsMadeNamesNoFolderOfThePerson(t *testing.T) {
	c := startMCP(t, true, true)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	folder := filepath.Join(home, "data")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	c.open(true, true, folder)
	var rows strings.Builder
	rows.WriteString("id,nip,born\n")
	for i := range 40 {
		fmt.Fprintf(&rows, "%d,5260250274,2001-02-%02d\n", i, i%28+1)
	}
	if err := os.WriteFile(filepath.Join(folder, "records.csv"), []byte(rows.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	var said []string
	keep := func(text string) string { said = append(said, text); return text }
	keep(c.must("get_status", nil))
	plan := planOf(t, keep(c.must("plan_dataset", map[string]any{"recipe": mcpRecipe, "folder": "~/data/set"})))
	keep(c.must("make_files", map[string]any{"plan": plan}))
	keep(c.refusal("make_files", map[string]any{"plan": plan}))
	keep(c.must("save_recipe", map[string]any{"plan": plan, "path": "shop.yaml"}))
	plan = planOf(t, keep(c.must("plan_damage", map[string]any{"file": filepath.Join(folder, "records.csv"), "folder": "damaged",
		"layers": []string{"L2"}, "rows": "50%"})))
	keep(c.must("make_files", map[string]any{"plan": plan}))
	keep(c.must("read_manifest", map[string]any{"path": "damaged/expectation-manifest.json"}))
	keep(c.refusal("read_manifest", map[string]any{"path": "damaged/none.json"}))
	keep(c.refusal("read_manifest", map[string]any{"path": filepath.Join(c.outside, "x.json")}))
	keep(treeOf(t, folder))
	for _, written := range []string{home, filepath.ToSlash(home), strings.ReplaceAll(home, `\`, `\\`)} {
		for _, text := range said {
			if at := strings.Index(text, written); at >= 0 {
				t.Errorf("the home folder of the person is in: %.300s", text[max(0, at-100):])
			}
		}
	}
	if !strings.Contains(said[0], "~") {
		t.Errorf("the open folder is not named at all, so this test proves nothing: %s", said[0])
	}
}

// manifestPage is one page of the manifest in the folder set: its damaged values
// and the line it begins with.
func manifestPage(c *mcpClient, number int, more map[string]any) (entries []map[string]any, head string) {
	c.t.Helper()
	arguments := map[string]any{"path": "set/expectation-manifest.json", "page": number}
	maps.Copy(arguments, more)
	text := c.must("read_manifest", arguments)
	if len(text) > longestMCPAnswer*3/2 {
		c.t.Errorf("a page weighs %d bytes", len(text))
	}
	head, _, _ = strings.Cut(text, "\n")
	for line := range strings.Lines(text) {
		var entry map[string]any
		if strings.HasPrefix(line, "{") && json.Unmarshal([]byte(line), &entry) == nil {
			entries = append(entries, entry)
		}
	}
	return entries, head
}

// meetOnce notes the damaged values of one page. Each of them is whole, and none
// was on a page before.
func meetOnce(t *testing.T, seen map[string]bool, entries []map[string]any) {
	t.Helper()
	for _, entry := range entries {
		id := fmt.Sprint(entry["id"])
		if seen[id] || entry["expectation"] == nil || entry["value_after"] == nil {
			t.Errorf("met twice, or an entry with something missing: %v", entry)
		}
		seen[id] = true
	}
}

// TestALongManifestIsReadAPageAtATime reads a run with more damage than one
// answer holds and has to meet every damaged value once.
func TestALongManifestIsReadAPageAtATime(t *testing.T) {
	c := startMCP(t, true, true)
	recipe := strings.NewReplacer("count: 40", "count: 500", "25%", "24%").Replace(mcpRecipe)
	plan := planOf(t, c.must("plan_dataset", map[string]any{"recipe": recipe, "folder": "set"}))
	c.must("make_files", map[string]any{"plan": plan})
	seen := map[string]bool{}
	for number := 1; number <= 3; number++ {
		entries, head := manifestPage(c, number, nil)
		if !strings.Contains(head, "120 of 500 rows are damaged") || !strings.Contains(head, fmt.Sprintf("page %d of 3", number)) {
			t.Errorf("the page begins with %q", head)
		}
		meetOnce(t, seen, entries)
	}
	if len(seen) != 120 {
		t.Errorf("the pages hold %d damaged values of 120", len(seen))
	}
	if entries, head := manifestPage(c, 4, nil); len(entries) != 0 || !strings.Contains(head, "page 4 of 3") {
		t.Errorf("the page after the last one holds %d entries: %s", len(entries), head)
	}
	if entries, _ := manifestPage(c, 1, map[string]any{"table": "none"}); len(entries) != 0 {
		t.Errorf("a table that is not there has %d damaged values", len(entries))
	}
	for _, expect := range catalog.Expectations() {
		entries, _ := manifestPage(c, 1, map[string]any{"expect": string(expect)})
		if slices.ContainsFunc(entries, func(entry map[string]any) bool { return entry["expectation"] != string(expect) }) {
			t.Errorf("asked for %s and got %v", expect, entries)
		}
	}
}

// TestWhatIsHiddenInAFileReachesAModelInTheOpen damages a file whose values
// carry characters no screen shows. A person reading it sees nothing, and a
// model given them as they are would read a sentence.
func TestWhatIsHiddenInAFileReachesAModelInTheOpen(t *testing.T) {
	c := startMCP(t, true, true)
	const hidden = "\u202e\u200b\U000E0049\U000E0067"
	if err := os.WriteFile(filepath.Join(c.folder, "records.csv"), []byte("id"+hidden+",name\n1,ann"+hidden+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{
		c.must("plan_damage", map[string]any{"file": "records.csv", "folder": "out", "layers": []string{"L2"}}),
		c.must("check_values", map[string]any{"values": []string{"ann" + hidden}}),
		c.refusal("describe", map[string]any{"name": "x" + hidden}),
		c.refusal("read_manifest", map[string]any{"path": "x" + hidden + ".json"}),
	} {
		if strings.ContainsAny(text, hidden) {
			t.Errorf("a hidden character reaches the model as it is: %+q", text)
		}
	}
}

// TestAskingForWhatIsNotThereSaysWhatIs reads the refusals a model puts its next
// call right with.
func TestAskingForWhatIsNotThereSaysWhatIs(t *testing.T) {
	c := startMCP(t, true, true)
	preview := planOf(t, c.must("plan_dataset", map[string]any{"recipe": mcpRecipe}))
	if err := os.WriteFile(filepath.Join(c.folder, "r.csv"), []byte("id,a\n1,2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	damage := func(more map[string]any) map[string]any {
		arguments := map[string]any{"file": "r.csv", "folder": "out", "layers": []string{"L2"}}
		for name, value := range more {
			arguments[name] = value
		}
		return arguments
	}
	for _, try := range []struct {
		tool      string
		arguments map[string]any
		says      string
	}{
		{"list_catalog", nil, "what is missing"},
		{"list_catalog", map[string]any{"what": "colours"}, "takes one of: values, damage, recipe, examples"},
		{"get_status", map[string]any{"all": true}, "has no field \"all\""},
		{"quick_values", map[string]any{"kind": "pesel", "count": 201}, "from 1 to 200"},
		{"quick_values", map[string]any{"kind": "pesel", "count": 0}, "from 1 to 200"},
		{"quick_values", map[string]any{"kind": "pesel", "settings": map[string]any{"colour": "red"}}, "There is no setting"},
		{"quick_values", map[string]any{"kind": "card", "settings": map[string]any{"brand": ""}}, "brand"},
		{"quick_values", map[string]any{"kind": "--help"}, "no generator"},
		{"check_values", map[string]any{"values": []string{"-"}}, "not a value to check"},
		{"check_values", map[string]any{"values": []string{}}, "value"},
		{"draft_recipe", nil, "Give either openapi"},
		{"draft_recipe", map[string]any{"openapi": "a", "path": "b"}, "Give either openapi"},
		{"plan_dataset", nil, "Give either recipe"},
		{"plan_dataset", map[string]any{"recipe": mcpRecipe, "requests": "curl"}, "needs a folder"},
		{"plan_dataset", map[string]any{"recipe": "a: ["}, "recipe"},
		{"plan_dataset", map[string]any{"path": "none.yaml"}, "There is no file at"},
		{"plan_dataset", map[string]any{"path": "."}, "is a folder"},
		{"plan_damage", damage(map[string]any{"exclude_fields": []string{"a,b"}}), "has a comma in it"},
		{"plan_damage", damage(map[string]any{"layers": []string{"L2,L3"}}), "has a comma in it"},
		{"plan_damage", damage(map[string]any{"layers": []string{"L9"}}), "L9"},
		{"plan_damage", damage(map[string]any{"layers": []string{}}), "layer"},
		{"plan_damage", damage(map[string]any{"rows": "many"}), "rows"},
		{"make_files", map[string]any{"plan": "p99"}, "There is no plan"},
		{"make_files", map[string]any{"plan": preview}, "was a check and a preview"},
	} {
		if text := c.refusal(try.tool, try.arguments); !strings.Contains(text, try.says) {
			t.Errorf("%s %v: the refusal is %q and has to say %q", try.tool, try.arguments, text, try.says)
		}
	}
	// A value the shell would read as a flag is a value here.
	if text := c.must("check_values", map[string]any{"values": []any{"--kind=pesel", 44051401359, true}}); !strings.Contains(text, "--kind=pesel") {
		t.Errorf("a value beginning with dashes was not checked: %s", text)
	}
}

// TestAFileChangedAfterItsPlanIsNotDamaged changes the file between the plan the
// person saw and the call that carries it out.
func TestAFileChangedAfterItsPlanIsNotDamaged(t *testing.T) {
	c := startMCP(t, true, true)
	file := filepath.Join(c.folder, "-records.csv")
	write := func(rows int) {
		if err := os.WriteFile(file, []byte("id,born\n"+strings.Repeat("1,2001-02-03\n", rows)), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(30)
	arguments := map[string]any{"file": "-records.csv", "folder": "out", "layers": []string{"L2"}, "rows": "50%"}
	plan := planOf(t, c.must("plan_damage", arguments))
	write(31)
	if text := c.refusal("make_files", map[string]any{"plan": plan}); !strings.Contains(text, "has changed since") {
		t.Errorf("refused for another reason: %s", text)
	}
	made := c.must("make_files", map[string]any{"plan": planOf(t, c.must("plan_damage", arguments))})
	if !strings.Contains(made, "-records.corrupted.csv (") {
		t.Errorf("the damaged copy is not named: %s", made)
	}
	if text := c.refusal("save_recipe", map[string]any{"plan": "p2", "path": "r.yaml"}); !strings.Contains(text, "qadg corrupt ./-records.csv") {
		t.Errorf("a plan without a recipe does not give its command: %s", text)
	}
}

// TestTakingThePermissionBackStopsWhatIsRunning takes it back while one call
// works and another waits for its turn.
func TestTakingThePermissionBackStopsWhatIsRunning(t *testing.T) {
	c := startMCP(t, true, true)
	recipe := strings.NewReplacer("count: 40", "count: 3000000", "policy:\n  layers: [L2]\n  rows: 25%\n", "").Replace(mcpRecipe)
	plan := planOf(t, c.must("plan_dataset", map[string]any{"recipe": recipe, "folder": "set"}))
	first := c.send("tools/call", map[string]any{"name": "make_files", "arguments": map[string]any{"plan": plan}})
	for deadline := time.Now().Add(20 * time.Second); treeOf(t, c.folder) == ".\n"; time.Sleep(10 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the first call never began to write")
		}
	}
	second := c.send("tools/call", map[string]any{"name": "quick_values", "arguments": map[string]any{"kind": "pesel"}})
	time.Sleep(200 * time.Millisecond)
	began := time.Now()
	c.allow(false, false)
	for range 2 {
		m := c.next()
		id, _ := m["id"].(float64)
		text, refused := answerOf(m["result"].(map[string]any))
		if !refused || int(id) != first && int(id) != second || !strings.Contains(text, "took the permission back") {
			t.Errorf("the answer after the permission was taken back: refused %v, %s", refused, text)
		}
	}
	if took := time.Since(began); took > 20*time.Second {
		t.Errorf("it took %v to stop", took)
	}
	if left := treeOf(t, filepath.Join(c.folder)); left != ".\n" {
		t.Errorf("the stopped run left something: %.300s", left)
	}
}

// TestTheTerminalSaysWhatAnAssistantMayDo walks the commands a person gives the
// permission with.
func TestTheTerminalSaysWhatAnAssistantMayDo(t *testing.T) {
	root := t.TempDir()
	store := ownHome(t, filepath.Join(root, "home"))
	folder := filepath.Join(root, "test data")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, step := range []struct {
		args []string
		code int
		says string
		want assistants.Settings
	}{
		{[]string{"status"}, 0, "not allowed to use qadg", assistants.Settings{}},
		{[]string{"allow", "read"}, 0, "No folder is open", assistants.Settings{Read: true}},
		{[]string{"allow", "act", "--folder", filepath.Join(folder, "none")}, 2, "there is no folder", assistants.Settings{Read: true}},
		{[]string{"allow", "act", "--folder", folder}, 0, "They may make new files", assistants.Settings{Read: true, Act: true, Folders: []string{folder}}},
		{[]string{"allow", "read"}, 0, "They may make new files", assistants.Settings{Read: true, Act: true, Folders: []string{folder}}},
		{[]string{"deny", "--folder", root}, 2, "is not open to assistants", assistants.Settings{Read: true, Act: true, Folders: []string{folder}}},
		{[]string{"deny", "act"}, 0, "They may not make files", assistants.Settings{Read: true, Folders: []string{folder}}},
		{[]string{"deny", "--folder", folder}, 0, "No folder is open", assistants.Settings{Read: true}},
		{[]string{"deny"}, 0, "not allowed to use qadg", assistants.Settings{}},
		{[]string{"deny", "--folder", folder}, 2, "no folder is open now", assistants.Settings{}},
		{[]string{"status", "--folder", folder}, 2, "--folder", assistants.Settings{}},
		{[]string{"allow"}, 2, "allow read, allow act", assistants.Settings{}},
		{[]string{"allow", "everything"}, 2, "mcp does not take", assistants.Settings{}},
		{[]string{"config"}, 2, "claude-code", assistants.Settings{}},
		{[]string{"config", "nosuchapp"}, 2, "claude-code", assistants.Settings{}},
		{[]string{"config", "claude-code", "--json"}, 2, "--json", assistants.Settings{}},
		{nil, 2, "in a terminal it would only wait", assistants.Settings{}},
	} {
		got := run(append([]string{commandMCP}, step.args...)...)
		if got.code != step.code || !strings.Contains(got.data+got.log, step.says) {
			t.Errorf("mcp %v ended with %d and said %q, want %d and %q", step.args, got.code, got.data+got.log, step.code, step.says)
		}
		if set, err := store.Load(); err != nil || set.Read != step.want.Read || set.Act != step.want.Act || !slices.Equal(set.Folders, step.want.Folders) {
			t.Errorf("after mcp %v the permission is %+v (%v), want %+v", step.args, set, err, step.want)
		}
	}
	var status mcpAllowed
	got := run(commandMCP, "allow", "read", "--folder", folder, "--json")
	if err := json.Unmarshal([]byte(got.data), &status); err != nil || !status.Read || status.Act || !slices.Equal(status.Folders, []string{folder}) || status.File != store.Path() {
		t.Errorf("the permission as JSON is %q (%v)", got.data, err)
	}
	setup := invoke(Environment{Program: filepath.Join(root, "qadg")}, commandMCP, "config", "claude-code")
	if setup.code != 0 || !strings.Contains(setup.data, "claude mcp add") || strings.Contains(setup.data, "Run this command") || setup.log == "" {
		t.Errorf("the text for an app is %q and the log %q", setup.data, setup.log)
	}
	// A damaged file allows nothing, says so, and is put right by the next deny
	// or allow.
	writePermission(t, store, "{")
	if got := run(commandMCP, "status"); got.code == 0 || !strings.Contains(got.log, "allowed nothing") {
		t.Errorf("with a damaged file status ended with %d: %s", got.code, got.log)
	}
	if got := run(commandMCP, "deny"); got.code != 0 {
		t.Errorf("a damaged file cannot be put right: %s", got.log)
	}
}

// TestAPlanSaysWhatWouldStopIt plans what make_files would refuse, or what a
// person would have to mend in several rounds.
func TestAPlanSaysWhatWouldStopIt(t *testing.T) {
	c := startMCP(t, true, true)
	broken := "version: \"0.1\"\nentities:\n  a:\n    count: 3\n    fields:\n      id: { generator: uid }\n      n: { generator: nipp }\n"
	for _, arguments := range []map[string]any{{"recipe": broken}, {"recipe": broken, "folder": "set"}} {
		if said := c.refusal("plan_dataset", arguments); !strings.Contains(said, `"uid"`) || !strings.Contains(said, `"nipp"`) {
			t.Errorf("not every problem is named: %s", said)
		}
	}
	documentIn(t, c.folder, "taken", []byte("x"))
	documentIn(t, c.folder, "records.csv", []byte("id,name\n1,Ann\n"))
	for tool, arguments := range map[string]map[string]any{
		"plan_dataset": {"recipe": mcpRecipe, "folder": "taken"},
		"plan_damage":  {"file": "records.csv", "layers": []string{"L2"}, "folder": "taken"},
	} {
		if said := c.refusal(tool, arguments); !strings.Contains(said, "is a file, and folder takes a folder") {
			t.Errorf("%s into a file: %s", tool, said)
		}
		arguments["folder"] = "new"
		if said := c.must(tool, arguments); strings.Contains(said, "is not empty") {
			t.Errorf("%s into a new folder: %s", tool, said)
		}
		arguments["folder"] = "."
		if said := c.must(tool, arguments); !strings.Contains(said, "is not empty") {
			t.Errorf("%s into a folder in use: %s", tool, said)
		}
	}
}
