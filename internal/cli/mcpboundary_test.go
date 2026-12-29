package cli

import (
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/mcp"
)

const insideOnly = "Assistants work only inside"

// mcpPathCalls is every way an assistant can hand the server a path: the name of
// the field, and a call with that path in it. The path is the only thing wrong
// with any of them.
func mcpPathCalls(plan string) map[string]func(path string) (tool string, arguments map[string]any) {
	const manifest, records = "set/expectation-manifest.json", "records.csv"
	return map[string]func(string) (string, map[string]any){
		"draft_recipe.path": func(p string) (string, map[string]any) { return "draft_recipe", map[string]any{"path": p} },
		"plan_dataset.path": func(p string) (string, map[string]any) { return "plan_dataset", map[string]any{"path": p} },
		"plan_dataset.folder": func(p string) (string, map[string]any) {
			return "plan_dataset", map[string]any{"recipe": mcpRecipe, "folder": p}
		},
		"plan_damage.file": func(p string) (string, map[string]any) {
			return "plan_damage", map[string]any{"file": p, "folder": "damaged", "layers": []string{"L2"}}
		},
		"plan_damage.folder": func(p string) (string, map[string]any) {
			return "plan_damage", map[string]any{"file": records, "folder": p, "layers": []string{"L2"}}
		},
		"read_manifest.path": func(p string) (string, map[string]any) { return "read_manifest", map[string]any{"path": p} },
		"verify_results.manifest": func(p string) (string, map[string]any) {
			return "verify_results", map[string]any{"manifest": p, "response": records}
		},
		"verify_results.response": func(p string) (string, map[string]any) {
			return "verify_results", map[string]any{"manifest": manifest, "response": p}
		},
		"save_recipe.path": func(p string) (string, map[string]any) {
			return "save_recipe", map[string]any{"plan": plan, "path": p}
		},
	}
}

