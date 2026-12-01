package pick

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/storage"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// The chooser of a window whose system has none this package can reach: a
// Linux desktop with no portal answering, and every build before the chooser
// of its system was written.
//
// # What it keeps of the toolkit, and what it does not
//
// A file to read and a folder are chosen in the toolkit's dialog, made as
// large as the window, because it lists, walks and remembers a view and a
// dialog of ours would be a second file browser to keep. What the toolkit's
// dialog does badly stays: it reads a folder on the thread that draws, it says
// nothing about a folder it cannot read, and its list keeps the place it was
// scrolled to when another folder opens (DEC-351, from fyne v2.8.3). It offers
// no kinds of file either: its filter is one list with no entry for every
// file, and a screen that reads any separator would hide files it takes.
//
// A file to write is never chosen there. The toolkit's save dialog creates the
// file before it hands the name over, and creating a file that is there
// empties it, so a save that then fails would leave nothing where somebody's
// file was. It is chosen in a dialog of this window's own instead: a path to
// type, a button for the folder, and the question before a file is replaced.
func fallback(text i18n.Catalogue, window fyne.Window, ask Ask, answered Answer) {
	switch ask.Kind {
	case NewFile:
		s := &saver{text: text, window: window, ask: ask, answered: answered,
			read: background.ReadInBackground}
		s.show(offered(ask), "")
	case Folder:
		chooser := dialog.NewFolderOpen(func(chosen fyne.ListableURI, err error) {
			if err != nil || chosen == nil {
				answered("", err)
				return
			}
			answered(filepath.FromSlash(chosen.Path()), nil)
		}, window)
		dress(chooser, window, ask)
		chooser.Show()
	default:
		chooser := dialog.NewFileOpen(func(chosen fyne.URIReadCloser, err error) {
			if err != nil || chosen == nil {
				answered("", err)
				return
			}
			// Only the name is wanted. The reader is closed at once and its
			// complaint ignored, because nothing was read through it.
			path := filepath.FromSlash(chosen.URI().Path())
			_ = chosen.Close()
			answered(path, nil)
		}, window)
		dress(chooser, window, ask)
		chooser.Show()
	}
}

// dress gives the toolkit's dialog the title, the folder to start in, and the
// size of the window less a margin, where it opens a third as large on its own
// and shows eight folders (UX-GUI-010).
func dress(chooser *dialog.FileDialog, window fyne.Window, ask Ask) {
	if ask.Title != "" {
		chooser.SetTitleText(ask.Title)
	}
	if ask.In != "" {
		if folder, err := storage.ListerForURI(storage.NewFileURI(ask.In)); err == nil {
			chooser.SetLocation(folder)
		}
	}
	chooser.Resize(room(window))
}

// room is the size of the window with a margin all round, which is how large
// a chooser stands over it. The toolkit makes it no smaller than it needs.
func room(window fyne.Window) fyne.Size {
	whole := window.Canvas().Size()
	margin := palette.StepOf(palette.NameStepMajor)
	return fyne.NewSize(whole.Width-margin-margin, whole.Height-margin-margin)
}

// offered is the path a file to write starts as: the name offered, in the
// folder to start in, or in the home folder when there is none.
func offered(ask Ask) string {
	folder := ask.In
	if folder == "" {
		if home, err := os.UserHomeDir(); err == nil {
			folder = home
		}
	}
	if folder == "" {
		return ask.Name
	}
	return filepath.Join(folder, ask.Name)
}

// SaveDialog is the question a file to write is chosen in where the system has
// no chooser, built without a window, which is how the catalogue of controls
// shows it: typed is the path in the field, and problem what is wrong with it,
// or nothing.
func SaveDialog(text i18n.Catalogue, typed, problem string) *parts.Question {
	s := &saver{text: text, answered: func(string, error) {}, read: background.ReadHere}
	s.show(typed, problem)
	return s.shown
}

// saver is the dialog a file to write is chosen in, while it is open.
type saver struct {
	text     i18n.Catalogue
	window   fyne.Window
	ask      Ask
	answered Answer
	// read is where the path is looked at on the disk: off the thread that
	// draws in the window, because the folder may be on a share that answers
	// slowly, and on the asking thread in a test.
	read background.Read
	// shown and where are the question on the screen and its field, for a
	// test to fill in and answer.
	shown *parts.Question
	where *parts.FieldEntry
}

