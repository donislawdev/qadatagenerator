package screens

// The states of the Quick value screen. The ones beside a kind that takes a
// setting are in settings.go.
//
// # One file for the states of one screen
//
// A list of states grows with what it describes and cannot be made shorter, so
// it has to be divided, and the screens are where it divides on its own: a
// state is added by whoever changes the screen it shows. What a state IS and
// how a window is put into one is in screens.go, and which lists there are and
// in what order is in order.go.

import (
	"slices"

	"fyne.io/fyne/v2"
)

// quickStates are the states of the screen that produces one value.
//
// Every one of them names a seed. That screen draws a new seed whenever it is
// asked without one, which is what it is for and what makes a picture of it
// worthless as a guard unless the seed is fixed here.
func quickStates() []State {
	return slices.Concat(
		quickStatesOfAValue(),
		quickStatesOfAScheme(),
		quickStatesOfWaiting(),
		quickStatesOfASetting(),
		quickStatesOfARefusal(),
	)
}

// quickStatesOfAValue are that screen with values on it: one, many, and what a
// person set before asking for them.
func quickStatesOfAValue() []State {
	return []State{
		{
			// 🔴 The state named quick-empty stood here until 2026-09-08 and is
			// gone rather than renamed, because there is no longer a state it
			// could photograph: this screen chooses a kind while it is being
			// built, so it opens on values. A stored picture of a state nobody
			// can reach is a guard over something that cannot break, and it
			// would have been an exact copy of the state below it.
			Name: "quick-opens",
			Purpose: "what this screen opens as, which is the first thing anybody sees " +
				"of this product and the one state no drawing ever showed",
			Screen: screenQuick,
			// Only a seed, and no kind. The kind is the one the screen chooses
			// for itself, so naming it here would photograph a state somebody
			// reached rather than the state it opens in. The seed has to be
			// named because the real one is drawn at random, and a picture of it
			// would differ every time it was taken.
			Quick: Quick{Seed: "for-the-picture"},
		},
		{
			Name: "quick-value",
			Purpose: "a value produced by choosing alone, with the two fields it takes " +
				"account of shown beside it",
			Screen: screenQuick,
			Quick:  Quick{Generator: "pesel", Seed: "for-the-picture"},
		},
		{
			Name: "quick-many",
			Purpose: "ten values at once, which is what somebody filling a form over and " +
				"over actually needs, and the limit that comes with them",
			Screen: screenQuick,
			Quick:  Quick{Generator: "pesel", Seed: "for-the-picture", HowMany: "10"},
		},
		{
			Name: "quick-agreed",
			Purpose: "the same value bound to a gender and a date of birth, which the " +
				"first six digits and the tenth one carry",
			Screen: screenQuick,
			Quick: Quick{Generator: "pesel", Gender: "female", Born: "1980-05-05",
				Seed: "for-the-picture"},
		},
		{
			Name: "quick-plain",
			Purpose: "a value that takes account of neither field, where neither field " +
				"is on screen rather than sitting there doing nothing",
			Screen: screenQuick,
			// An identifier that reads neither field in any locale.
			Quick: Quick{Generator: "ssn", Seed: "for-the-picture"},
		},
		{
			// 🔴 Every other state here names a seed somebody types, so that a
			// picture is the same picture tomorrow, and none of them showed
			// what the window opens with: a seed the screen drew itself. It was
			// thirty two characters in a field showing about seventeen until
			// 2026-12-07 (UX-GUI-020), and sixteen now, shown whole. A seed
			// longer than its field draws no scroll bar, which the guard beside
			// parts.Field holds (DEC-335).
			Name:    "quick-seed-drawn",
			Purpose: "a seed of the length the screen draws for itself, which its field shows whole",
			Screen:  screenQuick,
			Quick:   Quick{Generator: "ssn", Seed: "5e7932cfa01177e5"},
		},
	}
}

