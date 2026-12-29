// Command qadg-gui is the window half of the product.
//
// It is a second binary rather than a verb of the first one, and the reason is
// mechanical rather than stylistic. The graphical toolkit needs the C
// toolchain, so a command line binary that could reach this code would stop
// cross compiling from one machine, which is how it is built for three systems
// today. A guard checks that edge transitively, because an import through
// three other packages pulls in exactly the same toolchain and is harder to
// see in a review.
//
// This file stays short for the same reason cmd/qadg does. Everything worth
// testing lives in internal/gui, where a screen can be rendered without a
// display. What is left here is the one thing a test cannot do: opening a real
// window, and saying which reader each screen gets.
package main

import (
	"fmt"
	"os"
	"runtime"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/adapter/responsefile"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/about"
	"github.com/donislawdev/qadatagenerator/internal/gui/appicon"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/catalogue"
	"github.com/donislawdev/qadatagenerator/internal/gui/fynetheme"
	"github.com/donislawdev/qadatagenerator/internal/gui/inspectview"
	"github.com/donislawdev/qadatagenerator/internal/gui/manifestview"
	"github.com/donislawdev/qadatagenerator/internal/gui/outward"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
	"github.com/donislawdev/qadatagenerator/internal/gui/quickview"
	"github.com/donislawdev/qadatagenerator/internal/gui/recipeview"
	"github.com/donislawdev/qadatagenerator/internal/gui/screens"
	"github.com/donislawdev/qadatagenerator/internal/gui/settingsview"
	"github.com/donislawdev/qadatagenerator/internal/gui/shell"
	"github.com/donislawdev/qadatagenerator/internal/gui/takeview"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
	"github.com/donislawdev/qadatagenerator/internal/take"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

func main() {
	// On Windows this window is a GUI program and starts without a console, so
	// what it says before it opens goes through the console of whatever started
	// it, if anything did. console_windows.go says why and when it lets go,
	// and failure.go what happens when nothing did and the window cannot go on.
	release, heard := speakThroughParentConsole()
	defer lastCatch()

	// Asked before anything of the toolkit exists, so a refusal opens no
	// window at all rather than one that closes again.
	asked, err := arguments(os.Args[1:], os.Stdout)
	if err != nil {
		stop(heard, err.Error(), wrongInvocation)
	}
	if asked.help {
		return
	}

	text := i18n.English
	// The software renderer, when the launch asks for it, before anything of
	// the toolkit exists, because the toolkit's first request for OpenGL has to
	// find it already loaded (software.go).
	drawing := rendererFor(asked, text, os.Stderr, loadRendererBeside)

	application := app.NewWithID(appID)
	// What the window keeps between runs, read before anything is laid out
	// because the size the window opens at comes from it (kept.go).
	remembered := keptBy(application)
	// The picture on the window, in the window switcher and on the taskbar
	// button while the window is open. File Explorer reads another copy of the
	// same drawing out of the .exe, and internal/gui/appicon says why there
	// are two and where neither reaches.
	application.SetIcon(fyne.NewStaticResource(appicon.Name, appicon.SVG))
	application.Settings().SetTheme(fynetheme.Current())
	// How far a notch of the wheel moves is what the system is set to, asked at
	// every notch rather than left at the toolkit's step (parts.Scroll says why,
	// wheel_windows.go how).
	parts.WheelLines = wheelLines

	// The toolkit's own words, in the language of this window rather than of
	// the desktop (B-290). A refusal leaves them in the desktop's language,
	// which is worth a line on the error channel and not worth no window.
	if err := fynetheme.Speak(text); err != nil {
		fmt.Fprintln(os.Stderr, err)
	}
	// Kept from here until the window is shown, because the system can say no
	// in either step (failure.go, listening).
	toolkit := listen()
	window := application.NewWindow(text.T(i18n.WindowTitle))

	frame, err := frameFor(asked, text, window, application, drawing, remembered)
	if err != nil {
		stop(heard, err.Error(), failed)
	}

	// Dropping is a property of the window rather than of a control, so the
	// frame is what receives it and hands it to whichever screen is open.
	window.SetOnDropped(frame.Dropped)
	revealOnShortcut(window, frame, text)
	window.SetContent(frame.Content())
	// A window with no size of its own shrinks to what its content demands, and
	// a scrolling container demands almost nothing. Running the first build
	// showed one heading in a window 128 pixels tall while every test was
	// green, because the tests read the content rather than how much of it a
	// person can see. The size is the one the window was closed at, when one
	// was kept (kept.go).
	opening := openingSize(remembered)
	window.Resize(opening)
	// What the window no longer uses goes back once it is left alone, and
	// internal/gui/background/tidy.go says when and why. Stopped as the window
	// closes, while the toolkit still runs, and again once it has stopped, in
	// case it stopped some other way.
	stopTidying := background.TidyWhenLeftAlone(window.Canvas())
	window.SetOnClosed(func() {
		// The size is written down as the window goes rather than as it is
		// resized. It is the canvas, the content area, which is what Resize
		// is given, so what is written and what is asked for next time are
		// one measurement. Not for the catalogue of controls: it is a view a
		// developer drags tall to read, and its size is not the window's.
		if !asked.catalogue {
			remembered.RememberSize(window.Canvas().Size())
		}
		stopTidying()
	})
	showOrStop(window, toolkit, heard, secondAttemptFor(asked, text, os.Stderr), drawing)
	// Once the window stands, because only then is the scale it is drawn at
	// known (screen.go).
	fitToScreen(window, opening)
	// Nothing else in this program sets what runs once the toolkit has
	// started, and a second setter would replace this one and keep the console
	// attached for good. The title bar is kept dark from there because only
	// there does a listener for the system's settings come after the toolkit's
	// own (titlebar.go).
	application.Lifecycle().SetOnStarted(func() {
		release()
		keepTitleBarDark(application.Settings(), window, systemTitleBarDark)
	})
	application.Run()
	stopTidying()
}

// lastCatch is the last catch, for the one thread the goroutines cannot answer
// for. It is deferred by main and calls recover itself, which is the only way
// recover stops a panic.
//
// Everything this window starts elsewhere turns a panic into a failure a
// screen draws, in internal/gui/background. This is the thread that draws,
// where the toolkit calls back into our widgets, and a panic there arrives
// here with the window already gone.
//
// What it buys is the two things a crash owes somebody. A line on the error
// channel saying what happened, in the words the command line uses for the
// same event, instead of a stack trace, and the same words in a dialog when
// nobody hears that channel. And an exit code of 1 rather than Go's own 2,
// which is the number this tool gives a wrong invocation, so whatever started
// this window is not told it typed something wrong.
func lastCatch() {
	if recovered := recover(); recovered != nil {
		// The console was let go when the window opened, so it is asked for
		// again. Nothing lets go of it this time, because the process ends.
		_, heard := speakThroughParentConsole()
		stop(heard, fmt.Sprint(fault.FromPanic(recovered))+"\n"+fault.CrashedDo, failed)
	}
}

// wheelLines is the system's lines for a notch of the wheel, or the window's
// default where the system has none to give.
func wheelLines() int {
	if lines, ok := systemWheelLines(); ok {
		return lines
	}
	return palette.WheelLinesDefault
}

// frameFor is the frame the command line asked for: the catalogue of controls
// with -catalogue, the window proper without it.
//
// Only one of the two is built. The window proper starts places of work and a
// watch on the signal that closes it, and none of that belongs behind a view
// of controls that does no work. The catalogue carries no links to pages
// outside this program either: it is a view of controls, and the control those
// links are drawn as is already on its page of buttons.
func frameFor(asked launch, text i18n.Catalogue, window fyne.Window, application fyne.App,
	drawing renderer, remembered about.Kept) (*shell.Shell, error) {
	if asked.catalogue {
		// The samples and the brand come from the package the stored pictures
		// take them from, so the window and the pictures of it say the same.
		return catalogue.Frame(text, screens.Brand(text), screens.CatalogueSamples()), nil
	}
	return assemble(text, window, application.Clipboard(), application, drawing.software(), remembered)
}

// revealOnShortcut opens the quick screen on Ctrl+K.
//
// 🔴 THE ONE WAY IN THAT docs/08 NAMES, AND THE LIMIT IT ARRIVES WITH.
// Scenario one describes a keyboard shortcut opening the palette, and
// DEC-202 left it out because nobody had measured whether it collides with
// the text field of the recipe editor. Measured on 2026-09-08, in the
// toolkit's own driver at internal/driver/glfw/window.go:865: if the
// control holding focus is a Shortcutable, the driver hands it the shortcut
// and RETURNS, so canvas.TypedShortcut is never reached. An entry is a
// Shortcutable and its handler silently ignores a name it does not know.
//
// So this works everywhere except while somebody is typing in a field, and
// that is written here rather than discovered. Making it work there too
// means overriding TypedShortcut on our own entry and forwarding the names
// the toolkit does not handle, which needs a copy of the toolkit's own
// register of shortcut names. A second copy of a register is the thing this
// project refuses, so the limit stands until somebody decides that trade.
//
// In the catalogue of controls the frame has no screen of that name, and
// Reveal of a name it does not have does nothing.
func revealOnShortcut(window fyne.Window, frame *shell.Shell, text i18n.Catalogue) {
	window.Canvas().AddShortcut(
		&desktop.CustomShortcut{KeyName: fyne.KeyK, Modifier: fyne.KeyModifierControl},
		func(fyne.Shortcut) { frame.Reveal(text.T(i18n.ScreenQuick)) },
	)
}

// saveReport is how the About screen puts the machine readable report on disk.
//
// It lives here rather than on that screen for the reason every reader in this
// file does: a chooser needs a window to appear over, and a screen that reached
// for one could not be rendered without one. The screen is handed this and
// knows nothing about dialogs.
//
// A failure is shown rather than swallowed. Somebody who asked for a file and
// got neither a file nor a sentence has no way to tell a refusal from a program
// that stopped answering, and that silence is the one this product refuses
// everywhere else.
//
// The chooser answers with a path, and the report reaches it through a file
// beside it and one rename, as a saved recipe does (B-439). A save that fails
// half way leaves the file that was there as it was.
func saveReport(text i18n.Catalogue, window fyne.Window) about.Saver {
	picker := pick.On(text, window)
	return func(contents []byte) {
		picker.Pick(pick.Ask{Kind: pick.NewFile, Title: text.T(i18n.PickReportTitle),
			Sorts: []pick.Sort{pick.JSON(text)}, Name: reportName}, func(path string, err error) {
			if err == nil && path != "" {
				err = store.Replace(path, contents)
			}
			if err != nil {
				dialog.ShowError(err, window)
			}
		})
	}
}

// reportName is the name the chooser offers for the report. The words of the
// program's name and of what the file holds, so that it is recognisable among
// the files of whoever asked for it.
const reportName = "qadg-license-report.json"

// assemble builds every screen and the frame around them.
//
// It is apart from main because main had grown past the limit on the length of
// a function, and the limit is bent for nothing. What came out is the half that
// answers a different question: main opens a window and shows it, this decides
// what is in it.
//
// Every screen is handed its readers and its places of work here rather than
// reaching for them, which is what lets each of them be built in a test with no
// disk and no goroutine.
//
// software says whether the window draws with the software renderer, which the
// About screen tells a person who wonders why it is slow, and remembered is
// what the window keeps between runs, which that screen offers to forget.
func assemble(text i18n.Catalogue, window fyne.Window, clipboard parts.Clipboard,
	desktop outward.Desktop, software bool, remembered about.Kept) (*shell.Shell, error) {
	// 🔴 One place of work for the whole window, handed to every screen as
	// the same value. Until 2026-10-27 each screen was given a literal of its
	// own, and the one for the recipe screen was written without the watch
	// for a signal, so a container stopped while it wrote a dataset left the
	// temporary files and the marker behind. A port one screen has and the
	// other does not can no longer be written here.
	//
	work := placesOfWork(window)
	// A page or a folder the system did not open is said in a dialog with its
	// address or its path, so a button that did nothing is never silent.
	refused := func(title, message string) { dialog.ShowInformation(title, message, window) }
	// One Open folder button for both screens that write, so it looks and
	// answers alike on both (DEC-336).
	folders := outward.NewFolders(text, newFileManager(desktop), work.Read, refused)
	browser := manifestview.New(text, window, manifestview.Files{
		Manifest: manifestjson.Load,
		Response: responsefile.Load,
		Save:     store.Replace,
	}, work.Read, clipboard)
	// The catalog of damage is data compiled into this binary, so a failure to
	// read it means the binary itself is not what it was built as. There is
	// nothing a person could do about it from inside a window and nothing this
	// window could honestly show, so main says so and stops.
	described, err := catalogyaml.Load()
	if err != nil {
		return nil, fmt.Errorf("this build cannot read its own catalog of damage: %w", err)
	}
	damage := takeview.New(text, window, described, take.Open, work, folders, clipboard)
	// The recipe screen uses two of the places of work. A recipe is allowed to
	// be 256 KB and parsing one inside that limit can cost hundreds of
	// megabytes, so judging what is typed belongs anywhere except the thread
	// that draws. Writing the dataset belongs there even less: it is the one
	// thing on this screen that can take minutes.
	editor := recipeview.New(text, recipeview.Checker(described), recipeview.Writer(),
		work, folders, window)
	// The list under the caret offers the layers the checks are made against.
	editor.OfferLayersOf(described)
	// The line for a terminal can be copied once the recipe is in a file.
	editor.CopyCommandTo(clipboard)
	// A folder typed without its whole path goes inside the home folder, which
	// the window knows and a picture of the screen must not. A system that
	// cannot say where home is leaves such a folder as it was typed.
	if home, err := os.UserHomeDir(); err == nil {
		editor.CountFrom(home)
	}

	// The one screen that reaches outside this tool's own files and channels,
	// and the way out is handed in rather than reached for, like every other
	// screen here. A screen built to be read rather than shown has no
	// application behind it, and the clipboard of the toolkit asks for one.
	value := quickview.New(text, clipboard, background.Work{Read: work.Read, Every: work.Every})
	values := inspectview.New(text, background.Work{Read: work.Read}, clipboard)
	settings := settingsview.New(text, thisComputer(), work.Read, pick.On(text, window), clipboard)

	// The two pages outside this program open through the application, off
	// the thread that draws, and are refused in the dialog above.
	return shell.New(sidebar(text, window, views{value, damage, editor, values, browser, settings}, software, remembered),
		screens.WindowBrand(text, desktop, work.Read, refused)), nil
}

// placesOfWork is where every screen sends what must not happen on the thread
// that draws, together with the one closing of the window.
//
// The closing is one for the window because both screens that write run on
// this window, and a run on one ending must not give the close button back
// while the other is still writing. It is apart from assemble so that a test
// can ask whether every port is there without building a screen.
func placesOfWork(window background.Window) background.Work {
	closing := background.NewClosing(window, background.WatchForClosing)
	return background.Work{
		Run:      background.InBackground,
		Produce:  background.ProduceInBackground,
		Read:     background.ReadInBackground,
		Hold:     closing.Hold,
		AskFirst: closing.AskFirst,
		Every:    background.EveryMoment,
	}
}

// views are the screens assemble builds, in the order the sidebar lists them.
// About is not among them, because it is built where it is listed.
type views struct {
	value    *quickview.View
	damage   *takeview.View
	editor   *recipeview.View
	values   *inspectview.View
	browser  *manifestview.View
	settings *settingsview.View
}

// thisComputer is where the Settings screen finds the permission of assistants
// and the command line beside this window.
func thisComputer() settingsview.Computer {
	return settingsview.Computer{
		Permission: func() (settingsview.Permission, error) { return assistants.Open() },
		Program: func() (string, error) {
			// An empty path is refused by Beside, in words for a person.
			window, _ := os.Executable()
			return assistants.Beside(window, runtime.GOOS == "windows")
		},
		Windows: runtime.GOOS == "windows",
	}
}

// sidebar is the column of screens the frame shows, each with its name, its
// group and its icon.
//
// Apart from assemble because that function passed the limit on the length of
// a function. assemble decides which reader and which place of work each
// screen gets, and this decides where each one stands.
func sidebar(text i18n.Catalogue, window fyne.Window, shown views, software bool,
	remembered about.Kept) []shell.Screen {
	// # Why this order, which changed on 2026-09-08
	//
	// The editor was first until then, and the reason was recorded here: it was
	// the only screen that could generate anything, and the screen a window
	// opens on is the one it is judged by. That reason expired when quick was
	// built on 2026-09-06, and nobody moved the list.
	//
	// The order now follows the numbering in docs/08, which is not decoration:
	// that document calls the first scenario "the path that builds adoption"
	// and the second "the shortest way to the first wow". Both are the manual
	// tester, who is the person this window is hardest for. They stood fifth
	// and second, so somebody opening this window for the first time landed on
	// raw YAML. Reading a screen is easier than writing one, so the screens
	// that read come after the screens that make, and About goes last because
	// it answers a question nobody has while working.
	making, checking := text.T(i18n.SidebarGroupMake), text.T(i18n.SidebarGroupCheck)
	// 🔴 The icons are here because they were NOT, from the day the sidebar
	// gained them until 2026-09-09, and nothing said so.
	//
	// This list exists twice. The other copy is in internal/gui/screens, which
	// is what the probe that renders every screen state builds from, and it has
	// carried an icon per screen since the day they were drawn. This one had
	// none. So every render anybody looked at showed a column of five names
	// with an icon each, and the program showed five names with a gap where the
	// icon would be - which is worse than no gap at all, because the space is
	// reserved by the same layout either way.
	//
	// It survived because the fault is an ABSENCE on a surface nobody
	// photographs: the tests read the probe's copy, the renders come from the
	// probe's copy, and the only way to see this one is to run the binary and
	// look. The owner did, and asked why the program looks worse than the
	// drawing. This was most of the answer.
	//
	// TestEverySidebarScreenCarriesAnIcon reads both copies out of the source
	// and refuses either one going bare, so the register is closed in the only
	// way two lists in two packages can be.
	return []shell.Screen{
		{Name: text.T(i18n.ScreenQuick), Group: making, Icon: paint.IconBolt,
			Content: shown.value.Content()},
		{Name: text.T(i18n.ScreenTake), Group: making, Icon: paint.IconBreak,
			Content: shown.damage.Content(), OnDropped: shown.damage.Dropped},
		{Name: text.T(i18n.ScreenRecipe), Group: making, Icon: paint.IconRecipe,
			Content: shown.editor.Content(), OnDropped: shown.editor.Dropped},
		{Name: text.T(i18n.ScreenInspect), Group: checking, Icon: paint.IconSearch,
			Content: shown.values.Content()},
		{Name: text.T(i18n.ScreenManifest), Group: checking, Icon: paint.IconChecklist,
			Content: shown.browser.Content()},
		{Name: text.T(i18n.ScreenSettings), Icon: paint.IconSettings,
			Content: shown.settings.Content(), OnShown: shown.settings.Reload},
		{Name: text.T(i18n.ScreenAbout), Icon: paint.IconInfo,
			Content: about.Content(text, about.Report(), version.Current(), software,
				saveReport(text, window), remembered)},
	}
}
