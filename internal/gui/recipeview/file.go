package recipeview

import (
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/recipefile"
	"github.com/donislawdev/qadatagenerator/internal/draft"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// The recipe as a file: opened into the field, saved out of it, and not lost
// when the window closes (DEC-342, piece 8a).
//
// # Why this exists
//
// The screen says a recipe is a file kept beside the tests, and until
// 2026-11-25 it could neither open one nor write one. A recipe somebody built
// here reached a file only through the clipboard, and the cross took it away
// without a word. The window keeps nothing of a recipe between runs, because
// About promises that it keeps the size of the window and a folder and nothing
// else, so the answer is the file itself and a question before it is lost.
//
// # What a save may never do
//
// Leave the file half written. The bytes go to a temporary file beside it and
// reach the name by one rename (store.Replace), so a save that fails leaves the
// file as it was and the recipe still on the screen.
//
// The chooser of Save as answers with a path and creates nothing (DEC-351), and
// that is what keeps a file that is there as it was until the new one stands in
// its place. A chooser handing over a file it opened for writing would have
// emptied it already, before anything was written.

// recipeFile is the file of the recipe on the screen: which one it is, whether
// what is in the field is what it holds, and the ways to open and save one.
type recipeFile struct {
	text i18n.Catalogue
	work background.Work
	// picker asks for the file, and asking holds the question asked over the
	// window.
	picker pick.Picker
	asking parts.Asking
	// editor is the field holding the recipe.
	editor *parts.Editor
	// changed is told when another file, or another state of it, is the one on the
	// screen, and stop ends a run, which somebody closing the window during a save
	// asks for.
	changed, stop func()
	// sends is told where the records of a recipe made from the description of
	// an API go (api.go).
	sends func(draft.Draft)
	// choosing is the last question about an operation, for a test to choose in.
	choosing *apiQuestion

	// kept is the file as it was opened or last saved, which is what is compared
	// with the field to say whether anything is unsaved. Empty for a recipe never
	// saved.
	kept recipefile.Opened
	// opening is the file being read, saving says a save is going on and
	// savingText is what it writes.
	opening    string
	saving     bool
	savingText string
	// reads is the queue the reads of files go through, apart from the checks, so
	// that a file chosen twice in a row is read once.
	reads *background.Latest

	openButton, saveButton, saveAsButton *parts.Button
	name                                 *widget.Label
}

// buildFile makes the three buttons and the line naming the file, once, for the
// reason the settings are: a control rebuilt under somebody loses the keyboard.
//
// None of the three is ever disabled. A button that went grey once a file was
// saved would take the keyboard standing on it to the top of the screen, which
// is what the handover of a run exists to avoid, and the line beside them
// already says whether there is anything to save.
func (v *View) buildFile(window fyne.Window) {
	f := &recipeFile{
		text: v.text, work: v.work, picker: v.picker, asking: parts.AskingOver(window),
		editor: v.editor, changed: v.drawCommand, stop: v.Stop, sends: v.sendTo,
		reads: background.NewLatest(v.work.Read),
		// The name of the file is cut rather than folded, so a long one gives
		// up its end rather than widening the column it stands in.
		name: paint.Cut(""),
	}
	f.openButton = parts.NewButton(v.text.T(i18n.RecipeOpen), f.chooseToOpen)
	f.saveButton = parts.NewButton(v.text.T(i18n.RecipeSave), func() { f.save(nil) })
	f.saveAsButton = parts.NewButton(v.text.T(i18n.RecipeSaveAs), func() { f.chooseToSave(nil) })
	// Ctrl+S in the field, where a person writing a recipe presses it. The
	// toolkit hands a shortcut to the field holding the keyboard and to nothing
	// else, so a shortcut of the window would not hear it there.
	v.editor.OnSave = func() { f.save(nil) }
	if v.work.AskFirst != nil {
		v.work.AskFirst(f.keepFirst)
	}
	v.file = f
}

// Dropped takes a file dropped onto the window while this screen is open.
func (v *View) Dropped(files []fyne.URI) { v.file.dropped(files) }

// Took puts a recipe read from a file on the screen. Exported for the stored
// pictures, which reach a screen holding a file without a disk, by handing over
// what a read would have answered.
func (v *View) Took(opened recipefile.Opened) { v.file.took(opened) }

// heading is the heading of the first step with the three buttons at its
// far end, and under the words of the heading the name of the file the recipe
// came from and whether it is saved.
//
// # Why the name has a line of its own
//
// It stood between the heading and the buttons first, and the render of
// 2026-11-25 cut it to two letters at the size the window opens at: the three
// buttons and the heading take 360 of the 410 units the column has. A line
// under the heading costs the editor one line of height and lets the name have
// the whole width of the column.
//
// The line is there in every state, empty when there is nothing to name, so
// that the editor under it does not move when a recipe is first typed.
func (f *recipeFile) heading(step fyne.CanvasObject) fyne.CanvasObject {
	actions := paint.Row(palette.NameStepRelated,
		f.openButton.OnScreen(), f.saveButton.OnScreen(), f.saveAsButton.OnScreen())
	words := paint.Middle(step)
	heading := container.New(layout.NewBorderLayout(nil, nil, words, actions), words, actions)
	// The words of a label stand one hairline in from its edge, and the words
	// of the heading one tight step past the disc, so the line is moved in by
	// the difference to start under them.
	inset := palette.StepDisc + palette.StepOf(palette.NameStepTight) - palette.StepOf(palette.NameStepHairline)
	name := paint.Lead(paint.Space(inset, 0), f.name)
	return container.New(layout.NewVBoxLayout(), heading, name)
}

// draw says which file the recipe on the screen is, and whether what is on
// the screen is what the file holds.
func (f *recipeFile) draw() {
	f.name.SetText(f.says())
}

// says is the line beside the heading. Nothing at all on an empty screen
// that came from no file, where there is nothing to name and nothing to lose.
func (f *recipeFile) says() string {
	name := filepath.Base(f.kept.Path)
	switch {
	case f.opening != "":
		return f.text.T(i18n.RecipeFileOpening) + " " + filepath.Base(f.opening)
	case f.saving:
		return f.text.T(i18n.RecipeFileSaving)
	case f.kept.Path == "" && f.editor.Text == "":
		return ""
	case f.kept.Path == "":
		return f.text.T(i18n.RecipeFileNone)
	case f.unsaved():
		return name + " (" + f.text.T(i18n.RecipeFileChanged) + ")"
	}
	return name
}

// unsaved reports whether the recipe on the screen holds something no file
// does: text never saved, or changes made since the file was opened or saved.
// Text on its way to the disk in a save going on is not counted, because the
// save is already keeping it.
func (f *recipeFile) unsaved() bool {
	text := f.editor.Text
	if f.saving && text == f.savingText {
		return false
	}
	return text != f.kept.Text
}

// asked is the question the screen is waiting for an answer to, or nothing, so
// that a test can answer it the way a person would. A screen with no window
// behind it asks without showing anything, which is how its questions are
// answered in a test.
func (f *recipeFile) asked() *parts.Question { return f.asking.Open() }

// open reads a file into the field, off the thread that draws.
//
// It does not ask about the recipe on the screen, which the button does before
// calling this and a drop does once its file is read (dropped).
func (f *recipeFile) open(path string) { f.read(path, func(put func()) { put() }) }

// read reads a file and hands place the way to put it in the field. The
// description of an API is a file like any other to the person holding it, so
// one opened here is made into a recipe rather than refused as a broken one.
func (f *recipeFile) read(path string, place func(put func())) {
	f.away(path, i18n.RecipeNotOpened, func() (func(), error) {
		if found, isAPI, err := findAPI(path); isAPI || err != nil {
			return func() { f.askOperation(found, place) }, err
		}
		opened, err := recipefile.Read(path)
		return func() { place(func() { f.took(opened) }) }, err
	})
}

// away does the work on a file off the thread that draws, with the line beside
// the heading naming it meanwhile, and carries out what the work answers with.
// Work that fails is said under the title given, and changes nothing else.
//
// 🔴 It goes to a place of work for the reason the check does: a file can be on
// a share that answers slowly or a pipe that never answers, and the window has
// to go on answering meanwhile.
func (f *recipeFile) away(path string, failed i18n.Key, work func() (func(), error)) {
	f.opening = path
	f.draw()
	ended := func(then func()) func() {
		return func() {
			f.opening = ""
			f.draw()
			then()
		}
	}
	refused := func(err error) func() { return ended(func() { f.tell(failed, fault.Says(err)) }) }
	f.reads.Ask(func(*background.Stopper) func() {
		then, err := work()
		if err != nil {
			return refused(err)
		}
		return ended(then)
	}, refused)
}

// took puts a recipe read from a file on the screen and remembers the file.
//
// The file is remembered BEFORE the text goes in, because putting the text in
// judges it and draws the line beside the heading, which must then say saved
// rather than changed.
func (f *recipeFile) took(opened recipefile.Opened) { f.put(opened, opened.Text) }

func (f *recipeFile) put(kept recipefile.Opened, text string) {
	f.kept = kept
	f.editor.SetText(text)
	f.draw()
	f.changed()
	focusOn(f.editor)
}

// dropped takes a file dropped onto the window while this screen is open.
//
// Only the first, as on the take screen. Any file is taken, whatever its name
// ends in, because the command line reads a recipe from any path and a file
// that is not a recipe is said so by the check, in the card, as for one typed.
//
// # Why the file is read before the recipe on the screen is asked about
//
// The whole window takes a drop, so a folder or a file dropped on the way to
// another program lands here as easily as a recipe. Asked about first, the
// person was asked whether to save the recipe or lose it for a drop that could
// never be opened, and then told it was a folder. Read first, a drop that
// cannot be opened is only told about, and the question comes only for a file
// that would take the field.
//
// A question still open when the read answers is one the person is answering,
// about closing the window or about a save, and the drop gives way to it.
func (f *recipeFile) dropped(dropped []fyne.URI) {
	if len(dropped) == 0 || f.busy() {
		return
	}
	f.read(dropped[0].Path(), f.orKeep)
}

// orKeep puts something in the field once the recipe there is saved or let go.
func (f *recipeFile) orKeep(put func()) {
	if !f.busy() {
		f.keepFirst(put, func() {
			// Nothing was put in the field yet, so there is nothing to take back.
		})
	}
}

// busy reports a question waiting for an answer or a save going on, which
// whatever has just been read gives way to.
func (f *recipeFile) busy() bool { return f.asked() != nil || f.saving }

// chooseToOpen asks about the recipe on the screen, then for a file.
func (f *recipeFile) chooseToOpen() {
	if f.asked() != nil {
		return
	}
	f.keepFirst(func() {
		f.picker.Pick(pick.Ask{Kind: pick.File, Title: f.text.T(i18n.PickRecipeTitle),
			Sorts: []pick.Sort{pick.Recipes(f.text), pick.Descriptions(f.text)}, In: f.besideTheFile()}, func(path string, err error) {
			if err != nil {
				f.tell(i18n.RecipeNotOpened, fault.Says(err))
				return
			}
			// Nothing chosen is a person changing their mind.
			if path != "" {
				f.open(path)
			}
		})
	}, func() {})
}

// save writes the recipe on the screen into the file it came from, or asks
// where when it came from none. done hears whether it was saved, and may be
// nothing.
//
// A file somebody else changed on the disk since it was opened here is asked
// about before it is replaced, because the save would throw their change away.
func (f *recipeFile) save(done func(saved bool)) {
	// A question answering with Save has already let go of itself, so a
	// question still standing here is somebody pressing the button behind it.
	if f.saving || f.asked() != nil {
		finish(done, false)
		return
	}
	if f.kept.Path == "" {
		f.chooseToSave(done)
		return
	}
	f.saveInto(f.kept.Path, false, done)
}

// chooseToSave asks for a file to save into, then saves.
//
// The chooser answers with a path and creates nothing, so a file that is there
// stays as it was until the save has written the new one beside it and put it
// in its place (DEC-351). A person who agreed in the chooser to replace it is
// not asked again.
func (f *recipeFile) chooseToSave(done func(saved bool)) {
	if f.saving {
		finish(done, false)
		return
	}
	name := f.text.T(i18n.RecipeCommandFile)
	if f.kept.Path != "" {
		name = filepath.Base(f.kept.Path)
	}
	asked := f.picker.Pick(pick.Ask{Kind: pick.NewFile, Title: f.text.T(i18n.PickSaveAsTitle),
		Sorts: []pick.Sort{pick.Recipes(f.text)}, In: f.besideTheFile(), Name: name},
		func(path string, err error) {
			switch {
			case err != nil:
				f.tell(i18n.RecipeNotSaved, fault.Says(err))
				finish(done, false)
			case path == "":
				finish(done, false)
			default:
				f.saveInto(path, true, done)
			}
		})
	// A chooser that asks nothing, with no window behind the screen or with
	// another question already open, still owes the caller an answer: the
	// window waiting to close on it would otherwise wait for ever.
	if !asked {
		finish(done, false)
	}
}

// besideTheFile is the folder of the file on the screen, where the next file is
// looked for, or nothing when the recipe came from no file.
func (f *recipeFile) besideTheFile() string {
	if f.kept.Path == "" {
		return ""
	}
	return filepath.Dir(f.kept.Path)
}

// saveInto saves the recipe on the screen into a file, off the thread that draws,
// holding the window open until it has finished.
//
// chosen says the person picked this file in the save dialog just now, and
// agreed there to replace it if it was there, so it is not asked about again.
func (f *recipeFile) saveInto(path string, chosen bool, done func(saved bool)) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}
	text, form, stamp := f.editor.Text, f.kept.Form, f.kept.Stamp
	samePlace := absolute == f.kept.Path
	f.saving, f.savingText = true, text
	f.draw()
	letGo := f.work.HoldWindow(f.stop)
	f.work.Read(func() func() {
		if !chosen && samePlace && recipefile.Changed(absolute, stamp) {
			return func() {
				f.saved(letGo)
				f.askToReplace(absolute, done)
			}
		}
		written, err := recipefile.Write(absolute, text, form)
		return func() {
			f.saved(letGo)
			if err != nil {
				f.tell(i18n.RecipeNotSaved, fault.Says(err))
				finish(done, false)
				return
			}
			f.kept = recipefile.Opened{Path: absolute, Text: text, Form: form, Stamp: written}
			f.draw()
			f.changed()
			finish(done, true)
		}
	}, func(err error) func() {
		return func() {
			f.saved(letGo)
			f.tell(i18n.RecipeNotSaved, fault.Says(err))
			finish(done, false)
		}
	})
}

