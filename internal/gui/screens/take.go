package screens

// The states of the screen that damages a file somebody brings, which is the
// screen with the most of them.

import "slices"

// takeStates are the states of that screen.
func takeStates() []State {
	return slices.Concat(
		takeStatesBeforeARun(),
		takeStatesOfTheSettings(),
		takeStateOfThePointer(),
		takeStatesOfTheKeyboard(),
		takeStateOfReading(),
		takeStatesOfARun(),
		takeStatesOfWhatARunLeft(),
		takeStatesOfRequests(),
	)
}

// takeStatesBeforeARun are the states in which nothing has been written: no
// file, a file with no damage chosen, and what a run would do.
func takeStatesBeforeARun() []State {
	return []State{
		{
			Name:    "take-empty",
			Purpose: "no file chosen, a sentence rather than an empty rectangle",
			Screen:  screenTake,
		},
		{
			Name:        "take-refused",
			Purpose:     "a file read and no kind of damage chosen, so the screen says why it would not run",
			Screen:      screenTake,
			NeedsSource: true,
		},
		{
			Name:        "take-plan",
			Purpose:     "a file read and two kinds of damage chosen, so the screen says what a run would do",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
		},
		{
			Name: "take-taken",
			Purpose: "the same plan into a folder already holding the damaged copy and the " +
				"manifest, so the files a run would write are followed by a warning naming " +
				"the box that allows replacing them (UX-GUI-014)",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Taken:       []string{"contacts.corrupted.csv", "expectation-manifest.json"},
		},
	}
}

// takeStatesOfTheSettings are the same screen with the settings a first run
// does not need unfolded, and what two of them do to the plan.
func takeStatesOfTheSettings() []State {
	return []State{
		{
			Name:        "take-options",
			Purpose:     "the settings a first run does not need, unfolded under the kinds of damage",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Options:     true,
		},
		{
			Name: "take-none-chosen",
			Purpose: "a share that chooses no record of the file, so the plan says the copy " +
				"would be the same as the file and what to change, which is the tallest the plan grows",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Options:     true,
			Share:       "0%",
		},
		{
			Name: "take-none-possible",
			Purpose: "a kind of damage nothing in the file can carry, so the plan says to choose " +
				"another kind rather than to raise the share",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L1"},
		},
		{
			Name: "take-long-folder",
			Purpose: "four kinds of damage, a share that chooses no record and a long folder, so the " +
				"plan is taller than its column and scrolls while the panel keeps its title (DEC-346)",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3", "L4", "REV"},
			Options:     true,
			Share:       "0%",
			TakeOut:     takeLongFolder,
		},
	}
}

// takeLongFolder is a folder name as long as the ones people keep their exports
// in, written as one name so that the stored tree is the same on every system:
// a path with separators would be cleaned into the separator of the machine.
const takeLongFolder = "damaged-copies-of-the-client-export-for-the-import-tests-of-november-after-" +
	"the-second-round-of-fixes"

// takeStateOfThePointer is one picture on a SECOND screen, and it exists to
// answer a question the six on the first one cannot.
//
// 🔴 Every touched state photographed elsewhere lives on the screen the states
// of the pointer were built on, and a mechanism proved on one screen is a
// mechanism nobody has run on the others. This project has paid for that
// distinction: twenty three stored trees stood green for three weeks and failed
// at the first run on a system they had never been run on.
//
// One rather than six, because what differs between screens is not the rule -
// the controls are the same four types everywhere - but whether the screen
// USES them. This build has no stock button or chooser on any screen, which is
// what TestNoScreenHoldsAControlTheToolkitFloods already holds, so one picture
// here turns that from an argument into a photograph.
func takeStateOfThePointer() []State {
	return []State{
		{
			Name: "take-pointer-choose",
			Purpose: "the pointer on a control of a screen the states of the pointer were not " +
				"built on, which is the only thing saying they are not a property of one screen",
			Screen: screenTake,
			// Seven, from tools/klawiatura on this state: five names in the
			// column, the scrolling column of steps, and then the first
			// control of the first step.
			Pointer: Pointer{Tabs: 8},
		},
	}
}

