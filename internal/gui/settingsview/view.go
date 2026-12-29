// Package settingsview is the Settings screen: what AI assistants on this
// computer may do with this program, and the text that adds the program to an
// assistant app (DEC-406).
//
// The permission is one file of the person's own, and the command line changes
// the same one. So the screen reads it each time it is opened and after every
// change, and shows what the file says rather than what was pressed.
//
// Nothing here knows how the file is kept or what an app is given. That is
// internal/assistants, which the command line uses as well.
package settingsview

import (
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
	"github.com/donislawdev/qadatagenerator/internal/gui/requestparts"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// View is the screen.
type View struct {
	text      i18n.Catalogue
	computer  Computer
	read      background.Read
	picker    pick.Picker
	clipboard parts.Clipboard

	// waiting is what was asked for and not answered yet, the first of them being
	// asked now. One at a time and in the order it was asked: two changes on the
	// way at once would leave the file at whichever came second, which is not
	// always the one the person made last.
	waiting []errand
	// now is the last answer.
	now found
	// drawing is true while the boxes are put where the file says, which is not
	// a person pressing them.
	drawing bool

	reads, writes *parts.Check
	trouble       *fyne.Container
	folders       *fyne.Container
	listed        listed
	refusal       *fyne.Container
	add           *parts.Button
	apps          *parts.Select
	setup         *fyne.Container
	copied        *parts.Button
	kept          *fyne.Container

	content fyne.CanvasObject
}

// listed is what the list of folders shows: which ones, and whether anything had
// been read when it was drawn.
type listed struct {
	read    bool
	folders []string
}

// errand is one thing asked of the computer, or a look at what is there when
// change is nil. folder says that it was about a folder, which is where its
// refusal is then said.
type errand struct {
	change change
	folder bool
}

// New builds the screen. It reads nothing until Reload, which the frame calls
// when the screen is opened, so a window that never opens it never asks.
func New(text i18n.Catalogue, computer Computer, read background.Read, picker pick.Picker,
	clipboard parts.Clipboard) *View {
	v := &View{text: text, computer: computer, read: read, picker: picker, clipboard: clipboard,
		trouble: container.NewStack(), folders: container.NewStack(), refusal: container.NewStack(),
		setup: container.NewStack(), kept: container.NewStack()}
	v.reads = parts.NewCheck(text.T(i18n.SettingsRead), func(on bool) { v.pressed(mayRead(on)) })
	v.writes = parts.NewCheck(text.T(i18n.SettingsWrite), func(on bool) { v.pressed(mayWrite(on)) })
	v.add = parts.NewButton(text.T(i18n.SettingsFolderAdd), v.AddFolder)
	v.add.ShowIcon(paint.IconFolder)
	v.apps = parts.NewSelect(v.appNames(), func(string) { v.drawSetup() })
	v.apps.Selected = v.apps.Options[0]
	v.apps.PlaceHolder = v.apps.Options[0]
	v.copied = parts.NewButton(text.T(i18n.SettingsCopy), v.copy)
	v.copied.ShowIcon(paint.IconCopy)
	v.copied.Confirmed = text.T(i18n.CommandCopied)
	v.lay()
	v.say(v.trouble, nil)
	v.say(v.refusal, nil)
	v.draw()
	return v
}

// Content is the whole screen.
func (v *View) Content() fyne.CanvasObject { return v.content }

// Reload reads what is allowed again.
func (v *View) Reload() { v.ask(errand{}) }

// pressed is a box a person ticked or cleared.
func (v *View) pressed(asked change) {
	if !v.drawing {
		v.ask(errand{change: asked})
	}
}

// AddFolder asks for a folder and opens it to assistants.
func (v *View) AddFolder() {
	v.picker.Pick(pick.Ask{Kind: pick.Folder, Title: v.text.T(i18n.PickAssistantsTitle)}, func(path string, err error) {
		switch {
		case err != nil:
			v.say(v.refusal, err)
		case path != "":
			v.ask(errand{change: opening(path), folder: true})
		}
	})
}

// ask puts one thing at the end of what is waiting, and starts it when nothing
// else is on the way.
func (v *View) ask(one errand) {
	v.waiting = append(v.waiting, one)
	if len(v.waiting) == 1 {
		v.next()
	}
}

func (v *View) next() {
	asked := v.waiting[0]
	v.read(func() func() {
		answer := v.computer.look(asked.change)
		return func() { v.arrived(answer) }
	}, func(crash error) func() {
		return func() {
			answer := v.now
			answer.refused = crash
			v.arrived(answer)
		}
	})
}

// arrived takes one answer. The boxes are left alone while more is waiting,
// because the file does not hold yet what the person has already pressed.
func (v *View) arrived(answer found) {
	asked := v.waiting[0]
	v.waiting = v.waiting[1:]
	v.now = answer
	allowed, folder := answer.refused, error(nil)
	if asked.folder {
		allowed, folder = nil, answer.refused
	}
	if allowed == nil {
		allowed = answer.unusable
	}
	v.say(v.trouble, allowed)
	v.say(v.refusal, folder)
	if len(v.waiting) > 0 {
		v.next()
		return
	}
	v.draw()
}

// say writes why something was not done where it was asked for, or takes the
// words away.
func (v *View) say(where *fyne.Container, err error) {
	if err == nil {
		fill(where)
		return
	}
	fill(where, requestparts.Refused(err).OnScreen(v.text))
}

// fill puts something in a place kept for it. An empty place is hidden, because
// a column leaves its gap beside everything it shows.
func fill(where *fyne.Container, what ...fyne.CanvasObject) {
	where.Objects = what
	where.Hidden = len(what) == 0
	where.Refresh()
}

// draw shows the last answer.
func (v *View) draw() {
	v.drawing = true
	v.reads.SetChecked(v.now.set.Read)
	v.writes.SetChecked(v.now.set.Act)
	v.drawing = false
	if v.now.read {
		v.reads.Enable()
		v.writes.Enable()
		v.add.Enable()
	} else {
		v.reads.Disable()
		v.writes.Disable()
		v.add.Disable()
	}
	v.drawFolders()
	v.drawSetup()
	if v.now.path == "" {
		fill(v.kept)
		return
	}
	fill(v.kept, paint.Column(palette.NameStepTight,
		paint.Fact(v.text.T(i18n.SettingsKeptIn), v.now.path), paint.Paragraph(v.text.T(i18n.SettingsKept))))
}

// drawFolders lists the open folders. A list that did not change is left as it
// is, so a press on a box takes nothing off the keyboard.
func (v *View) drawFolders() {
	shown := listed{read: v.now.read, folders: slices.Clone(v.now.set.Folders)}
	if len(v.folders.Objects) > 0 && shown.read == v.listed.read && slices.Equal(shown.folders, v.listed.folders) {
		return
	}
	v.listed = shown
	var rows []fyne.CanvasObject
	switch {
	case !shown.read:
		rows = append(rows, paint.Paragraph(v.text.T(i18n.SettingsReading)))
	case len(shown.folders) == 0:
		rows = append(rows, paint.Paragraph(v.text.T(i18n.SettingsFoldersNone)))
	}
	for _, folder := range shown.folders {
		remove := parts.NewButton(v.text.T(i18n.SettingsFolderRemove), func() {
			// The button goes with its row, so the keyboard is given a place to
			// stand before it does.
			parts.GiveKeyboard(v.add, v.add)
			v.ask(errand{change: closing(folder), folder: true})
		})
		// Between two spacers, so that a short path stands on the line of its
		// button and a long one still wraps.
		path := container.NewVBox(paint.Spacer(), paint.Paragraph(folder), paint.Spacer())
		rows = append(rows, paint.Trail(path, paint.Middle(remove.OnScreen())))
	}
	fill(v.folders, paint.Card(palette.NameStepGroup, paint.Column(palette.NameStepRelated, rows...)))
}

// appNames is every app as the list shows it.
func (v *View) appNames() []string {
	var names []string
	for _, app := range assistants.Apps() {
		names = append(names, v.nameOf(app))
	}
	return names
}

func (v *View) nameOf(app assistants.App) string {
	if app.ID == assistants.Other {
		return v.text.T(i18n.SettingsAppOther)
	}
	return app.Name
}

// Choose puts the list of apps on one of them, by the name it has in a command.
func (v *View) Choose(id string) {
	if app, known := assistants.AppByID(id); known {
		v.apps.SetSelected(v.nameOf(app))
	}
}

// chosen is the app the list stands on.
func (v *View) chosen() assistants.App {
	apps := assistants.Apps()
	at := slices.IndexFunc(apps, func(app assistants.App) bool { return v.nameOf(app) == v.apps.Selected })
	return apps[max(at, 0)]
}

// drawSetup shows what the chosen app is given and what to do with it, or why
// there is nothing to give.
func (v *View) drawSetup() {
	switch {
	case v.now.noProgram != nil:
		v.say(v.setup, v.now.noProgram)
		return
	case v.now.program == "":
		v.say(v.setup, nil)
		return
	}
	app := v.chosen()
	v.copied.Settle()
	fill(v.setup, paint.Column(palette.NameStepRelated,
		paint.Paragraph(app.HowTo(v.text)),
		// Over the text rather than under it, where the end of a long text would
		// take it out of sight.
		paint.Row(palette.NameStepRelated, v.copied.OnScreen()),
		paint.Card(palette.NameStepGroup, paint.Code(strings.Split(v.setupText(), "\n")...)),
		paint.Paragraph(v.text.T(i18n.SettingsTry))))
}

func (v *View) setupText() string { return v.chosen().Setup(v.now.program, v.computer.Windows) }

// copy puts the text in the clipboard, which a screen drawn as a picture does
// not have.
func (v *View) copy() {
	if v.clipboard != nil {
		v.clipboard.SetContent(v.setupText())
	}
	v.copied.Confirm()
}

// lay puts the controls on the screen, in the order a person goes through them.
func (v *View) lay() {
	allow := paint.Column(palette.NameStepGroup,
		paint.Column(palette.NameStepHairline, v.reads.OnScreen(), paint.UnderCheck(v.text.T(i18n.SettingsReadNote))),
		paint.Column(palette.NameStepHairline, v.writes.OnScreen(), paint.UnderCheck(v.text.T(i18n.SettingsWriteNote))),
		v.trouble)
	open := paint.Column(palette.NameStepRelated,
		paint.Paragraph(v.text.T(i18n.SettingsFoldersNote)), v.folders, v.refusal,
		paint.Row(palette.NameStepRelated, v.add.OnScreen()))
	app := paint.Column(palette.NameStepRelated,
		paint.Row(palette.NameStepRelated, paint.FieldLabel(v.text.T(i18n.SettingsApp), v.apps.OnScreen())), v.setup)

	page := paint.Pad(palette.NameStepSection, palette.NameStepSection, palette.NameStepMajor, palette.NameStepMajor,
		paint.Column(palette.NameStepSection,
			paint.Steps(palette.NameStepSection,
				paint.Step{Words: v.text.T(i18n.SettingsStepAllow), Body: allow},
				paint.Step{Words: v.text.T(i18n.SettingsStepFolders), Body: open},
				paint.Step{Words: v.text.T(i18n.SettingsStepApp), Body: app}),
			v.kept))
	band := paint.Band(paint.BandBelow, palette.NameStepGroup, palette.NameStepMajor,
		paint.Column(palette.NameStepHairline, paint.SectionHeading(v.text.T(i18n.SettingsHeading), paint.Spacer()),
			paint.Paragraph(v.text.T(i18n.PurposeSettings))))
	v.content = container.New(layout.NewBorderLayout(band, nil, nil, nil), band, parts.NewKeyScroll(page).Framed())
}