// saved ends a save on the screen and lets go of the window held for it.
func (f *recipeFile) saved(letGo func()) {
	f.saving, f.savingText = false, ""
	letGo()
	f.draw()
}

// askToReplace asks whether a file changed on the disk behind the window may be
// replaced by the recipe on the screen.
func (f *recipeFile) askToReplace(path string, done func(saved bool)) {
	f.ask(i18n.RecipeChangedTitle, filepath.Base(path)+" "+f.text.T(i18n.RecipeChangedOnDisk),
		parts.Reply{Words: f.text.T(i18n.ToolkitCancel), Do: func() { finish(done, false) }},
		parts.Reply{Words: f.text.T(i18n.RecipeReplaceFile), Do: func() { f.saveInto(path, true, done) }})
}

// keepFirst goes on at once when nothing on the screen would be lost, and asks
// first when something would: save it, let it go, or stay. It is what the cross
// of the window asks through, and what opening another file asks before it
// takes the field.
//
// stay is called when the person keeps the recipe, by cancelling or because
// the save they chose did not happen, so the window knows not to go.
func (f *recipeFile) keepFirst(goOn, stay func()) {
	if !f.unsaved() {
		goOn()
		return
	}
	sentence := f.text.T(i18n.RecipeKeepUntitled)
	if f.kept.Path != "" {
		sentence = filepath.Base(f.kept.Path) + " " + f.text.T(i18n.RecipeKeepChanged)
	}
	f.ask(i18n.RecipeKeepTitle, sentence,
		parts.Reply{Words: f.text.T(i18n.ToolkitCancel), Do: stay},
		parts.Reply{Words: f.text.T(i18n.RecipeKeepDiscard), Do: goOn},
		parts.Reply{Words: f.text.T(i18n.RecipeSave), Do: func() {
			f.save(func(saved bool) {
				if saved {
					goOn()
					return
				}
				stay()
			})
		}})
}

// tell says that something did not happen, and why, with one answer.
func (f *recipeFile) tell(title i18n.Key, why string) {
	f.ask(title, why, parts.Reply{Words: f.text.T(i18n.ToolkitOK)})
}

// ask puts a question over the window, or keeps it for a test to answer when
// there is no window.
func (f *recipeFile) ask(title i18n.Key, sentence string, replies ...parts.Reply) {
	f.asking.Ask(f.text.T(title), sentence, replies...)
}

// finish tells whoever waits on a save how it ended, when anybody does.
func finish(done func(saved bool), saved bool) {
	if done != nil {
		done(saved)
	}
}

// focusOn puts the keyboard in the field, after starting from the example
// and after opening a file, because editing what has just arrived is what
// comes next. The toolkit clears focus on a tap of its own accord, so this is
// not taking the keyboard from somebody, it is giving it somewhere to be.
func focusOn(editor *parts.Editor) { parts.GiveKeyboard(editor, editor) }
