package screens

// The screens in the order the column shows them, and the one list of every
// state, apart from the states themselves: both belong to the order of the
// window rather than to any one screen, and each screen has a file of its own.

// The screens in the order the column shows them, named so that a state says
// WHICH screen it wants instead of a position that moves under it.
//
// 🔴 WHY THESE EXIST, AND IT IS MEASURED RATHER THAN TIDINESS. Until
// 2026-09-08 every state carried a bare number. Reordering the column that day
// repointed all forty-five of them at different screens, and NOT ONE TEST WENT
// RED: the stored trees regenerated cleanly, so the state named for the recipe
// editor happily recorded the screen that produces one value. What caught it
// was reading the diff, where a hundred and fifty-three strings of recipe text
// had quietly stopped appearing anywhere.
//
// A number pointing into a list somebody may reorder is a mine, and the guard
// that stops it going off is not this comment: it is the test asserting that
// each name below sits where its name says, which fails on a reorder instead
// of recording the wrong window.
const (
	screenQuick = iota
	screenTake
	screenRecipe
	screenInspect
	screenManifest
	screenSettings
	screenAbout
)

// All is every state this window can be put into, for both screens.
//
// One list for both screens on purpose. A list written for one screen stays a
// list of one screen forever, and nobody notices, because it is green.
func All() []State {
	states := recipeStates()
	states = append(states, takeStates()...)
	states = append(states, browserStates()...)
	states = append(states, inspectStates()...)
	states = append(states, assistantStates()...)
	states = append(states, aboutStates()...)
	states = append(states, quickStates()...)
	states = append(states, quickStatesOfTheKeyboard()...)
	states = append(states, quickStatesOfThePanel()...)
	states = append(states, quickStatesOfThePointer()...)
	return append(states, catalogueStates()...)
}
