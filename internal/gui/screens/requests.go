package screens

// The states of the controls that ask for the records as requests to an API, on
// the screens that carry them.

import (
	"maps"
	"slices"

	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
	"github.com/donislawdev/qadatagenerator/internal/take"
)

// Sending is what is chosen among those controls, each through the control a
// person uses.
type Sending struct {
	// Tool is the tool by the name the command line gives it.
	Tool string
	// To is the addresses, by the table each is for. The table of a file has no
	// name.
	To map[string]string
	// Accept and Reject are typed over the statuses the fields start with.
	Accept, Reject string
	// Token and Originals tick the two boxes.
	Token, Originals bool
}

// settleSending chooses it.
func settleSending(sends *requestparts.Sending, asked Sending) {
	if asked.Tool == "" {
		return
	}
	sends.ChooseTool(asked.Tool)
	for _, entity := range slices.Sorted(maps.Keys(asked.To)) {
		sends.UseAddress(entity, asked.To[entity])
	}
	if asked.Accept != "" || asked.Reject != "" {
		sends.UseStatuses(asked.Accept, asked.Reject)
	}
	sends.Tick(asked.Token, asked.Originals)
}

// left is what a run asked for these requests says it wrote.
func (s Sending) left() requests.Settings {
	tool, _ := requests.Named(s.Tool)
	return requests.Settings{Tool: tool, Bearer: s.Token, Statuses: response.UsualReading(), Originals: s.Originals}
}

// withRequests adds to a finished run of a file the requests its state asked for.
func withRequests(result take.Result, asked Sending) take.Result {
	if asked.Tool == "" {
		return result
	}
	result.Sends, result.Sent = asked.left(), sampleRows
	result.Written = append(result.Written, result.Sends.Tool.Files...)
	if asked.Originals {
		result.SentAsItWas = sampleOrdered
		result.Sent += sampleOrdered
	}
	return result
}

// sampleAddress is where the pictures send their records.
const sampleAddress = "http://localhost:8080/contacts"

// takeStatesOfRequests are the screen that damages a file with requests asked
// for, and with the types of its columns said, which is what requests need when
// an API expects numbers.
func takeStatesOfRequests() []State {
	return []State{
		{
			Name: "take-requests-asked",
			Purpose: "a tool chosen for the requests and no address yet, so the controls are open " +
				"and the plan asks for the address in place of its answer",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Sends:       Sending{Tool: "postman"},
		},
		{
			Name: "take-requests-plan",
			Purpose: "everything about the requests filled in, so the plan names the files of the " +
				"requests and says that they hold the records of the file",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Sends: Sending{Tool: "bruno", To: map[string]string{"": sampleAddress},
				Accept: "201", Reject: "4xx", Token: true, Originals: true},
		},
		{
			Name: "take-requests-refused",
			Purpose: "one status in both lists, so the field is marked and the plan says why no run " +
				"can start and what to do",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Sends: Sending{Tool: "k6", To: map[string]string{"": sampleAddress},
				Accept: "2xx,422", Reject: "400,422"},
		},
		{
			Name: "take-requests-written",
			Purpose: "a run that wrote requests, with the command that sends them, the button that " +
				"copies it and where the answers go",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Sends:       Sending{Tool: "jmeter", To: map[string]string{"": sampleAddress}, Token: true, Originals: true},
			Ran:         RanWritten,
		},
		{
			Name: "take-types",
			Purpose: "two columns said to hold numbers, one of which does not, so the panel warns " +
				"about the value that is no number",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L4"},
			Options:     true,
			Types:       "id=integer, note=integer",
		},
	}
}

// recipeStatesOfRequests are the recipe screen with requests asked for, where
// every table of the recipe has an address of its own.
func recipeStatesOfRequests() []State {
	return []State{
		{
			Name: "recipe-requests-asked",
			Purpose: "a tool chosen for the requests of a recipe with two tables and no address yet: a " +
				"field for each table, the second saying it goes inside the first, and the settings " +
				"scrolling over a card that asks for the address",
			Screen: screenRecipe,
			Recipe: RelatedRecipe,
			Into:   "a-directory",
			Sends:  Sending{Tool: "postman"},
		},
		{
			Name: "recipe-requests-plan",
			Purpose: "one table of two given an address, so the files of the requests are named and " +
				"nothing is left out, because the other table goes inside it",
			Screen: screenRecipe,
			Recipe: RelatedRecipe,
			Into:   "a-directory",
			Sends:  Sending{Tool: "k6", To: map[string]string{"customer": sampleAddress}, Originals: true},
		},
		{
			Name: "recipe-requests-refused",
			Purpose: "an address that cannot be used, marked in its field and explained in the card, " +
				"with the button out of reach",
			Screen: screenRecipe,
			Recipe: PolicyRecipe,
			Into:   "a-directory",
			Sends:  Sending{Tool: "curl", To: map[string]string{"customer": "localhost/customers"}},
		},
		{
			Name: "recipe-requests-written",
			Purpose: "a run of a recipe that wrote requests for a tool that checks every answer itself, " +
				"so there is no file of answers to compare",
			Screen: screenRecipe,
			Recipe: PolicyRecipe,
			Into:   "a-directory",
			Sends:  Sending{Tool: "bruno", To: map[string]string{"customer": sampleAddress}},
			Wrote:  RecipeRanDamaged,
		},
	}
}
