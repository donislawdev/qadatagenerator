package screens

// The states of the screen a recipe is written on.

import (
	"slices"

	"github.com/donislawdev/qadatagenerator/internal/adapter/recipefile"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/damage"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/gui/recipeview"
	"github.com/donislawdev/qadatagenerator/internal/produce"
)

// RecipeRun is what a run of the recipe editor left, for the states that show
// one.
type RecipeRun int

const (
	// RecipeRanNothing is every state where nobody pressed the button.
	RecipeRanNothing RecipeRun = iota
	// RecipeRanDamaged is a run of a recipe with a policy that carried out part
	// of its order, which is the answer that has the most to say: the files,
	// the manifest among them, and every count including the shortfall.
	RecipeRanDamaged
)

// What a sample run of a recipe with a policy did, as numbers rather than as a
// run, for the reason the take screen's samples give: which rows a share of
// them lands on is a draw, and a stored tree should be a statement about the
// screen rather than about the draw. Three rows ordered one defect each, one of
// which its row could not take, and most of the kinds the policy names skipped.
const (
	sampleRecipeRows    = 3
	sampleRecipeOrdered = 3
	sampleRecipeApplied = 2
	sampleRecipeKinds   = 22
	sampleRecipeSkipped = 13
	sampleRecipeFile    = "customer.csv"
	// sampleFolder is where the runs of the samples wrote, on every screen.
	sampleFolder = "a-directory"
)

// recipeRunFor is the way to write for a state, which never writes.
func recipeRunFor(ran RecipeRun, sends Sending) recipeview.Write {
	if ran == RecipeRanNothing {
		return nil
	}
	return func([]byte, produce.Settings, requests.Wanted, generate.Halt) (produce.Written, error) {
		written := produce.Written{
			Files:   produce.Writes([]string{sampleRecipeFile}, true, ""),
			Rows:    sampleRecipeRows,
			Damaged: true,
			Counts: damage.Counts{Requested: sampleRecipeOrdered, Applied: sampleRecipeApplied,
				Kinds: sampleRecipeKinds, Skipped: make([]manifest.Skipped, sampleRecipeSkipped)},
		}
		if sends.Tool != "" {
			written.Sends, written.Requests = sends.left(), sampleRecipeRows
			written.Files = produce.Writes(append([]string{sampleRecipeFile}, written.Sends.Tool.Files...), true, "")
		}
		return written, nil
	}
}

// SampleRecipeFile is the file the states holding a recipe in a file say it came
// from. A path nobody's disk has, for the reason pictureKept gives, and written
// with forward slashes because every system this is drawn on reads those as
// separators, so its last part is the same name on all of them.
const SampleRecipeFile = "/home/you/tests/customers.yaml"

// producedHere carries a run out where it is asked for, so that the screen has
// finished answering by the time the picture is taken.
func producedHere(work func() (produce.Written, error), done func(produce.Written, error)) {
	done(work())
}

// settleRecipe takes the recipe editor the rest of the way, through the calls a
// person makes: the form picked from its list, then the button.
func settleRecipe(screen *recipeview.View, state State) {
	if state.Into != "" {
		screen.SetOut(state.Into)
	}
	switch {
	case state.RecipeFile != "":
		// What a read of that file would have answered, handed over, since a
		// picture reads no disk.
		screen.Took(recipefile.Opened{Path: state.RecipeFile, Text: state.Recipe})
		if state.RecipeEdited != "" {
			screen.SetRecipe(state.Recipe + state.RecipeEdited)
		}
	case state.Recipe != "":
		screen.SetRecipe(state.Recipe)
	}
	if state.Generators {
		screen.ShowGenerators()
	}
	if state.Form != "" {
		screen.ChooseForm(state.Form)
	}
	settleSending(screen.Sends(), state.Sends)
	if state.Wrote != RecipeRanNothing {
		screen.Start()
	}
}

// recipeStates are the states of the screen a recipe is written on: what it
// says about a RECIPE, what it says about the BUILD, which is the same picture
// whatever anybody types, and where the keyboard STANDS.
func recipeStates() []State {
	return slices.Concat(recipeStatesOfTheAnswer(), recipeStatesOfTheHints(), recipeStatesOfTheKeyboard(),
		recipeStatesOfRequests())
}

// recipeStatesOfTheAnswer are the answers this screen can give.
//
// Six, and each is a different sentence rather than a different arrangement of
// one: nothing written, something wrong, something usable, something being
// judged, something usable that will not run, and something usable that
// produces nothing. The last two arrived with the preview, and neither of them
// had anywhere to be drawn before it.
func recipeStatesOfTheAnswer() []State {
	return slices.Concat(recipeStatesOfTheReading(), recipeStatesOfTheWriting(), recipeStatesOfTheDamage())
}