// quickStatesOfAScheme are that screen beside a kind whose panel says something
// no other kind makes it say.
func quickStatesOfAScheme() []State {
	return []State{
		{
			Name: "quick-country",
			Purpose: "a scheme of no one country that produces values for one, which " +
				"the panel beside them names under Generated for (DEC-281)",
			Screen: screenQuick,
			Quick:  Quick{Generator: "iban", Seed: "for-the-picture"},
		},
		{
			// The widest values this screen shows and the one mask that breaks
			// over two lines. Both pushed the panel past the right edge of the
			// window on the day the kind arrived, and no state stood here to
			// show it (B-435).
			Name: "quick-uuid",
			Purpose: "the widest values this screen shows, beside a panel whose mask goes on " +
				"two lines and whose scheme nobody issues values from",
			Screen: screenQuick,
			Quick:  Quick{Generator: "uuid", Seed: "for-the-picture"},
		},
		{
			// The first scheme whose places hold two different things. Its
			// series is always letters, and until 2026-12-09 the panel could
			// only call the nine places letters or digits (B-456).
			Name: "quick-id-card",
			Purpose: "a mask of letters and then digits, which the panel says as " +
				"3 letters and 6 digits rather than as one count",
			Screen: screenQuick,
			Quick:  Quick{Generator: "pl_id_card", Seed: "for-the-picture"},
		},
		{
			// The first scheme whose every value is a test value, the third
			// answer the panel gives beside a harbour and no issuer, and the
			// first with two forms holding more than one thing.
			Name: "quick-bic",
			Purpose: "a kind of test values only, with two forms the panel says as " +
				"6 letters and 2 or 5 letters or digits",
			Screen: screenQuick,
			Quick:  Quick{Generator: "bic", Seed: "for-the-picture"},
		},
		{
			// The first scheme of public codes, the fourth answer the panel
			// gives beside a harbour, no issuer and test values only, and the
			// first scheme whose column is text rather than an identifier
			// (DEC-375).
			Name: "quick-currency",
			Purpose: "a scheme of public codes, with a mask of 3 letters, no check digit and " +
				"the answer that a code names nobody",
			Screen: screenQuick,
			Quick:  Quick{Generator: "currency", Seed: "for-the-picture"},
		},
	}
}

// quickStatesOfWaiting are that screen while values are worked out and after
// somebody stopped it. Values of some kinds take long enough to wait for
// (DEC-368).
func quickStatesOfWaiting() []State {
	return []State{
		{
			Name: "quick-working",
			Purpose: "Again pressed and the values not ready a quarter of a second later: Stop " +
				"in place of Generate, the count of values ready, the values from before still there",
			Screen: screenQuick,
			Quick:  Quick{Generator: "pesel", Seed: "for-the-picture", HowMany: "10", Working: true},
		},
		{
			Name: "quick-stopped",
			Purpose: "Stop pressed while values were still coming: Generate back in its place " +
				"and the values from before, said to be from before",
			Screen: screenQuick,
			Quick:  Quick{Generator: "pesel", Seed: "for-the-picture", HowMany: "10", Stopped: true},
		},
	}
}

// quickStatesOfARefusal are that screen saying why it produced nothing.
func quickStatesOfARefusal() []State {
	return []State{
		{
			Name: "quick-unavailable",
			Purpose: "a value this build carries no data for in the locale chosen, which " +
				"is a refusal about this build rather than about what was typed",
			Screen: screenQuick,
			// The postal code of pl-PL since 2026-11-12, when the city of en-US
			// got its data (DEC-278). The last kind lacking data in a locale.
			Quick: Quick{Generator: "postal_code", Locale: "pl-PL", Seed: "for-the-picture"},
		},
		{
			Name: "quick-refused",
			Purpose: "a date of birth nobody can read, refused beside the values of the " +
				"request before it, which stay and are said to be from before",
			Screen: screenQuick,
			Quick:  Quick{Generator: "pesel", Born: "05-05-1980", Seed: "for-the-picture"},
		},
		{
			Name: "quick-count-typed",
			Purpose: "a count Generate would refuse, typed and not yet pressed: the field turns red " +
				"at once and keeps the mark of the keyboard inside the red edge (B-363)",
			Screen: screenQuick,
			Quick:  Quick{Generator: "pesel", Seed: "for-the-picture"},
			// Stop 8 is the count field, from tools/klawiatura. End and two
			// deletions clear the ten the screen opens on, wherever the caret
			// arrived, and the nought is what is left.
			Keyboard: Keyboard{Tabs: 8,
				Keys:  []fyne.KeyName{fyne.KeyEnd, fyne.KeyBackspace, fyne.KeyBackspace},
				Typed: "0"},
		},
	}
}

