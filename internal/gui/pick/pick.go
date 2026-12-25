// Package pick is the one place the window asks a person for a file or a
// folder (DEC-351).
//
// # Why one place
//
// The window asked in seven places, each of them calling the toolkit's dialog
// its own way: the file to damage and the folder to write into, the manifest
// and the response, the recipe to open and to save, and the report on About.
// A change to how a file is chosen was seven changes. A screen now says what it
// asks for, in an Ask, and hears back a path. What the person sees is decided
// here, once.
//
// # What a person sees
//
// The chooser of the system, where this package has one for the system it was
// built for: the dialog every other program on that computer opens, with its
// places, its recent folders, a field to type or paste a path into and the
// question before a file is replaced. It speaks the language of the system
// rather than the window's, which DEC-351 accepts. Where this package has none,
// or the system does not answer, the toolkit's dialog, as large as the window
// allows, and for a file to write a dialog of this window's own (fallback.go).
//
// # What it never does
//
// Open or create the file chosen. A chooser that hands back an open file, as
// the toolkit's does, has already created a file to write by the time anybody
// knows its name, and creating a file that is there empties it (DEC-351). Here
// a chooser answers with a path, and whoever asked reads or writes it the way
// it always does, a write going through a temporary file and one rename.
package pick

import (
	"path/filepath"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/kept"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
)

// Kind is what a person is asked to choose.
type Kind int

const (
	// File is a file that is there, to be read.
	File Kind = iota
	// Folder is a folder that is there.
	Folder
	// NewFile is a file to write, which may be there already. A path
	// answered for it means the person agreed to replace what is there.
	NewFile
)

// Sort is one kind of file a chooser can show on its own, as the list of
// kinds every system chooser offers under the list of files.
type Sort struct {
	// Name is what the person reads in the list, already in their language.
	Name string
	// Patterns are the names it shows, as "*.csv". Case does not matter on
	// a system where names do not.
	Patterns []string
}

// namedJSON is the name of a file of JSON, which three of the kinds below take.
const namedJSON = "*.json"

// The kinds of file the screens offer first. The patterns stand here once,
// beside the words the person reads for them, so that a screen asks for a kind
// by its meaning and no two screens can disagree on what a recipe is called.
//
// Text is what Damage a file reads: any separator, so the names of the three
// spellings of a file of columns. Recipes are what the command line is
// usually given, JSON is what a manifest is written as, and Answers are the two
// ways to write what an application did.
func Text(text i18n.Catalogue) Sort {
	return Sort{Name: text.T(i18n.PickSortText), Patterns: []string{"*.csv", "*.tsv", "*.txt"}}
}

// Recipes is the kind a recipe file is.
func Recipes(text i18n.Catalogue) Sort {
	return Sort{Name: text.T(i18n.PickSortRecipe), Patterns: []string{"*.yaml", "*.yml"}}
}

// Descriptions is the kind the description of an API is.
func Descriptions(text i18n.Catalogue) Sort {
	return Sort{Name: text.T(i18n.PickSortAPI), Patterns: []string{"*.yaml", "*.yml", namedJSON}}
}

// JSON is the kind a manifest is.
func JSON(text i18n.Catalogue) Sort {
	return Sort{Name: text.T(i18n.PickSortJSON), Patterns: []string{namedJSON}}
}

// JUnit is the kind a test report for a CI server is.
func JUnit(text i18n.Catalogue) Sort {
	return Sort{Name: text.T(i18n.PickSortJUnit), Patterns: []string{"*.xml"}}
}

// Answers is the kind the response of an application is.
func Answers(text i18n.Catalogue) Sort {
	return Sort{Name: text.T(i18n.PickSortAnswers), Patterns: []string{namedJSON, "*.csv", "*.tsv"}}
}

// Ask is one question for a path.
type Ask struct {
	Kind Kind
	// Title is what the chooser says it is for, already in the person's
	// language, as "Choose a file to damage".
	Title string
	// Sorts are the kinds of file offered, the first one shown first. The
	// chooser offers every file after them, so a file named in a way the
	// screen did not foresee can still be reached. None means every file.
	Sorts []Sort
	// In is the folder to start in. Empty means the folder a person chose
	// in last, and the system's choice when there is none.
	In string
	// Name is the name offered for a NewFile.
	Name string
}