// recipeStatesOfTheReading are the answers about what is written: nothing,
// something wrong, something usable, something being judged, and the rows a
// usable recipe would produce.
func recipeStatesOfTheReading() []State {
	return []State{
		{
			Name:    "recipe-empty",
			Purpose: "nothing written yet, a sentence saying what to do rather than an empty rectangle",
			Screen:  screenRecipe,
		},
		{
			Name:    "recipe-problems",
			Purpose: "a recipe that cannot be used, each problem at the line it was written on",
			Screen:  screenRecipe,
			Recipe:  BrokenRecipe,
		},
		{
			Name:    "recipe-clean",
			Purpose: "a recipe that can be used, with what was read of it, so approval is not bare",
			Screen:  screenRecipe,
			Recipe:  CleanRecipe,
		},
		{
			Name:     "recipe-checking",
			Purpose:  "a recipe being judged, which for a large one means the screen says so and stays answerable",
			Screen:   screenRecipe,
			Recipe:   CleanRecipe,
			Checking: true,
		},
		{
			Name: "recipe-preview-related",
			Purpose: "the rows a recipe with a relation would produce, cut to the sample, " +
				"with the column naming the parent that comes from the writer rather than the recipe",
			Screen: screenRecipe,
			Recipe: RelatedRecipe,
		},
		{
			Name: "recipe-written",
			Purpose: "a recipe writing SQL, shown as the file with each long line folded, " +
				"so the card keeps its half of the window rather than widening it",
			Screen: screenRecipe,
			Recipe: WrittenRecipe,
		},
	}
}

// recipeStatesOfTheWriting are the answers about writing a usable recipe: ready
// to write, over files already there, nothing to write, refused by the plan.
func recipeStatesOfTheWriting() []State {
	return []State{
		{
			Name: "recipe-ready",
			Purpose: "a recipe that can be used with somewhere to write it, which is the " +
				"one state where the button is not the thing saying what is missing",
			Screen: screenRecipe,
			Recipe: CleanRecipe,
			Into:   sampleFolder,
		},
		{
			Name: "recipe-taken",
			Purpose: "the same recipe into a folder already holding its data file, so the " +
				"files a run would write are followed by a warning naming the box that " +
				"allows replacing them (UX-GUI-014)",
			Screen: screenRecipe,
			Recipe: CleanRecipe,
			Into:   sampleFolder,
			Taken:  []string{sampleRecipeFile},
		},
		{
			Name: "recipe-no-rows",
			Purpose: "a recipe that can be used and produces nothing, which is a sentence " +
				"rather than a heading with an empty rectangle under it",
			Screen: screenRecipe,
			Recipe: EmptyRecipe,
		},
		{
			Name: "recipe-refused",
			Purpose: "a recipe that reads correctly and cannot be run, which the validator " +
				"cannot see and only the plan can say",
			Screen: screenRecipe,
			Recipe: RefusedRecipe,
		},
	}
}

// recipeStatesOfTheDamage are the answers about a recipe that orders damage,
// before a run and after it, and about a form of the manifest picked for one
// that orders none.
func recipeStatesOfTheDamage() []State {
	return []State{
		{
			Name: "recipe-policy",
			Purpose: "a recipe that orders damage, before anything is written: the manifest " +
				"among the files, how much of each kind this build carries out, and a " +
				"sentence saying the rows shown are the rows before the damage (DEC-252)",
			Screen: screenRecipe,
			Recipe: PolicyRecipe,
			Into:   sampleFolder,
			Form:   "csv",
		},
		{
			Name: "recipe-form-unused",
			Purpose: "an extra form of the manifest picked for a recipe that orders no damage, " +
				"which says that nothing will be exported rather than going grey",
			Screen: screenRecipe,
			Recipe: CleanRecipe,
			Into:   sampleFolder,
			Form:   "csv",
		},
		{
			Name: "recipe-ran-damaged",
			Purpose: "what a run of a recipe with a policy left: the files with the manifest " +
				"and the note, then every count, the shortfall marked rather than left to " +
				"whoever compares two numbers",
			Screen: screenRecipe,
			Recipe: PolicyRecipe,
			Into:   sampleFolder,
			Wrote:  RecipeRanDamaged,
		},
	}
}