// quickStatesOfTheKeyboard are the same screen with the keyboard somewhere on
// it, kept apart for the reason the screen next door keeps its own apart: they
// answer a different question and the list of them grows on its own.
func quickStatesOfTheKeyboard() []State {
	return []State{
		{
			Name: "quick-focus-list",
			// 🔴 The list of KINDS, which is the first control here, and the
			// wording said "the list of values" until 2026-09-09.
			//
			// That was a name describing something else on the same screen, and
			// it went unnoticed because the pattern records whatever happened
			// rather than what the name promised. It mattered from the day the
			// card of values gained a keyboard stop of its own: there are now
			// two things somebody could mean by the list, and this state is the
			// other one. The stop for the values is fourteen, from
			// tools/klawiatura, and nothing photographs it yet.
			Purpose:  "the keyboard on the list of kinds, which is the first control here",
			Screen:   screenQuick,
			Quick:    Quick{Generator: "pesel", Seed: "for-the-picture"},
			Keyboard: Keyboard{Tabs: 7},
		},
		{
			Name:    "quick-focus-copy",
			Purpose: "the keyboard on the button that puts the value in the clipboard",
			Screen:  screenQuick,
			Quick:   Quick{Generator: "pesel", Seed: "for-the-picture"},
			// 🔴 Twelve rather than eleven since the count arrived, because the
			// list of how many stands second and every stop after it moved by
			// one. Taken from tools/klawiatura rather than counted here: at
			// eleven the keyboard landed on the seed field, which marks focus
			// with a border rather than a fill, so the stored tree simply lost
			// its focus fill and the pattern would have blessed that as the
			// picture of a focused button.
			//
			// 🔴 Thirteen rather than twelve since DEC-235, because Generate
			// stands after the seed and before the buttons over the card, so
			// every stop after it moved by one. Taken from tools/klawiatura
			// again rather than counted here, for the reason above: at twelve
			// the keyboard now lands on Generate, and the pattern would have
			// blessed a picture of the wrong button under this name.
			//
			// 🔴 Twelve since B-367, because the choice of locale left the row
			// beside a PESEL, which is the same in every locale. From
			// tools/klawiatura again.
			Keyboard: Keyboard{Tabs: 13},
		},
		{
			Name: "quick-focus-generate",
			// The one action this screen is for gets a state of its own, for
			// the reason every other primary action on this window has one: a
			// filled button marks focus with a ring drawn INSIDE it, and that
			// ring is a thing only a picture can check.
			Purpose: "the keyboard on the button that produces, which is the one action this screen is for",
			Screen:  screenQuick,
			Quick:   Quick{Generator: "pesel", Seed: "for-the-picture"},
			// Stop 10 from tools/klawiatura: Generate follows the seed, and the
			// gender and the date of birth stand after it (UX-GUI-019).
			Keyboard: Keyboard{Tabs: 10},
		},
	}
}

