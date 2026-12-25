package takeview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/gui/running"
)

// 🔴 The requests asked for on the screen are the ones the run writes: where they
// go, how they are sent, what the answers mean, and what a column holds. Read
// back out of the file the run left, because a control drawn and never handed
// over looks the same as one that works.
func TestTheRequestsAskedForOnTheScreenAreTheOnesTheRunWrites(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "written")
	view, runs := opened(t, nil, sourceFile(t, dir), out)
	view.set.share.SetText("100%")

	view.Sends().ChooseTool(requests.Postman)
	if !view.damage.Disabled() {
		t.Error("the run can be started with no address to send to")
	}
	if !saying(texts(view.planBox), requests.ExampleAddress) {
		t.Errorf("the missing address is not asked for: %q", texts(view.planBox))
	}
	view.Sends().UseAddress("", "http://localhost:9/cards")
	view.Sends().UseMethod("PUT")
	view.Sends().UseStatuses("201", "409,422")
	view.Sends().Tick(true, true)
	view.Declare("id=integer")

	line := view.commandBar.Line.Text
	for _, part := range []string{commandline.Requests + " " + requests.Postman, commandline.Types + " id=integer"} {
		if !strings.Contains(line, part) {
			t.Errorf("the line for a terminal does not carry %q: %q", part, line)
		}
	}
	view.Start()
	runs.carryOut(t)
	if view.run.Stage() != running.Wrote {
		t.Fatalf("the run did not finish: %v", view.run.Failure())
	}
	wrote, err := os.ReadFile(filepath.Join(out, "requests.postman_collection.json"))
	if err != nil {
		t.Fatal(err)
	}
	for what, want := range map[string]string{
		"the address": `"value":"http://localhost:9/cards"`, "the method": `"method":"PUT"`,
		"the token": "Bearer {{QADG_API_TOKEN}}", "an accepted status": "[[201,201]]",
		"a rejected status": "[409,409]", "a record sent as it was": "'qadg_want', 'original'",
		"the type of a column": `{\"id\":1,`,
	} {
		if !strings.Contains(string(wrote), want) {
			t.Errorf("%s asked for on the screen did not reach the requests: no %q in them", what, want)
		}
	}
	if !saying(texts(view.runBox), "Open a terminal in ") {
		t.Errorf("the card does not say how to send them: %q", texts(view.runBox))
	}
}

// A type that cannot be read, and one for a column the file does not have, stand
// in the way of the run, and the field says which it is.
func TestAColumnTypeThatCannotBeUsedIsRefusedOnTheScreen(t *testing.T) {
	view, _ := ready(t, nil, sourceFile(t, t.TempDir()))
	for _, typed := range []string{"id=whole", "id", "missing=integer"} {
		view.Declare(typed)
		if !view.damage.Disabled() {
			t.Errorf("%q: the run can be started", typed)
		}
	}
	view.Declare("")
	if view.damage.Disabled() {
		t.Errorf("with the field empty again the run cannot be started: %q", texts(view.planBox))
	}
}