// Answer hears the path chosen, or nothing when the person changed their mind.
// err is a chooser the system could not show, which is said rather than
// swallowed: a button that did nothing is silence. It is called on the thread
// that draws.
type Answer func(path string, err error)

// Picker asks a person for a path.
//
// One question stands at a time. A second one asked while the first is open
// is not asked, because the first has the person's attention and its answer
// is still coming, and a press that arrives behind a chooser that does not
// block the window would otherwise open a second one over it.
//
// Pick reports whether it asked. When it did not, answered is never called,
// which a caller waiting on the answer has to know: the window closing on a
// save is one.
type Picker interface {
	Pick(ask Ask, answered Answer) bool
}

// On is the chooser of this window.
//
// A window that is not there gives a chooser that never asks, which is what a
// screen built to be read rather than shown has: a test, or a picture.
func On(text i18n.Catalogue, window fyne.Window) Picker {
	if window == nil {
		return nowhere{}
	}
	chooser := &onWindow{text: text}
	chooser.show = func(ask Ask, everything string, answered Answer) {
		if system, ok := systemChooser(text, window); ok {
			system(ask, everything, answered)
			return
		}
		fallback(text, window, ask, answered)
	}
	return chooser
}

// nowhere is the chooser of a screen with no window behind it.
type nowhere struct{}

func (nowhere) Pick(Ask, Answer) bool { return false }

// onWindow asks over a window, through the system's chooser where there is
// one and through the toolkit's where there is not.
type onWindow struct {
	text i18n.Catalogue
	// show puts a question on the screen: the system's chooser when this
	// build has one, which hands the question to the fallback itself when
	// the system does not answer, and the fallback otherwise. A field so
	// that a test can stand in for both and answer when it chooses.
	show func(ask Ask, everything string, answered Answer)
	// asking says a question is open, so that a second one is not.
	asking bool
}

func (o *onWindow) Pick(ask Ask, answered Answer) bool {
	if o.asking {
		return false
	}
	o.asking = true
	// A folder given as a relative path, typed into a field on the screen,
	// says nothing about where it is, so the chooser starts where the last
	// one ended rather than wherever the program was started from.
	if !filepath.IsAbs(ask.In) {
		ask.In = lastFolder()
	}
	everything := o.text.T(i18n.PickEveryFile)
	o.show(ask, everything, func(path string, err error) {
		o.asking = false
		if path != "" {
			remember(ask.Kind, path)
		}
		answered(path, err)
	})
	return true
}

// FolderInto asks for the folder to write into and puts it in the field, starting
// in the folder the field names when that is a whole path.
//
// A field alone would be enough for somebody who knows the path they want, and is
// a poor answer for everybody else. The field stays, because a path pasted from
// somewhere else is the fastest way in for the rest.
func FolderInto(picker Picker, text i18n.Catalogue, field *parts.FieldEntry) {
	picker.Pick(Ask{Kind: Folder, Title: text.T(i18n.PickOutTitle), In: field.Text},
		func(path string, _ error) {
			// A chooser the system could not show leaves the field as it was,
			// where the folder can still be typed.
			if path != "" {
				field.SetText(path)
			}
		})
}

// lastFolder is the folder a person last chose in, kept between runs with the
// size of the window (DEC-325), or nothing.
func lastFolder() string {
	app := fyne.CurrentApp()
	if app == nil {
		return ""
	}
	return app.Preferences().String(kept.FolderKey)
}

// remember keeps the folder of what was chosen, so that the next question
// starts there. For a folder that is the folder itself.
func remember(kind Kind, path string) {
	app := fyne.CurrentApp()
	if app == nil {
		return
	}
	folder := filepath.Dir(path)
	if kind == Folder {
		folder = path
	}
	app.Preferences().SetString(kept.FolderKey, folder)
}