// quickStatesOfThePanel are the panel a kind is picked from, in each state a
// person can put it in from the keyboard (DEC-244).
//
// # Why five pictures of one panel
//
// Each shows something none of the others can. The panel as it opens, with the
// chosen kind marked and the keyboard on it. The keyboard moved onto a kind
// that is not chosen, which is the one state where the mark and the outline
// stand on different rows. A filter that leaves three rows under one heading
// and hides the other headings. A filter that leaves nothing, which is the
// state a list quietly goes blank in unless a sentence is put there. And the
// flat panel the locale chooser opens, which has no field and no foot.
//
// Every one of them opens the panel with Enter on a Tab count from
// tools/klawiatura, for the reason the states above do: the count is the only
// thing that names a control, and the walk is what says when it moves.
func quickStatesOfThePanel() []State {
	pesel := Quick{Generator: "pesel", Seed: "for-the-picture"}
	return []State{
		{
			Name:     "quick-kind-open",
			Purpose:  "the panel of kinds as it opens, with the chosen kind marked and the keyboard on it",
			Screen:   screenQuick,
			Quick:    pesel,
			Keyboard: Keyboard{Tabs: 7, Keys: []fyne.KeyName{fyne.KeyReturn}},
		},
		{
			Name:     "quick-kind-walked",
			Purpose:  "the keyboard moved two kinds down from the chosen one, so the mark and the outline stand apart",
			Screen:   screenQuick,
			Quick:    pesel,
			Keyboard: Keyboard{Tabs: 7, Keys: []fyne.KeyName{fyne.KeyReturn, fyne.KeyDown, fyne.KeyDown}},
		},
		{
			Name:     "quick-kind-filtered",
			Purpose:  "a filter typed into the panel, leaving the Polish kinds under their heading and nothing else",
			Screen:   screenQuick,
			Quick:    pesel,
			Keyboard: Keyboard{Tabs: 7, Keys: []fyne.KeyName{fyne.KeyReturn}, Typed: "pol"},
		},
		{
			Name:     "quick-kind-nothing",
			Purpose:  "a filter nothing matches, which the panel says in a sentence rather than by going blank",
			Screen:   screenQuick,
			Quick:    pesel,
			Keyboard: Keyboard{Tabs: 7, Keys: []fyne.KeyName{fyne.KeyReturn}, Typed: "zzz"},
		},
		{
			Name:    "quick-locale-open",
			Purpose: "the flat panel a short list opens, with no field and no foot, so the two shapes can be compared",
			Screen:  screenQuick,
			// A first name rather than the PESEL of the states above, because
			// the choice of locale stands only beside a kind it changes (B-367).
			// Stop 11, from tools/klawiatura: the locale stands after Generate
			// (UX-GUI-019), and at 9 Enter lands on the seed field instead.
			Quick:    Quick{Generator: "first_name", Seed: "for-the-picture"},
			Keyboard: Keyboard{Tabs: 11, Keys: []fyne.KeyName{fyne.KeyReturn}},
		},
	}
}

// quickStatesOfThePointer are the states a MOUSE puts this screen into.
//
// # 🔴 Why there were none until 2026-09-09, and what that hid
//
// Because the controls had nothing to show. They stopped answering the pointer
// the day they took their drawing off the toolkit, and no picture in this
// repository had a mouse in it, so neither absence could reveal the other.
// Measured on the real binary: a window with the pointer over a sidebar item
// was identical, to the last of 1,965,600 pixels, to one with the pointer in
// empty space. The owner saw it by using the program.
//
// # Why seven, and why these seven
//
// One per thing that cannot be seen in any of the others, rather than one per
// control. The rule for the ordinary controls is a single function - the ground
// a pointer gives a control and the edge that ground needs - so photographing
// every button under a pointer would be photographing one rule five times.
//
// What differs between them is what each control has to say it WITH:
//
//   - the sidebar item has no edge in any state, so its ground is the only
//     signal it owns, and the step from hovered to pressed is the smallest
//     measurement in this whole system at 1.131 (1.159 on the warm ladder
//     before 2026-09-24, so the graphite made it smaller still).
//   - the item of the screen that is open keeps its tint under the pointer
//     rather than turning the grey of any other item, which no picture of
//     another item can show.
//   - the quiet button has an edge, and pressing is the one state where that
//     edge moves, because the resting one measures 2.68 on the ground pressing
//     gives it.
//   - the chooser has a ground of its own at rest, so its step under a pointer
//     is smaller than a button's: 1.174 where a button on the window gets 1.459
//     (1.237 and 1.451 on the warm ladder).
//   - the filled button is a different rule entirely. It is the one control
//     whose whole FILL moves, down the accent ladder so the white label stays
//     readable, and it needs both of its touched states because they are two
//     different fills. Until 2026-09-24 this line said its ink moved with the
//     ground, which stopped being true on 2026-09-09 when the fill turned to
//     go down rather than up.
//
// So three of the seven are a state held down and four are a pointer resting,
// and the pairing is not symmetric on purpose: a control is photographed
// pressed only where pressing shows something hovering does not.
//
// Every count of tabs below comes from tools/klawiatura on this exact state,
// never from counting the controls here. Every one of them will move the next
// time this screen gains or loses a control, and the walk is the only thing
// that says so.
func quickStatesOfThePointer() []State {
	return append(quickStatesOfThePointerOnTheColumn(), quickStatesOfThePointerOnAControl()...)
}