// takeStatesOfTheKeyboard are the places on this screen the keyboard can stand,
// which are worth a picture each because what marks them is a colour and a
// shape rather than a word.
func takeStatesOfTheKeyboard() []State {
	return []State{
		{
			Name: "take-focus-file",
			Purpose: "the keyboard on the button that chooses a file, which is the first " +
				"control of the first step",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Keyboard:    Keyboard{Tabs: 8},
		},
		// 🔴 Every count below is from tools/klawiatura, last on 2026-12-24, when the
		// list of tools for the requests joined the last step. On 2026-10-21
		// the screen became three numbered steps (DEC-261) and its walk changed
		// shape: the scrolling column of steps, the file, the kinds of damage,
		// the heading of the folded settings and what it holds when open, where
		// the copy goes with its folder chooser, the button, then the panel. Taken from the walk
		// rather than counted here, for the reason the quick screen's states
		// give: a count from reading lands on the neighbour.
		{
			Name: "take-focus-setting",
			Purpose: "the keyboard in a text setting, the share of records, which is the " +
				"first of the settings folded under More options",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Options:     true,
			Keyboard:    Keyboard{Tabs: 18},
		},
		{
			Name: "take-focus-choice",
			Purpose: "the keyboard on a chooser, the one for defects per record, which " +
				"draws its own ring like every other control here",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Options:     true,
			Keyboard:    Keyboard{Tabs: 19},
		},
		{
			Name: "take-focus-pane",
			Purpose: "the keyboard on the panel that says what the file holds, which the " +
				"toolkit's own scrolling area never lets it reach, and which comes " +
				"after the button that damages the file",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Keyboard:    Keyboard{Tabs: 23},
		},
		{
			Name: "take-focus-damage",
			Purpose: "the keyboard on the button that damages the file, which stands at the " +
				"foot of the last step, after everything it acts on",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Keyboard:    Keyboard{Tabs: 22},
		},
	}
}

// takeStateOfReading is the screen while the file is still being read, which is
// no place for the keyboard to stand, so it is a list of its own.
func takeStateOfReading() []State {
	return []State{
		{
			Name: "take-reading",
			Purpose: "a file being read, which for a file this mode is for means walking " +
				"all of it while the window stays answerable",
			Screen:      screenTake,
			NeedsSource: true,
			Reading:     true,
		},
	}
}

// takeStatesOfARun are the states a run puts the screen into.
//
// Every one of them ticks kinds of damage first, because a state pressing the
// button without them would be a picture of the screen refusing the run rather
// than of the run.
func takeStatesOfARun() []State {
	return []State{
		{
			Name:        "take-running",
			Purpose:     "a run going on, with the settings out of reach and the way to stop it in reach",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Ran:         RanInFlight,
		},
		{
			Name: "take-focus-stop",
			Purpose: "the keyboard on the way to stop a run, which stands where the button " +
				"that started it stood, at the foot of the last step",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Ran:         RanInFlight,
			Keyboard:    Keyboard{Tabs: 9},
		},
	}
}

// takeStatesOfWhatARunLeft are the states of a run that is over.
//
// Split from the two above at the seam the screen itself has: while a run goes
// on the settings are out of reach and the button stops it, and afterwards the
// panel is a report of what happened. Splitting on that rather than on a line
// count keeps each list about one thing.
func takeStatesOfWhatARunLeft() []State {
	return []State{
		{
			Name:        "take-written",
			Purpose:     "a run that finished and carried out everything it ordered",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Ran:         RanWritten,
		},
		{
			Name: "take-partial",
			Purpose: "a run that wrote its files with some of the ordered damage unapplied, " +
				"which is the state a count of what was applied hides",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Ran:         RanPartial,
		},
		{
			Name:        "take-stopped",
			Purpose:     "a run somebody ended, which leaves nothing behind and says so",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Ran:         RanStopped,
		},
		{
			Name:        "take-failed",
			Purpose:     "a run that ended on a failure, with what failed and what that left",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Ran:         RanFailed,
		},
		{
			Name: "take-written-none",
			Purpose: "a run that succeeded and ordered nothing, because its share chose no record, " +
				"and says why rather than showing two noughts under a mark of success",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Share:       "0%",
			Ran:         RanNothingChosen,
		},
		{
			Name: "take-oversized",
			Purpose: "a run that succeeded and left a manifest too large to read back, which " +
				"nothing else about the screen shows",
			Screen:      screenTake,
			NeedsSource: true,
			Layers:      []string{"L2", "L3"},
			Ran:         RanOversized,
		},
	}
}
