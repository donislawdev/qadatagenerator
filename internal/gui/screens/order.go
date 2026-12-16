package screens

// The screens in the order the column shows them, and the one list of every
// state, apart from the states themselves.
//
// # Why this is a file of its own
//
// states.go stands over the ceiling on the length of a file, which may be
// lowered and never raised, and the sixth screen arrived on 2026-12-16 with a
// name of its own here and a list of states to join to the rest. Both lines
// belong to the order of the window rather than to any one screen's states, so
// they and their neighbours moved here unchanged and states.go got shorter
// rather than longer.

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
	states = append(states, aboutStates()...)
	states = append(states, quickStates()...)
	states = append(states, quickStatesOfTheKeyboard()...)
	states = append(states, quickStatesOfThePanel()...)
	states = append(states, quickStatesOfThePointer()...)
	return append(states, catalogueStates()...)
}
