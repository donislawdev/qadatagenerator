package recipeview_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/recipeview"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
	"github.com/donislawdev/qadatagenerator/internal/gui/screens"
)

// 🔴 The requests asked for beside a recipe are the ones the run writes, read back
// out of the file it left.
func TestTheRequestsAskedForBesideARecipeAreTheOnesTheRunWrites(t *testing.T) {
	view, dir := readyWith(t, screens.PolicyRecipe)
	sends := view.Sends()
	sends.ChooseTool(requests.Postman)
	view.Start()
	if _, _, ran := view.Written(); ran {
		t.Error("a run started with no address to send to")
	}
	sends.UseAddress("customer", "http://localhost:9/people")
	sends.UseMethod("PATCH")
	sends.UseStatuses("202", "409")
	sends.Tick(true, true)
	view.Start()
	written, failed, ran := view.Written()
	if !ran || failed != nil {
		t.Fatalf("the run ended as ran %v, %v", ran, failed)
	}
	if written.Requests == 0 || written.Originals == 0 {
		t.Errorf("the run counts %d requests, %d of them without the damage", written.Requests, written.Originals)
	}
	wrote, err := os.ReadFile(filepath.Join(dir, "requests.postman_collection.json"))
	if err != nil {
		t.Fatal(err)
	}
	for what, want := range map[string]string{
		"the address": `"value":"http://localhost:9/people"`, "the method": `"method":"PATCH"`,
		"the token": "Bearer {{QADG_API_TOKEN}}", "an accepted status": "[[202,202]]",
		"a rejected status": "[[409,409]]", "a record sent as it was": "'qadg_want', 'original'",
	} {
		if !strings.Contains(string(wrote), want) {
			t.Errorf("%s asked for on the screen did not reach the requests: no %q in them", what, want)
		}
	}
}

// A table renamed in the recipe keeps the address written for it, and the run
// that follows sends it there.
func TestATableRenamedInTheRecipeKeepsItsAddress(t *testing.T) {
	view, dir := readyWith(t, screens.RelatedRecipe)
	view.Sends().ChooseTool(requests.Curl)
	view.Sends().UseAddress("customer", "http://localhost:9/people")
	view.SetRecipe(strings.ReplaceAll(screens.RelatedRecipe, "customer", "client"))
	view.Start()
	if _, failed, ran := view.Written(); !ran || failed != nil {
		t.Fatalf("after the renaming the run ended as ran %v, %v: %q", ran, failed, rendered(t, view))
	}
	wrote, err := os.ReadFile(filepath.Join(dir, "requests.curl"))
	if err != nil || !strings.Contains(string(wrote), "http://localhost:9/people") {
		t.Errorf("the requests do not go to the address: %v", err)
	}
}

// 🔴 Requests asked for while a recipe is being checked for the first time are part
// of the answer the screen ends with, and not only of the run.
func TestRequestsAskedForDuringTheFirstCheckReachTheAnswer(t *testing.T) {
	var held []func() func()
	later := background.Work{Read: func(read func() func(), _ func(error) func()) { held = append(held, read) }}
	var asked []string
	view := recipeview.New(i18n.English, func(_ string, _ []byte, wanted requests.Wanted, _ generate.Halt) recipeview.Answer {
		asked = append(asked, wanted.Tool)
		return recipeview.Answer{Entities: []requestparts.Entity{{Name: "customer"}}}
	}, nil, later, nowhere, nil)
	view.Content()
	view.SetRecipe("a recipe")
	view.Sends().ChooseTool(requests.K6)
	view.Sends().UseAddress("", "http://localhost:9/people")
	for at := 0; at < len(held) && at < 9; at++ {
		held[at]()()
	}
	if len(asked) == 0 || asked[len(asked)-1] != requests.K6 || view.Checking() {
		t.Errorf("the checks were asked about %q, and the last has to be about %s", asked, requests.K6)
	}
}

// 🔴 Requests that cannot be written stop the run and leave the recipe approved,
// because nothing is wrong with it, and the reason comes before the verdict.
func TestRequestsThatCannotBeWrittenAreSaidBesideAGoodRecipe(t *testing.T) {
	view, dir := readyWith(t, strings.Replace(screens.PolicyRecipe, "count: 3", "count: 0", 1))
	view.Sends().ChooseTool(requests.K6)
	view.Sends().UseAddress("customer", "http://localhost:9/people")
	drawn := rendered(t, view)
	why, verdict := strings.Index(drawn, "nothing to send"), strings.Index(drawn, "No objections")
	if why < 0 || verdict < why {
		t.Errorf("the reason stands at %d and the verdict at %d: %q", why, verdict, drawn)
	}
	view.Start()
	if _, _, ran := view.Written(); ran {
		t.Error("a run with nothing to send was started")
	}
	// The canary: without the requests the same recipe runs.
	view.Sends().ChooseTool("")
	view.Start()
	if _, failed, ran := view.Written(); !ran || failed != nil {
		t.Errorf("without the requests the recipe ended as ran %v, %v", ran, failed)
	}
	if _, err := os.Stat(filepath.Join(dir, "requests.k6.js")); err == nil {
		t.Error("a run without requests left some")
	}
}
