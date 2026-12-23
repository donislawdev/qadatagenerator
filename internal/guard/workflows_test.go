package guard

import (
	"fmt"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
)

// # What this defends (DEC-385)
//
// Five habits of a workflow that nothing asks for. Each one left out changes
// nothing that anybody sees, until the day it matters:
//
//   - A checkout leaves the token of the job in .git/config for a later step to
//     push with. Nothing here pushes, and the steps after it run the code of a
//     pull request, which can read that file.
//   - A job with no limit of its own is stopped after six hours.
//   - A workflow that does not say what its token may do gets what the settings
//     of the repository give, which no commit records.
//   - A test of the whole tree with no -timeout is stopped by Go after ten
//     minutes in one package, with a page of goroutines that names whichever
//     test happened to be running.
//   - A job that installs Go by itself shares one copy of what was compiled with
//     every other job on its system, and the first to finish writes it. It is
//     green either way, and four minutes slower on Windows when the copy is of
//     no use to it (DEC-399).
//
// Adapted on 2026-12-22 from the workflow guards of Testing Files Generator, a
// project of the same owner under the same licence.
func TestEveryWorkflowKeepsItsHabits(t *testing.T) {
	root := rootOrFail(t)
	workflows, actions := workflowFiles(t, root), ownActions(t, root)

	ci := workflows[ciWorkflow]
	for _, fault := range []struct{ old, replacement, want string }{
		{"          persist-credentials: false\n", "          fetch-depth: 1\n", "job test checks out and keeps the token"},
		{"          persist-credentials: false\n", "          persist-credentials: true\n", "job test checks out and keeps the token"},
		{"    timeout-minutes: 40\n", "", "job test has no timeout-minutes"},
		{"\npermissions:\n  contents: read\n", "\n", "does not say what its token may do"},
		{"\npermissions:\n  contents: read\n", "\npermissions:\n  contents: write\n", "gives every job contents: write"},
		{"\npermissions:\n  contents: read\n", "\npermissions: write-all\n", "gives every job write-all"},
		{"go test -count=1 -timeout 20m ", "go test -count=1 ", "job coverage tests the whole tree without -timeout"},
		{"      - uses: actions/checkout@", "      - {}\n      # moved\n      - 'uses': actions/checkout@", "the two readings of its checkouts disagree"},
		{"      - uses: ./.github/actions/set-up-go\n", "      - uses: actions/setup-go@v7\n", "job lint installs Go by itself"},
	} {
		requireFinding(t, checkHabits(ciWorkflow, planted(t, ciWorkflow, ci, fault.old, fault.replacement)), fault.want)
	}
	requireFinding(t, checkHabits(ciWorkflow, "jobs: ["), "cannot be read")
	requireFinding(t, checkHabits(ciWorkflow, "permissions: {}\n"), "has no job")
	for _, fault := range []struct{ rel, old, replacement, want string }{
		{testAction, "go test -count=1 -timeout 20m ./...", "go test -count=1 ./...", "tests the whole tree without -timeout"},
		{testAction, "uses: ./.github/actions/set-up-go\n", "uses: actions/setup-go@v7\n", "installs Go by itself"},
		{goAction, "        cache: false\n", "", "keeps the copy every job of a system shares"},
		{goAction, "github.ref == 'refs/heads/main'", "github.ref != ''", "keeps a copy of a run that is not on main"},
		{goAction, "uses: actions/cache/restore@", "uses: actions/cache@", "keeps a copy of a run that is not on main"},
		{goAction, "${{ env.KEPT_COMPILED }}", "${{ steps.go.outputs.GOCACHE }}", "saves nothing"},
	} {
		broken := planted(t, fault.rel, actions[fault.rel], fault.old, fault.replacement)
		requireFinding(t, checkActionHabits(fault.rel, broken), fault.want)
	}
	requireFinding(t, checkActionHabits(testAction, "runs: ["), "cannot be read")
	requireFinding(t, checkActionHabits(testAction, "runs: {}\n"), "has no step")

	var problems []string
	for _, rel := range slices.Sorted(maps.Keys(workflows)) {
		problems = append(problems, checkHabits(rel, workflows[rel])...)
	}
	for _, rel := range slices.Sorted(maps.Keys(actions)) {
		problems = append(problems, checkActionHabits(rel, actions[rel])...)
	}
	requireNone(t, problems, "the habits of a workflow")
}

