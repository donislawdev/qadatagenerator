package guard

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
)

// # What this defends (DEC-385)
//
// Four habits of a workflow that nothing asks for. Each one left out changes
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
//
// Adapted on 2026-12-22 from the workflow guards of Testing Files Generator, a
// project of the same owner under the same licence.
func TestEveryWorkflowKeepsItsHabits(t *testing.T) {
	workflows := workflowFiles(t, rootOrFail(t))

	ci := workflows[windowBuilder]
	for _, fault := range []struct{ old, replacement, want string }{
		{"          persist-credentials: false\n", "          fetch-depth: 1\n", "job test checks out and keeps the token"},
		{"          persist-credentials: false\n", "          persist-credentials: true\n", "job test checks out and keeps the token"},
		{"    timeout-minutes: 40\n", "", "job test has no timeout-minutes"},
		{"\npermissions:\n  contents: read\n", "\n", "does not say what its token may do"},
		{"\npermissions:\n  contents: read\n", "\npermissions:\n  contents: write\n", "gives every job contents: write"},
		{"\npermissions:\n  contents: read\n", "\npermissions: write-all\n", "gives every job write-all"},
		{"go test -count=1 -timeout 20m ./...", "go test -count=1 ./...", "job test tests the whole tree without -timeout"},
		{"      - uses: actions/checkout@", "      - {}\n      # moved\n      - 'uses': actions/checkout@", "the two readings of its checkouts disagree"},
	} {
		requireFinding(t, checkHabits(windowBuilder, planted(t, windowBuilder, ci, fault.old, fault.replacement)), fault.want)
	}
	requireFinding(t, checkHabits(windowBuilder, "jobs: ["), "cannot be read")
	requireFinding(t, checkHabits(windowBuilder, "permissions: {}\n"), "has no job")

	var problems []string
	for _, rel := range slices.Sorted(maps.Keys(workflows)) {
		problems = append(problems, checkHabits(rel, workflows[rel])...)
	}
	requireNone(t, problems, "the habits of a workflow")
}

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
			for _, line := range strings.Split(continuedLine.ReplaceAllString(step.Run, " "), "\n") {
				if strings.Contains(line, "go test ") && strings.Contains(line, "./...") && !strings.Contains(line, "-timeout ") {
					at("job %s tests the whole tree without -timeout", name)
				}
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
	const actionsDir = ".github/actions"
	root := rootOrFail(t)
	requireFinding(t, checkPinnedActions("action.yml", "runs:\n  steps:\n    - uses: actions/cache@v5\n"), "actions/cache@v5 is not pinned to a commit")

	folders, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(actionsDir)))
	if err != nil {
		t.Fatalf("cannot list our own actions: %v", err)
	}
	var problems []string
	for _, folder := range folders {
		rel := actionsDir + "/" + folder.Name() + "/action.yml"
		problems = append(problems, checkPinnedActions(rel, readRepoFile(t, root, rel))...)
	}
	requireNone(t, problems, "what our own actions use")
	if len(folders) == 0 {
		t.Error("no action of our own was read, so this asked nothing")
	}
}