// quickStatesOfThePointerOnTheColumn are the three pictures of the column of
// screens under a pointer.
func quickStatesOfThePointerOnTheColumn() []State {
	return []State{
		{
			Name: "quick-pointer-sidebar",
			Purpose: "the pointer on the column of screens, which draws no edge in any state " +
				"and so has only its ground to answer with",
			Screen: screenQuick,
			Quick:  Quick{Seed: "for-the-picture"},
			// 🔴 The SECOND item and not the first, which was chosen after
			// looking at the first. Item one is the screen already open, so it
			// rests on bg.current rather than on nothing, and the step a
			// pointer gives it is 1.131 where the same step on any other item
			// is 1.357. That is a real difference and it is left alone: the
			// item a person hovers in order to click is one of the others, and
			// clicking the open one does nothing at all, so a quieter answer
			// there is honest rather than broken.
			//
			// What it cost was stated here: nothing photographed the open item
			// under a pointer, so nothing would notice if that step broke. On
			// 2026-09-24 it broke in a way no number here predicted - the step
			// stayed, the tint went, because the pointer's grey covered the
			// open screen's blue - and the live window found it. The state
			// after this one photographs it now.
			Pointer: Pointer{Tabs: 2},
		},
		{
			Name: "quick-pointer-sidebar-current",
			Purpose: "the pointer on the item of the screen that is open, which keeps its tint " +
				"under the pointer rather than turning the grey of any other item",
			Screen:  screenQuick,
			Quick:   Quick{Seed: "for-the-picture"},
			Pointer: Pointer{Tabs: 1},
		},
		{
			Name: "quick-pointer-sidebar-pressed",
			Purpose: "that same item held down, which is the smallest difference this system asks " +
				"anybody to see and therefore the one worth a picture",
			Screen:  screenQuick,
			Quick:   Quick{Seed: "for-the-picture"},
			Pointer: Pointer{Tabs: 2, Pressed: true},
		},
	}
}

// quickStatesOfThePointerOnAControl are the pictures of the controls of the
// screen itself under a pointer: the chooser, the quiet button and the filled
// one.
func quickStatesOfThePointerOnAControl() []State {
	return []State{
		{
			Name: "quick-pointer-chooser",
			Purpose: "the pointer on a chooser, which already has a ground at rest and so moves " +
				"less under one than a button does",
			Screen:  screenQuick,
			Quick:   Quick{Seed: "for-the-picture"},
			Pointer: Pointer{Tabs: 7},
		},
		{
			Name: "quick-pointer-quiet-pressed",
			Purpose: "a quiet button held down, which is the only state where the edge of a control " +
				"moves rather than its ground",
			Screen:  screenQuick,
			Quick:   Quick{Seed: "for-the-picture"},
			Pointer: Pointer{Tabs: 11, Pressed: true},
		},
		{
			Name: "quick-pointer-primary",
			Purpose: "the pointer on the one action this screen is for, which is the only control " +
				"here whose label changes colour with its fill",
			Screen:  screenQuick,
			Quick:   Quick{Seed: "for-the-picture"},
			Pointer: Pointer{Tabs: 10},
		},
		{
			Name: "quick-pointer-primary-pressed",
			Purpose: "that same action held down, on the third and last fill the accent ladder " +
				"offers a button that has to carry a label",
			Screen:  screenQuick,
			Quick:   Quick{Seed: "for-the-picture"},
			Pointer: Pointer{Tabs: 10, Pressed: true},
		},
	}
}
