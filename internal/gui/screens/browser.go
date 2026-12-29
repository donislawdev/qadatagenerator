package screens

// The states of the manifest browser.

import (
	"slices"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/gui/manifestview"
)

// browserStates are the states of that screen.
func browserStates() []State {
	return slices.Concat(
		browserStatesOfWhatIsOpen(),
		browserStatesOfTheCard(),
		browserStatesOfTheAnswers(),
		browserStatesOfTheKeyboard(),
	)
}

// browserStatesOfWhatIsOpen are no file, a manifest, and a manifest beside what
// an application did about it.
func browserStatesOfWhatIsOpen() []State {
	return []State{
		{
			Name:    "browser-empty",
			Purpose: "no manifest open, a sentence rather than an empty rectangle",
			Screen:  screenManifest,
		},
		{
			Name:          "browser-promised",
			Purpose:       "a manifest open, which is what a run promised about a dataset",
			Screen:        screenManifest,
			NeedsManifest: true,
		},
		{
			Name:          "browser-compared",
			Purpose:       "the same manifest beside what an application did about it",
			Screen:        screenManifest,
			NeedsManifest: true,
			NeedsResponse: true,
		},
	}
}

// browserStatesOfTheCard are what the card under the table can hold in place of
// an entry.
func browserStatesOfTheCard() []State {
	return []State{
		{
			Name:          "browser-envelope",
			Purpose:       "the envelope of the run in the card under the table, in place of an entry",
			Screen:        screenManifest,
			NeedsManifest: true,
			Envelope:      true,
		},
		{
			Name:          "browser-limits",
			Purpose:       "what a comparison could not see, in the card under the table in place of an entry",
			Screen:        screenManifest,
			NeedsManifest: true,
			NeedsResponse: true,
			Limits:        true,
		},
		{
			Name:          "browser-unanswered",
			Purpose:       "the rows the response never answered for, in the card under the table in place of an entry",
			Screen:        screenManifest,
			NeedsManifest: true,
			NeedsResponse: true,
			Problems:      true,
		},
		{
			Name:          "browser-locked-out",
			Purpose:       "a response from an application that let nobody in, and what is wrong with it as a whole in the card",
			Screen:        screenManifest,
			NeedsManifest: true,
			LockedOut:     true,
			Problems:      true,
		},
		{
			Name:          "browser-format",
			Purpose:       "what a response file holds, with a record of two rows, in the card in place of an entry",
			Screen:        screenManifest,
			NeedsManifest: true,
			Format:        true,
		},
		{
			Name:          "browser-statuses",
			Purpose:       "answers a tool that sends requests wrote, and what their HTTP statuses mean in the card",
			Screen:        screenManifest,
			NeedsManifest: true,
			Statuses:      true,
		},
		{
			Name:          "browser-statuses-refused",
			Purpose:       "a status that is not one, marked in its field, with why and what the comparison stands on",
			Screen:        screenManifest,
			NeedsManifest: true,
			Statuses:      true,
			Rejecting:     "400,42x",
		},
	}
}

// browserStatesOfTheAnswers are the table narrowed to some of the answers of
// the application, and a response that could not be put beside the manifest.
func browserStatesOfTheAnswers() []State {
	return []State{
		{
			Name:          "browser-disagree",
			Purpose:       "the table narrowed by the chooser over it to the entries the application answered against",
			Screen:        screenManifest,
			NeedsManifest: true,
			NeedsResponse: true,
			Show:          manifestview.ShowDisagree,
		},
		{
			Name:          "browser-listed-none",
			Purpose:       "a choice over the table that lists no entry, and the sentence standing in place of the table",
			Screen:        screenManifest,
			NeedsManifest: true,
			NeedsResponse: true,
			Show:          manifestview.ShowNotSettled,
		},
		{
			Name:          "browser-refused",
			Purpose:       "a response whose rows do not fit the manifest, why beside the button and in full in the card",
			Screen:        screenManifest,
			NeedsManifest: true,
			Refused:       true,
		},
	}
}

// browserStatesOfTheKeyboard are the places the keyboard can stand on it.
func browserStatesOfTheKeyboard() []State {
	return []State{
		{
			Name:          "browser-focus-button",
			Purpose:       "the keyboard on the button that opens a manifest",
			Screen:        screenManifest,
			NeedsManifest: true,
			Keyboard:      Keyboard{Tabs: 8},
		},
		{
			// Tabs derived with tools/klawiatura: every screen of the column,
			// the two buttons of the band, the button saying what a response
			// file holds, which stands there while no response is open, the
			// chooser over the table (DEC-350), then the table. The card under
			// the table reads out the entry the keyboard lands on.
			Name:          "browser-focus-cell",
			Purpose:       "the keyboard inside the table, three rows down and one column across, and the card reading that entry out",
			Screen:        screenManifest,
			NeedsManifest: true,
			Keyboard: Keyboard{
				Tabs: 12,
				Keys: []fyne.KeyName{fyne.KeyDown, fyne.KeyDown, fyne.KeyDown, fyne.KeyRight},
			},
		},
	}
}