// recipeStatesOfTheHints are what this screen says to somebody who has never
// seen a recipe.
//
// Separate from the answers above because it is not one. Every state there is
// this screen judging what somebody wrote, and this one is the screen
// describing the build: the same picture whatever is in the field, and the only
// one that has to be opened before it shows anything.
func recipeStatesOfTheHints() []State {
	return []State{
		{
			Name: "recipe-generators",
			Purpose: "the vocabulary this build carries, opened. It is the answer to the " +
				"question an empty screen used to leave unanswered, and a generator that " +
				"cannot be filled in a locale says why rather than saying no",
			Screen:     screenRecipe,
			Generators: true,
		},
		{
			Name: "recipe-file",
			Purpose: "a recipe opened from a file and not changed: the name of the file under the " +
				"heading, and the line for a terminal naming that file, with the copy beside it alive (DEC-342)",
			Screen:     screenRecipe,
			Recipe:     CleanRecipe,
			RecipeFile: SampleRecipeFile,
		},
		{
			Name: "recipe-file-edited",
			Purpose: "the same file with a change typed and not saved: the name says so, and the " +
				"line for a terminal says it runs the file without the change",
			Screen:       screenRecipe,
			Recipe:       CleanRecipe,
			RecipeFile:   SampleRecipeFile,
			RecipeEdited: "# a change not saved yet\n",
		},
	}
}

// recipeStatesOfTheKeyboard are the places the keyboard can stand on it.
//
// 🔴 The counts of Tab presses move whenever a screen is added to the window or
// a control is added to this one, because the column of screen names is walked
// first and every screen is one stop. They are checked by rendering rather than
// by counting in anybody's head.
//
// 🔴 A count is a stop of the keyboard, which the canvas is asked to move to, and
// past the editor it is no longer the number of times a person presses Tab. Tab
// indents inside the editor since 2026-11-12 (DEC-275), so a person reaching a
// control past it presses Esc once before the Tab that leaves the field.
func recipeStatesOfTheKeyboard() []State {
	return append(recipeStatesOfTheKeyboardOnTheCards(), recipeStatesOfTheKeyboardAtTheEditor()...)
}

// recipeStatesOfTheKeyboardOnTheCards are the preview, the button that writes
// and what the empty screen offers to start from.
func recipeStatesOfTheKeyboardOnTheCards() []State {
	return []State{
		{
			Name:     "recipe-focus-table",
			Purpose:  "the keyboard on the preview itself, which is where the arrow keys move a cell at a time",
			Screen:   screenRecipe,
			Recipe:   CleanRecipe,
			Keyboard: Keyboard{Tabs: 17},
		},
		{
			Name: "recipe-focus-button",
			Purpose: "the keyboard on the button that writes, which since 2026-10-21 " +
				"closes the second step under the editor, after every setting it uses",
			Screen:   screenRecipe,
			Recipe:   CleanRecipe,
			Into:     sampleFolder,
			Keyboard: Keyboard{Tabs: 16},
		},
		{
			Name: "recipe-focus-example",
			Purpose: "the keyboard on the first of the examples to start from, which are in the card " +
				"on the empty screen and nowhere else, after the button for the description of an API",
			Screen:   screenRecipe,
			Keyboard: Keyboard{Tabs: 18},
		},
		{
			Name: "recipe-focus-generators",
			Purpose: "the keyboard on the list of what this build can generate, which is a " +
				"heading somebody opens rather than a wall of names nobody asked for, after " +
				"one stop for every example above it",
			Screen:   screenRecipe,
			Keyboard: Keyboard{Tabs: 26},
		},
	}
}

// recipeStatesOfTheKeyboardAtTheEditor are the field a recipe is written in,
// the file beside it, the offers under the caret, and the answer to what was
// written.
func recipeStatesOfTheKeyboardAtTheEditor() []State {
	return []State{
		{
			Name:     "recipe-focus-editor",
			Purpose:  "the keyboard in the field the recipe is written in, which it can also leave",
			Screen:   screenRecipe,
			Recipe:   BrokenRecipe,
			Keyboard: Keyboard{Tabs: 10},
		},
		{
			Name: "recipe-focus-save",
			Purpose: "the keyboard on the button that saves the recipe into its file, the second of the three " +
				"beside the heading of the field, which come before the field itself (DEC-342)",
			Screen:   screenRecipe,
			Recipe:   BrokenRecipe,
			Keyboard: Keyboard{Tabs: 8},
		},
		{
			Name: "recipe-suggest",
			Purpose: "the list under the caret saying what can be written there, each offer with " +
				"what it means, opened by typing the way a code editor suggests (DEC-338)",
			Screen:   screenRecipe,
			Keyboard: Keyboard{Tabs: 10, Typed: "entities:\n  customer:\n    fields:\n      id: { generator: "},
		},
		{
			Name:     "recipe-focus-answer",
			Purpose:  "the keyboard on the card holding the answer, which the toolkit's own scrolling area never lets it reach",
			Screen:   screenRecipe,
			Recipe:   BrokenRecipe,
			Keyboard: Keyboard{Tabs: 16},
		},
	}
}