// ownActions reads every action of this repository, by path from the root. A
// job runs their steps as its own, so what is asked of a workflow is asked of
// them too.
func ownActions(t *testing.T, root string) map[string]string {
	t.Helper()
	folders, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(actionsDir)))
	if err != nil {
		t.Fatalf("cannot list our own actions: %v", err)
	}
	out := map[string]string{}
	for _, folder := range folders {
		rel := actionsDir + "/" + folder.Name() + "/action.yml"
		out[rel] = readRepoFile(t, root, rel)
	}
	for _, needed := range []string{testAction, goAction} {
		if _, ok := out[needed]; !ok {
			t.Fatalf("the actions read do not include %s, so this proves nothing about it", needed)
		}
	}
	return out
}

// goAction is the one place that installs Go, and that keeps what was compiled.
const goAction = actionsDir + "/set-up-go/action.yml"

// installsGo says whether a step sets Go up with the action goAction wraps.
func installsGo(uses string) bool { return strings.HasPrefix(uses, "actions/setup-go@") }

// checkActionHabits asks an action of ours the habits of a workflow it can
// break. The token, the limit and the permissions belong to the job that uses
// it.
func checkActionHabits(rel, body string) []string {
	var action struct {
		Runs struct {
			Steps []struct {
				If   string         `yaml:"if"`
				Uses string         `yaml:"uses"`
				Run  string         `yaml:"run"`
				With map[string]any `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"runs"`
	}
	if err := yaml.Unmarshal([]byte(body), &action); err != nil {
		return []string{fmt.Sprintf("%s cannot be read: %v", rel, err)}
	}
	if len(action.Runs.Steps) == 0 {
		return []string{rel + ": has no step, so nothing was asked of it"}
	}
	var problems []string
	for _, step := range action.Runs.Steps {
		if untimedTest(step.Run) {
			problems = append(problems, rel+": tests the whole tree without -timeout")
		}
		if installsGo(step.Uses) && rel != goAction {
			problems = append(problems, rel+": installs Go by itself. Write uses: ./"+path.Dir(goAction))
		}
		if installsGo(step.Uses) && step.With["cache"] != false {
			problems = append(problems, rel+": keeps the copy every job of a system shares. Write cache: false")
		}
		// Reading a copy is a different action, actions/cache/restore.
		if strings.HasPrefix(step.Uses, "actions/cache@") {
			problems = append(problems, checkKeptCopy(rel, step.If, fmt.Sprint(step.With["path"]))...)
		}
	}
	return problems
}

// checkKeptCopy asks a step that saves a copy when it does and how it names the
// folders.
func checkKeptCopy(rel, condition, folders string) []string {
	var problems []string
	if !strings.Contains(condition, "github.ref == 'refs/heads/main'") {
		problems = append(problems, rel+": keeps a copy of a run that is not on main")
	}
	if strings.Contains(folders, "steps.") {
		problems = append(problems, rel+": saves nothing, because the outputs of a step are empty by the time it saves. Name the folders through env")
	}
	return problems
}

// untimedTest says whether a step tests the whole tree and leaves the limit to
// Go.
func untimedTest(run string) bool {
	for _, line := range strings.Split(continuedLine.ReplaceAllString(run, " "), "\n") {
		if strings.Contains(line, "go test ") && strings.Contains(line, "./...") && !strings.Contains(line, "-timeout ") {
			return true
		}
	}
	return false
}

// TestTheTestsRunOnEverySystemAndTheWebsiteWaitsForNoMac holds the split of the
// tests over two workflows (DEC-394). GitHub does not always have a Mac to give,
// and a run that waits for one never finishes. So the workflow the website waits
// for asks for no Mac, every system still runs the same steps, and the release
// asks both workflows by name, which the check of its fences holds.
func TestTheTestsRunOnEverySystemAndTheWebsiteWaitsForNoMac(t *testing.T) {
	workflows := workflowFiles(t, rootOrFail(t))
	for _, fault := range []struct{ rel, old, replacement, want string }{
		{ciWorkflow, "[ubuntu-latest, windows-latest]", "[ubuntu-latest, windows-latest, macos-latest]", "asks for a Mac, and the website waits for this workflow"},
		{ciWorkflow, "[ubuntu-latest, windows-latest]", "[ubuntu-latest]", "no workflow runs the tests on windows-latest"},
		{macWorkflow, "uses: ./.github/actions/test-the-tree", "run: go build ./...", "no workflow runs the tests on macos-latest"},
		{macWorkflow, "\n  pull_request:\n    branches: [main]\n", "\n", "does not run on both a push and a pull request"},
		{siteWorkflow, `workflows: ["ci"]`, `workflows: ["ci", "macos"]`, "does not wait for ci and nothing else"},
	} {
		broken := maps.Clone(workflows)
		broken[fault.rel] = planted(t, fault.rel, workflows[fault.rel], fault.old, fault.replacement)
		requireFinding(t, checkTestedSystems(broken), fault.want)
	}
	requireNone(t, checkTestedSystems(workflows), "the systems the tests run on")
}

func checkTestedSystems(workflows map[string]string) []string {
	var problems []string
	testers := map[string]string{ciWorkflow: "", macWorkflow: ""}
	for rel := range testers {
		// Without its comments, which name the other systems freely.
		body := commentLine.ReplaceAllString(workflows[rel], "")
		testers[rel] = jobBlocks(body)["test"]
		if !strings.Contains(body, "\n  push:\n") || !strings.Contains(body, "\n  pull_request:\n") {
			problems = append(problems, rel+": does not run on both a push and a pull request")
		}
		if rel == ciWorkflow && strings.Contains(body, "macos-") {
			problems = append(problems, rel+": asks for a Mac, and the website waits for this workflow")
		}
	}
	for _, system := range []string{"ubuntu-latest", "windows-latest", "macos-latest"} {
		tested := false
		for _, job := range testers {
			tested = tested || (strings.Contains(job, system) && strings.Contains(job, "uses: ./.github/actions/test-the-tree\n"))
		}
		if !tested {
			problems = append(problems, "no workflow runs the tests on "+system)
		}
	}
	if !strings.Contains(workflows[siteWorkflow], "    workflows: [\"ci\"]\n") {
		problems = append(problems, siteWorkflow+": does not wait for ci and nothing else")
	}
	sort.Strings(problems)
	return problems
}

var commentLine = regexp.MustCompile(`(?m)^\s*#.*$`)

// aWorkflow is what the habits are asked of.
type aWorkflow struct {
	Permissions any `yaml:"permissions"`
	Jobs        map[string]struct {
		Timeout any `yaml:"timeout-minutes"`
		Steps   []struct {
			Uses string         `yaml:"uses"`
			Run  string         `yaml:"run"`
			With map[string]any `yaml:"with"`
		} `yaml:"steps"`
	} `yaml:"jobs"`
}

func checkHabits(rel, body string) []string {
	var flow aWorkflow
	if err := yaml.Unmarshal([]byte(body), &flow); err != nil {
		return []string{fmt.Sprintf("%s cannot be read: %v", rel, err)}
	}
	var problems []string
	at := func(format string, args ...any) {
		problems = append(problems, rel+": "+fmt.Sprintf(format, args...))
	}
	if len(flow.Jobs) == 0 {
		at("has no job, so nothing was asked of it")
	}
	switch granted := flow.Permissions.(type) {
	case nil:
		at("does not say what its token may do. Write permissions: at the top, with contents: read")
	case string:
		if granted != "read-all" {
			at("gives every job %s. The job that writes asks for it itself", granted)
		}
	case map[string]any:
		for _, scope := range slices.Sorted(maps.Keys(granted)) {
			if granted[scope] == "write" {
				at("gives every job %s: write. The job that writes asks for it itself", scope)
			}
		}
	}

	checkouts := 0
	for _, name := range slices.Sorted(maps.Keys(flow.Jobs)) {
		job := flow.Jobs[name]
		if job.Timeout == nil {
			at("job %s has no timeout-minutes", name)
		}
		for _, step := range job.Steps {
			if strings.HasPrefix(step.Uses, "actions/checkout@") {
				checkouts++
				if step.With["persist-credentials"] != false {
					at("job %s checks out and keeps the token. Write persist-credentials: false", name)
				}
			}
			if untimedTest(step.Run) {
				at("job %s tests the whole tree without -timeout", name)
			}
			if installsGo(step.Uses) {
				at("job %s installs Go by itself. Write uses: ./%s", name, path.Dir(goAction))
			}
		}
	}

	// The same checkouts counted in the text. A shape the parser does not hand
	// over would otherwise be a checkout nobody asked about.
	written := 0
	for _, line := range strings.Split(body, "\n") {
		if m := usesLine.FindStringSubmatch(line); m != nil && strings.HasPrefix(m[1], "actions/checkout@") {
			written++
		}
	}
	if written != checkouts {
		at("the two readings of its checkouts disagree, %d in the text and %d in the steps", written, checkouts)
	}
	sort.Strings(problems)
	return problems
}

// TestOurOwnActionsPinWhatTheyUse asks the actions of this repository what
// TestEveryWorkflowPinsItsActionsToACommit asks the workflows. A workflow names
// ours by a path, so an action one of them uses is code nobody pinned.
func TestOurOwnActionsPinWhatTheyUse(t *testing.T) {
	requireFinding(t, checkPinnedActions("action.yml", "runs:\n  steps:\n    - uses: actions/cache@v5\n"), "actions/cache@v5 is not pinned to a commit")

	var problems []string
	for rel, body := range ownActions(t, rootOrFail(t)) {
		problems = append(problems, checkPinnedActions(rel, body)...)
	}
	requireNone(t, problems, "what our own actions use")
}