// show puts the dialog over the window with a path in the field, and with a
// sentence saying what was wrong with the last one, when something was.
func (s *saver) show(typed, problem string) {
	s.where = parts.NewFieldEntry()
	s.where.SetText(typed)
	s.where.SetInvalid(problem != "")
	folder := parts.NewButton(s.text.T(i18n.PickSaveFolder), s.chooseFolder)
	folder.ShowIcon(paint.IconFolder)
	body := paint.Trail(paint.FieldLabel(s.text.T(i18n.PickSaveField), parts.Standing(parts.Field(s.where))),
		paint.PadLeft(palette.NameStepRelated, paint.Unlabelled(folder.OnScreen())))
	sentence := s.text.T(i18n.PickSaveWhere)
	if problem != "" {
		sentence = problem
	}
	s.shown = parts.NewQuestionAbout(sentence, body,
		parts.Reply{Words: s.text.T(i18n.ToolkitCancel), Do: func() { s.answered("", nil) }},
		parts.Reply{Words: s.text.T(i18n.ToolkitSave), Do: func() { s.judge(s.where.Text) }})
	s.where.OnSubmitted = func(string) { s.shown.Answer(1) }
	if s.window == nil {
		return
	}
	s.shown.Show(s.window, s.ask.Title)
	// The path is what a person came to change, so the keyboard starts there
	// rather than on Save, where the question puts it.
	s.window.Canvas().Focus(s.where)
}

// chooseFolder puts a folder chosen in the toolkit's dialog in front of the
// name in the field, which stays.
func (s *saver) chooseFolder() {
	if s.window == nil {
		return
	}
	name := filepath.Base(strings.TrimSpace(s.where.Text))
	chooser := dialog.NewFolderOpen(func(chosen fyne.ListableURI, err error) {
		if err != nil || chosen == nil {
			return
		}
		s.where.SetText(filepath.Join(filepath.FromSlash(chosen.Path()), name))
	}, s.window)
	dress(chooser, s.window, Ask{In: filepath.Dir(strings.TrimSpace(s.where.Text))})
	chooser.Show()
}

// judge looks at the path on the disk and answers with it, asks before a file
// that is there is replaced, or shows the dialog again saying what is wrong.
func (s *saver) judge(typed string) {
	path := strings.TrimSpace(typed)
	if path == "" || !filepath.IsAbs(path) {
		s.show(typed, s.text.T(i18n.PickSaveNotWhole))
		return
	}
	path = filepath.Clean(path)
	s.read(func() func() {
		found := look(path)
		return func() {
			switch found {
			case isFolder:
				s.show(typed, path+" "+s.text.T(i18n.PickSaveIsFolder))
			case noFolder:
				s.show(typed, filepath.Dir(path)+" "+s.text.T(i18n.PickSaveNoFolder))
			case isThere:
				s.askToReplace(typed, path)
			default:
				s.answered(path, nil)
			}
		}
	}, func(err error) func() {
		return func() { s.answered("", err) }
	})
}

// askToReplace asks before a file that is there is replaced. Cancel goes back
// to the path, so that another name is one change away.
func (s *saver) askToReplace(typed, path string) {
	s.shown = parts.NewQuestion(filepath.Base(path)+" "+s.text.T(i18n.PickReplaceSays),
		parts.Reply{Words: s.text.T(i18n.ToolkitCancel), Do: func() { s.show(typed, "") }},
		parts.Reply{Words: s.text.T(i18n.RecipeReplaceFile), Do: func() { s.answered(path, nil) }})
	if s.window != nil {
		s.shown.Show(s.window, s.text.T(i18n.RecipeChangedTitle))
	}
}

// What is on the disk at a path a file would be written to.
type found int

const (
	free found = iota
	isThere
	isFolder
	noFolder
)

// look says what is at a path a file would be written to. A path that cannot
// be asked about for any other reason is free here, and the write that
// follows says what is wrong in its own words.
func look(path string) found {
	if info, err := os.Stat(path); err == nil {
		if info.IsDir() {
			return isFolder
		}
		return isThere
	}
	info, err := os.Stat(filepath.Dir(path))
	if errors.Is(err, fs.ErrNotExist) || (err == nil && !info.IsDir()) {
		return noFolder
	}
	return free
}