// waysOut is every way out of a folder that a path can take.
func waysOut(t *testing.T, c *mcpClient, secret string) map[string]string {
	t.Helper()
	linkFolder(t, filepath.Join(c.folder, "link"), c.outside)
	ways := map[string]string{
		"climbing":                 "../private/secret.yaml",
		"climbing in between":      "set/../../private/secret.yaml",
		"climbing the other way":   `..\private\secret.yaml`,
		"a full path":              secret,
		"another computer":         `\\127.0.0.1\share\secret.yaml`,
		"another computer too":     "//127.0.0.1/share/secret.yaml",
		"a device path":            `\\.\pipe\secret.yaml`,
		"a long path":              `\\?\` + secret,
		"a drive":                  "C:secret.yaml",
		"the home folder":          "~/secret.yaml",
		"a link inside the folder": "link/secret.yaml",
		"a character no path has":  "set/\x00secret.yaml",
	}
	if runtime.GOOS == "windows" {
		ways["a device"] = "NUL"
		ways["a device in a folder"] = "set/nul"
	} else {
		// Elsewhere a colon is a letter of a name, so this is a file in the open
		// folder.
		delete(ways, "a drive")
	}
	return ways
}

// TestAnAssistantStaysInsideTheFoldersThePersonOpened is the promise the whole
// server stands on. A path comes from a model, and the model may have read it in
// a page or a file somebody wrote for it, so every field that takes one is
// handed every way out of the folder there is.
func TestAnAssistantStaysInsideTheFoldersThePersonOpened(t *testing.T) {
	c := startMCP(t, true, true)
	c.makeSet("set")
	secret := filepath.Join(c.outside, "secret.yaml")
	for _, file := range []string{secret, filepath.Join(c.folder, "records.csv")} {
		if err := os.WriteFile(file, []byte("id,born\n1,2001-02-03\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	ways := waysOut(t, c, secret)
	calls := mcpPathCalls(planOf(t, c.must("plan_dataset", map[string]any{"recipe": mcpRecipe})))

	// The canary: the same calls with a path inside get past the boundary, or
	// every refusal below could be about something else.
	for field, call := range calls {
		name, arguments := call("set/inside.yaml")
		if text, _ := c.call(name, arguments); strings.Contains(text, insideOnly) {
			t.Errorf("%s: a path inside the open folder was refused as one outside it: %s", field, text)
		}
	}

	private, open := treeOf(t, c.outside), treeOf(t, c.folder)
	for field, call := range calls {
		for way, path := range ways {
			name, arguments := call(path)
			if text := c.refusal(name, arguments); !strings.Contains(text, insideOnly) {
				t.Errorf("%s, %s: refused for another reason, so the boundary was not what stopped it: %s", field, way, text)
			}
		}
	}
	if treeOf(t, c.outside) != private {
		t.Error("something changed in the folder that was never opened")
	}
	if treeOf(t, c.folder) != open {
		t.Error("something changed in the open folder although every call was refused")
	}
}

// TestEveryPathAnAssistantCanGiveIsTriedAtTheBoundary holds the list above
// against the server: a field that takes a path and is not on it would be one
// nobody tries to get out through.
func TestEveryPathAnAssistantCanGiveIsTriedAtTheBoundary(t *testing.T) {
	// A field that speaks of a file and takes no path.
	noPath := []string{"plan_dataset.manifest", "plan_damage.manifest", "plan_dataset.url", "plan_damage.url",
		"plan_dataset.send_original", "plan_damage.send_original", "plan_damage.seed", "plan_damage.layers",
		"draft_recipe.openapi", "draft_recipe.operation", "plan_dataset.recipe"}
	c := startMCP(t, true, true)
	tried := mcpPathCalls("p1")
	seen := 0
	for tool, entry := range c.tools() {
		for field, about := range entry["inputSchema"].(map[string]any)["properties"].(map[string]any) {
			says := about.(map[string]any)["description"].(string)
			at := tool + "." + field
			if !slices.ContainsFunc([]string{"path", "folder", "file", "manifest"}, func(word string) bool { return strings.Contains(says, word) }) {
				continue
			}
			if seen++; tried[at] == nil && !slices.Contains(noPath, at) {
				t.Errorf("%s speaks of a place on the disk and no attack goes through it. Add it to mcpPathCalls: %s", at, says)
			}
		}
	}
	if seen < len(tried) {
		t.Errorf("%d fields speak of a place on the disk and %d are tried, so this test no longer reads the fields", seen, len(tried))
	}
}

// tools is what the server says of each tool, by its name.
func (c *mcpClient) tools() map[string]map[string]any {
	c.t.Helper()
	listed, bad := c.ask("tools/list", nil)
	if bad != nil {
		c.t.Fatal(bad)
	}
	out := map[string]map[string]any{}
	for _, it := range listed["tools"].([]any) {
		entry := it.(map[string]any)
		out[entry["name"].(string)] = entry
	}
	return out
}

// TestARecipeCannotWriteOutsideTheFolderOfItsPlan puts the ways out into the text
// of a recipe, where the server does not look at them: the folder the recipe
// names, and the name of a table, which becomes the name of a file.
func TestARecipeCannotWriteOutsideTheFolderOfItsPlan(t *testing.T) {
	c := startMCP(t, true, true)
	private := treeOf(t, c.outside)
	outside := filepath.ToSlash(c.outside)
	for what, recipe := range map[string]string{
		"the folder of the recipe":    strings.ReplaceAll(mcpRecipe, "somewhere-else", outside),
		"a folder climbing out":       strings.ReplaceAll(mcpRecipe, "somewhere-else", "../private"),
		"a table climbing out":        strings.ReplaceAll(mcpRecipe, "customer:", `"../private/customer":`),
		"a table climbing the other":  strings.ReplaceAll(mcpRecipe, "customer:", `"..\\private\\customer":`),
		"a table with a full path":    strings.ReplaceAll(mcpRecipe, "customer:", `"`+outside+`/customer":`),
		"a table in another folder":   strings.ReplaceAll(mcpRecipe, "customer:", `"set/customer":`),
		"a table named like a device": strings.ReplaceAll(mcpRecipe, "customer:", `"nul":`),
	} {
		text, refused := c.call("plan_dataset", map[string]any{"recipe": recipe, "folder": "set"})
		if !refused {
			text, refused = c.call("make_files", map[string]any{"plan": planOf(t, text)})
		}
		t.Logf("%s: refused %v: %.160s", what, refused, text)
		if err := os.RemoveAll(filepath.Join(c.folder, "set")); err != nil {
			t.Fatal(err)
		}
		if left := treeOf(t, c.folder); left != ".\n" {
			t.Errorf("%s: something was written beside the folder of the plan: %s", what, left)
		}
	}
	if treeOf(t, c.outside) != private {
		t.Error("something was written into the folder that was never opened")
	}
}

// toolsThatWrite says of every tool whether it writes, as an app is told.
func toolsThatWrite(c *mcpClient) map[string]bool {
	c.t.Helper()
	writes := map[string]bool{}
	for name, entry := range c.tools() {
		writes[name] = entry["annotations"].(map[string]any)["readOnlyHint"] != true
	}
	if !writes["make_files"] || !writes["save_recipe"] || writes["plan_dataset"] {
		c.t.Errorf("which tools write is said wrongly: %v", writes)
	}
	return writes
}

// refusesEvery makes every call with nothing allowed, and each refusal has to say
// how the person allows it.
func refusesEvery(c *mcpClient, state string, calls map[string]map[string]any) {
	c.t.Helper()
	for name, arguments := range calls {
		if text := c.refusal(name, arguments); !strings.Contains(text, "qadg mcp allow read") {
			c.t.Errorf("%s, %s: the refusal does not say how to allow it: %s", state, name, text)
		}
	}
}

// TestNothingWorksUntilThePersonAllowsIt walks every tool the server has at each
// position of the switches.
func TestNothingWorksUntilThePersonAllowsIt(t *testing.T) {
	c := startMCP(t, true, true)
	c.makeSet("set")
	plan := planOf(t, c.must("plan_dataset", map[string]any{"recipe": mcpRecipe, "folder": "made"}))
	calls := map[string]map[string]any{
		"get_status":     {},
		"list_catalog":   {"what": "values"},
		"describe":       {"name": "card"},
		"quick_values":   {"kind": "pesel"},
		"check_values":   {"values": []string{"44051401359"}},
		"draft_recipe":   {"openapi": mcpOpenAPI},
		"plan_dataset":   {"recipe": mcpRecipe},
		"plan_damage":    {"file": "set/customer.csv", "folder": "damaged", "layers": []string{"L2"}},
		"read_manifest":  {"path": "set/expectation-manifest.json"},
		"verify_results": {"manifest": "set/expectation-manifest.json", "response": "set/expectation-manifest.json"},
		"make_files":     {"plan": plan},
		"save_recipe":    {"plan": plan, "path": "r.yaml"},
	}
	writes := toolsThatWrite(c)
	if tried := slices.Sorted(maps.Keys(calls)); !slices.Equal(tried, slices.Sorted(maps.Keys(writes))) {
		t.Errorf("this test tries %v and the server has %v", tried, writes)
	}
	before := treeOf(t, c.folder)

	c.allow(true, false)
	for name, arguments := range calls {
		text, refused := c.call(name, arguments)
		// The response there is no record of an application, so that one is
		// refused for its own reason.
		if off := refused && strings.Contains(text, "qadg mcp allow act"); off != writes[name] || refused && !off && name != "verify_results" {
			t.Errorf("with reading alone allowed, %s (writes: %v) was refused: %v - %.200s", name, writes[name], refused, text)
		}
	}
	for state, off := range map[string]func(){
		"both switches off": func() { c.allow(false, false) },
		"act without read":  func() { writePermission(t, c.store, `{"schema":1,"read":false,"act":true,"folders":[]}`) },
		"no file":           func() { _ = os.Remove(c.store.Path()) },
		"a damaged file":    func() { writePermission(t, c.store, `{"schema":1,"read":true,"act":true,"folders":[]`) },
	} {
		off()
		refusesEvery(c, state, calls)
	}
	if treeOf(t, c.folder) != before {
		t.Error("a file changed while writing was not allowed")
	}

	// The canary: the same calls work once both are on, or the refusals above
	// would prove nothing about the switches.
	c.allow(true, true)
	for name, arguments := range calls {
		if name != "verify_results" {
			c.must(name, arguments)
		}
	}
}

func writePermission(t *testing.T, store assistants.Store, content string) {
	t.Helper()
	if err := os.WriteFile(store.Path(), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

const mcpOpenAPI = `{"openapi":"3.1.0","info":{"title":"Shop","version":"1"},"paths":{"/customers":{"post":{"operationId":"add",` +
	`"requestBody":{"content":{"application/json":{"schema":{"type":"object","required":["email"],"properties":{` +
	`"email":{"type":"string","format":"email"},"age":{"type":"integer","minimum":18,"maximum":99}}}}}},"responses":{"201":{"description":"ok"}}}}}}`

// TestAnAssistantNeverWritesOverAFile asks for files where files already are.
func TestAnAssistantNeverWritesOverAFile(t *testing.T) {
	c := startMCP(t, true, true)
	c.makeSet("set")
	twice := c.must("plan_dataset", map[string]any{"recipe": mcpRecipe, "folder": "set"})
	if !strings.Contains(twice, "customer.csv") {
		t.Errorf("a plan for a folder that is taken does not name the file in the way: %s", twice)
	}
	if err := os.WriteFile(filepath.Join(c.folder, "mine.yaml"), []byte("mine"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := treeOf(t, c.folder)
	plan := planOf(t, twice)
	c.refusal("make_files", map[string]any{"plan": plan})
	c.refusal("save_recipe", map[string]any{"plan": plan, "path": "mine.yaml"})
	c.refusal("save_recipe", map[string]any{"plan": plan, "path": "set"})
	c.refusal("save_recipe", map[string]any{"plan": plan, "path": "run.cmd"})
	if treeOf(t, c.folder) != before {
		t.Error("a file was written over or added")
	}
	// The canary: the same plan is made where nothing stands in the way.
	c.makeSet("other")
}

// TestAFolderClosedStopsAPlanMadeBefore takes the folder of a plan back before
// the plan is carried out.
func TestAFolderClosedStopsAPlanMadeBefore(t *testing.T) {
	c := startMCP(t, true, true)
	plan := planOf(t, c.must("plan_dataset", map[string]any{"recipe": mcpRecipe, "folder": "set"}))
	c.open(true, true, c.outside)
	if text := c.refusal("make_files", map[string]any{"plan": plan}); !strings.Contains(text, insideOnly) {
		t.Errorf("refused for another reason: %s", text)
	}
	c.open(true, true)
	if text := c.refusal("make_files", map[string]any{"plan": plan}); !strings.Contains(text, "No folder is open") {
		t.Errorf("refused for another reason: %s", text)
	}
	if left := treeOf(t, c.folder) + treeOf(t, c.outside); left != ".\n.\n" {
		t.Errorf("something was written: %s", left)
	}
	c.allow(true, true)
	c.must("make_files", map[string]any{"plan": plan})
}

// TestAnAssistantCannotRunTheCommandThatAllowsIt asks for it past every tool,
// the way a tool somebody adds one day might.
func TestAnAssistantCannotRunTheCommandThatAllowsIt(t *testing.T) {
	ran := ""
	out := &streams{again: func(env Environment) int { ran = env.Args[0]; return int(codeOK) }}
	run := func(verb string) mcp.Ending {
		ran = ""
		return out.runFor(mcp.Command{Verb: verb, Rest: []string{mcpAllow, mcpAct}}, nil, io.Discard, io.Discard)
	}
	if ending := run(commandQuick); ending != mcp.Done || ran != commandQuick {
		t.Fatalf("an ordinary command ended with %v and ran %q, so this measures nothing", ending, ran)
	}
	if ending := run(commandMCP); ending != mcp.Refused || ran != "" {
		t.Errorf("the command that allows assistants ended with %v and ran %q", ending, ran)
	}
}
