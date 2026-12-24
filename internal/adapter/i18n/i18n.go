// Package i18n answers what the window should say, by key rather than by
// literal.
//
// # Why the window never holds its own text
//
// The command line is English and stays English, because a flag and an exit
// code are a contract with somebody's pipeline. The window is translated, and
// the rule that makes translation possible is that no screen holds a sentence:
// a new language has to be a new file beside the catalogue and no change in Go
// at all. A literal in a view is the one thing that makes that impossible,
// because it is invisible to whoever adds a language.
//
// The command line reads the English catalogue too, for the sentences it says
// about a kind of value with the window (qadg help <generator>, DEC-376). It
// always reads English, never the language of an interface, so the rule above
// stands: what changes with a language here is the window and nothing else.
//
// # Why the keys are constants and not bare strings
//
// A key typed as a string turns a typo into a label that renders as its own
// key, and nobody notices until somebody reads the screen. Declared as
// constants, a typo does not compile. A test closes the constants against the
// catalogue in both directions, so a key with no entry and an entry no screen
// asks for are both failures.
package i18n

import (
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/goccy/go-yaml"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/corpus"
)

// Key is the name a screen asks for text by.
type Key string

// The keys the window itself carries, rather than any one screen.
//
// The title stopped belonging to the About screen on 2026-08-17, when a second
// screen arrived and the window stopped being that one screen with a frame
// around it.
const (
	WindowTitle Key = "window.title"

	// What the window says when the system made no window for it, in a dialog
	// of the system when nobody hears the error channel (B-413). The reason
	// between the two is the system's own words, so it has a heading here and
	// no text of its own.
	WindowNotOpened       Key = "window.not-opened.body"
	WindowNotOpenedReason Key = "window.not-opened.reason"
	WindowNotOpenedDo     Key = "window.not-opened.do"

	// What the window says about the software renderer it starts again with
	// on Windows when the first attempt gave no window (B-414): before it
	// starts again, while it draws with it, here and on the About screen, and
	// what became of it when the window still cannot open.
	WindowSoftwareAgain       Key = "window.software.again"
	WindowSoftwareDrawing     Key = "window.software.drawing"
	WindowSoftwareNotShipped  Key = "window.software.not-shipped"
	WindowSoftwareNotLoaded   Key = "window.software.not-loaded"
	WindowSoftwareNotBeside   Key = "window.software.not-beside"
	WindowSoftwareNotReadable Key = "window.software.not-readable"
	WindowSoftwareStartFailed Key = "window.software.start-failed"
	WindowSoftwareDidNotHelp  Key = "window.software.did-not-help"

	// The words the toolkit draws itself: the dialog a file is chosen in, the
	// menu a text field opens under the right button, the dialog an error is
	// shown in, and the words a chooser holds before anything is chosen.
	// Without these the toolkit takes the language of the SYSTEM,
	// so on a Polish desktop the file dialog spoke Polish in the middle of an
	// English interface (B-290). fynetheme.Speak hands them over.
	ToolkitOpen            Key = "toolkit.open"
	ToolkitSave            Key = "toolkit.save"
	ToolkitCancel          Key = "toolkit.cancel"
	ToolkitFile            Key = "toolkit.file"
	ToolkitFolder          Key = "toolkit.folder"
	ToolkitNewFolder       Key = "toolkit.new-folder"
	ToolkitCreateFolder    Key = "toolkit.create-folder"
	ToolkitName            Key = "toolkit.name"
	ToolkitParent          Key = "toolkit.parent"
	ToolkitShowHiddenFiles Key = "toolkit.show-hidden-files"
	ToolkitEnterFilename   Key = "toolkit.enter-filename"
	ToolkitOK              Key = "toolkit.ok"
	ToolkitError           Key = "toolkit.error"
	ToolkitYes             Key = "toolkit.yes"
	ToolkitNo              Key = "toolkit.no"
	ToolkitCut             Key = "toolkit.cut"
	ToolkitCopy            Key = "toolkit.copy"
	ToolkitPaste           Key = "toolkit.paste"
	ToolkitSelectAll       Key = "toolkit.select-all"
	ToolkitUndo            Key = "toolkit.undo"
	ToolkitRedo            Key = "toolkit.redo"
	ToolkitQuit            Key = "toolkit.quit"
	ToolkitSelectOne       Key = "toolkit.select-one"

	ScreenAbout    Key = "screen.about"
	ScreenManifest Key = "screen.manifest"
	ScreenTake     Key = "screen.take"
	ScreenRecipe   Key = "screen.recipe"
	ScreenQuick    Key = "screen.quick"

	// The headings the column groups its names under, added on 2026-09-08 with
	// DEC-225. They say what a person came to do rather than what the screens
	// are, which is the whole point of the order they now sit in.
	// The promise under the product's name at the foot of the column, added
	// 2026-09-09. It is the one sentence about this tool that is true before
	// anybody presses anything, and the accepted drawing puts it where a person
	// looks while deciding whether to trust the window at all.
	SidebarOffline Key = "sidebar.offline"

	SidebarGroupMake  Key = "sidebar.group.make"
	SidebarGroupCheck Key = "sidebar.group.check"

	// The two pages outside this program at the foot of the column (DEC-276),
	// and what the window says when the desktop does not open one. The
	// addresses are not words and are not here: a translation must not be
	// able to change where a button goes.
	SidebarLinkProject       Key = "sidebar.link.project"
	SidebarLinkSupport       Key = "sidebar.link.support"
	SidebarLinkRefusedTitle  Key = "sidebar.link.refused.title"
	SidebarLinkRefusedBody   Key = "sidebar.link.refused.body"
	SidebarLinkRefusedReason Key = "sidebar.link.refused.reason"

	// The button that shows the folder a run wrote into, on both screens that
	// write (DEC-336), and what the window says when the folder does not open.
	FolderOpen           Key = "folder.open"
	FolderRefusedTitle   Key = "folder.refused.title"
	FolderRefusedBody    Key = "folder.refused.body"
	FolderRefusedReason  Key = "folder.refused.reason"
	FolderRefusedMissing Key = "folder.refused.missing"

	// What both screens that write say before a run about the files already
	// in its folder, and after a run refused for one, each followed by the
	// screen's own label of the box that allows replacing (UX-GUI-014).
	FolderThere         Key = "folder.there"
	FolderThereStops    Key = "folder.there.stops"
	FolderThereReplaces Key = "folder.there.replaces"
	FolderTakenDo       Key = "folder.taken.do"
)

// The keys of the About screen.
const (
	AboutHeadingVersions   Key = "about.heading.versions"
	AboutHeadingLicenses   Key = "about.heading.licenses"
	AboutHeadingComponents Key = "about.heading.components"
	AboutHeadingData       Key = "about.heading.data"
	AboutHeadingNotices    Key = "about.heading.notices"

	AboutVersionTool     Key = "about.version.tool"
	AboutVersionCatalog  Key = "about.version.catalog"
	AboutVersionManifest Key = "about.version.manifest"
	AboutVersionRecipe   Key = "about.version.recipe"

	// The author stands first among the terms, because it is who grants them.
	AboutLicenseAuthor Key = "about.license.author"
	AboutLicenseCode   Key = "about.license.code"
	AboutLicenseSpec   Key = "about.license.spec"

	// The heads of the columns of the three lists on the screen: what it is,
	// which version, under which license, and the day that license was read.
	// A head over a column rather than a label in front of every value, which
	// turned thirty seven modules into a wall nobody could scan (DEC-250). The
	// first column is named by what the list holds.
	AboutColumnModule  Key = "about.column.module"
	AboutColumnSource  Key = "about.column.source"
	AboutColumnAsset   Key = "about.column.asset"
	AboutColumnVersion Key = "about.column.version"
	AboutColumnLicense Key = "about.column.license"
	AboutColumnChecked Key = "about.column.checked"

	// How many of each thing a list holds, beside its heading, in the two
	// forms a number asks of an English noun (see QuickValuesCounted).
	AboutCountModule  Key = "about.count.module"
	AboutCountModules Key = "about.count.modules"
	AboutCountList    Key = "about.count.list"
	AboutCountLists   Key = "about.count.lists"
	AboutCountSource  Key = "about.count.source"
	AboutCountSources Key = "about.count.sources"
	AboutCountAsset   Key = "about.count.asset"
	AboutCountAssets  Key = "about.count.assets"

	AboutEmptyComponents Key = "about.empty.components"
	AboutEmptyData       Key = "about.empty.data"

	// The typeface and the icon set, which are neither code nor reference
	// values and were named nowhere until 2026-09-08.
	AboutHeadingEmbedded Key = "about.heading.embedded"
	AboutEmptyEmbedded   Key = "about.empty.embedded"
	// AboutSaveNotices offers the third party notices of the window as a
	// file, the licences of everything inside it, these among them.
	//
	// A button rather than the text on the screen, and the reason is what
	// the terms actually ask for: the notice has to travel with the binary
	// and be available to whoever received it. Thousands of lines of licence
	// laid into a column would bury the four facts above it, and a person
	// who wants the text wants it as a file they can keep.
	AboutSaveNotices Key = "about.save.notices"
	// The machine readable form of what this screen says. DEC-30 names the
	// reader and it is a compliance scanner, which reads documents rather than
	// paragraphs, so the window has to PRODUCE the file rather than show it.
	AboutSaveJSON Key = "about.save.json"

	// What the window keeps on this computer between runs, where, and the
	// button that forgets it (DEC-325). On this screen because it is the
	// one a person opens to ask what this program does with their machine.
	AboutHeadingKept Key = "about.heading.kept"
	AboutKeptWhat    Key = "about.kept.what"
	AboutKeptIn      Key = "about.kept.in"
	AboutForget      Key = "about.forget"
	// AboutForgetWhat stands under the button before it is pressed, and
	// AboutForgotten replaces it after, so the line never disappears and
	// the screen does not move under the pointer.
	AboutForgetWhat Key = "about.forget.what"
	AboutForgotten  Key = "about.forgotten"
)

// The keys of the recipe editor.
//
// A problem is drawn from these in the same order the command line writes one,
// because somebody who reads one report and then the other is reading about the
// same recipe and should not have to translate between them.
const (
	RecipeEmpty       Key = "recipe.empty"
	RecipePlaceholder Key = "recipe.placeholder"
	RecipeChecking    Key = "recipe.checking"
	RecipeName        Key = "recipe.name"
	// RecipeEditorKeys is the line under the field saying what Tab does in it
	// and how the keyboard leaves it (DEC-275). On the screen rather than in a
	// manual, because WCAG 2.1.2 allows a way out other than Tab only when the
	// person is told it.
	RecipeEditorKeys Key = "recipe.editor.keys"

	// What each key the list under the caret offers does, beside its name
	// (DEC-338). One per key the list offers. The key of the catalogue is
	// built from the recipe's key when the list is drawn, so the guard beside
	// the recipe screen walks every place of a recipe and holds both ways that
	// each offer has its line here and each line here is offered.
	RecipeKeyVersion       Key = "recipe.key.version"
	RecipeKeySeed          Key = "recipe.key.seed"
	RecipeKeyLocale        Key = "recipe.key.locale"
	RecipeKeyName          Key = "recipe.key.name"
	RecipeKeyTag           Key = "recipe.key.tag"
	RecipeKeyEntities      Key = "recipe.key.entities"
	RecipeKeyOutput        Key = "recipe.key.output"
	RecipeKeyPolicy        Key = "recipe.key.policy"
	RecipeKeyCount         Key = "recipe.key.count"
	RecipeKeyPrimaryKey    Key = "recipe.key.primary_key"
	RecipeKeyFields        Key = "recipe.key.fields"
	RecipeKeyConsistency   Key = "recipe.key.consistency"
	RecipeKeyBelongsTo     Key = "recipe.key.belongs_to"
	RecipeKeyType          Key = "recipe.key.type"
	RecipeKeyGenerator     Key = "recipe.key.generator"
	RecipeKeyUnique        Key = "recipe.key.unique"
	RecipeKeyRequired      Key = "recipe.key.required"
	RecipeKeyMaxLength     Key = "recipe.key.max_length"
	RecipeKeyCountedIn     Key = "recipe.key.counted_in"
	RecipeKeyEmpty         Key = "recipe.key.empty"
	RecipeKeyValues        Key = "recipe.key.values"
	RecipeKeyMinValue      Key = "recipe.key.min_value"
	RecipeKeyMaxValue      Key = "recipe.key.max_value"
	RecipeKeyLayers        Key = "recipe.key.layers"
	RecipeKeyRows          Key = "recipe.key.rows"
	RecipeKeyPerRow        Key = "recipe.key.per_row"
	RecipeKeyExcludeFields Key = "recipe.key.exclude_fields"
	RecipeKeyFormat        Key = "recipe.key.format"
	RecipeKeyDialect       Key = "recipe.key.dialect"
	RecipeKeyCreateTables  Key = "recipe.key.create_tables"
	RecipeKeyDir           Key = "recipe.key.dir"
	RecipeKeyFilePerEntity Key = "recipe.key.file_per_entity"
	RecipeKeyEncoding      Key = "recipe.key.encoding"
	RecipeKeyDelimiter     Key = "recipe.key.delimiter"
	// What a value the list offers means, for the values no other screen
	// names already. Generators, locales, layers and defects per row take the
	// names the other screens give them.
	RecipeValueVersion                Key = "recipe.value.version"
	RecipeValueTypeInteger            Key = "recipe.value.type.integer"
	RecipeValueTypeDecimal            Key = "recipe.value.type.decimal"
	RecipeValueTypeBoolean            Key = "recipe.value.type.boolean"
	RecipeValueTypeUUID               Key = "recipe.value.type.uuid"
	RecipeValueTypeDate               Key = "recipe.value.type.date"
	RecipeValueTypeTime               Key = "recipe.value.type.time"
	RecipeValueTypeDateTime           Key = "recipe.value.type.datetime"
	RecipeValueCountedInCharacters    Key = "recipe.value.counted_in.characters"
	RecipeValueCountedInBytes         Key = "recipe.value.counted_in.bytes"
	RecipeValueCountedInGraphemes     Key = "recipe.value.counted_in.graphemes"
	RecipeValueFormatCSV              Key = "recipe.value.format.csv"
	RecipeValueFormatJSON             Key = "recipe.value.format.json"
	RecipeValueFormatJSONL            Key = "recipe.value.format.jsonl"
	RecipeValueFormatSQL              Key = "recipe.value.format.sql"
	RecipeValueDialectPostgreSQL      Key = "recipe.value.dialect.postgresql"
	RecipeValueDialectMySQL           Key = "recipe.value.dialect.mysql"
	RecipeValueDialectSQLServer       Key = "recipe.value.dialect.sqlserver"
	RecipeValueDialectSQLite          Key = "recipe.value.dialect.sqlite"
	RecipeValueDialectOracle          Key = "recipe.value.dialect.oracle"
	RecipeValueConsistencyMatches     Key = "recipe.value.consistency.matches"
	RecipeValueConsistencyDerivedFrom Key = "recipe.value.consistency.derived_from"

	// What this screen says to somebody who has never written a recipe: the
	// offer of one that runs, and the vocabulary this build carries.
	RecipeExample           Key = "recipe.example"
	RecipeCanGenerate       Key = "recipe.can-generate"
	RecipeGenerator         Key = "recipe.generator"
	RecipeGenerators        Key = "recipe.generators"
	RecipeNotIn             Key = "recipe.not-in"
	RecipeNothingToDrawFrom Key = "recipe.nothing-to-draw-from"

	// The two columns and what the card over the right one is called: what
	// the recipe describes while somebody writes, and what the last run did
	// once they have pressed the button. One card, one heading saying which
	// (DEC-246), the way the take screen names its card.
	RecipeHeadingRecipe    Key = "recipe.heading.recipe"
	RecipeHeadingDescribes Key = "recipe.heading.describes"
	RecipeHeadingResult    Key = "recipe.heading.result"
	RecipeHeadingProblems  Key = "recipe.heading.problems"
	// RecipeProblemsGoTo says under that heading that a problem naming a line
	// takes the caret there when clicked (DEC-337), which nothing on the card
	// shows until the pointer is on one.
	RecipeProblemsGoTo Key = "recipe.problems.go.to"
	// RecipeStepGenerate heads the second of the two numbered steps the
	// screen reads in since DEC-261. The first is RecipeHeadingRecipe.
	RecipeStepGenerate Key = "recipe.step.generate"

	RecipeNoObjections Key = "recipe.no-objections"
	RecipeLine         Key = "recipe.line"
	RecipeAllowed      Key = "recipe.allowed"
	RecipeTry          Key = "recipe.try"
	RecipeUnchecked    Key = "recipe.unchecked"
	// 🔴 Both forms of each, rather than one and a letter. The letter is what
	// the window drew until 2026-09-02, and rendering read it back: four fields
	// of two entities came out as "2 entitys". English alone is enough to
	// break that rule, so the sixth language is not what this is waiting for.
	RecipeEntity   Key = "recipe.entity"
	RecipeEntities Key = "recipe.entities"
	RecipeField    Key = "recipe.field"
	RecipeFields   Key = "recipe.fields"

	// The preview. A table says how much of itself is on screen, and the three
	// sentences below it are the states a table can be in that are not a table.
	RecipeRows          Key = "recipe.rows"
	RecipeShowing       Key = "recipe.showing"
	RecipeOf            Key = "recipe.of"
	RecipeRow           Key = "recipe.row"
	RecipeNoRows        Key = "recipe.no-rows"
	RecipeNoFields      Key = "recipe.no-fields"
	RecipeAsText        Key = "recipe.as-text"
	RecipeParentOutside Key = "recipe.parent-outside"
	RecipeRefused       Key = "recipe.refused"
	RecipeCrashed       Key = "recipe.crashed"
	RecipeWillNotDo     Key = "recipe.will-not-do"

	// The band along the top, which is the half of this screen that writes.
	//
	// 🔴 The reasons a run cannot start are not keys of their own any more
	// (DEC-246). Until 2026-09-15 three sentences stood under the button. Now
	// the card carries the reason where it arises: the empty screen says what
	// to do, a problem is its own reason, and the one reason left is the
	// directory, said under the files a run would write.
	RecipeWriteTo   Key = "recipe.write-to"
	RecipeChooseDir Key = "recipe.choose-dir"
	RecipeReplace   Key = "recipe.replace"
	RecipeGenerate  Key = "recipe.generate"
	// The two keys of the terminal line at the foot. The file name is an
	// example rather than a path, because this window does not write the
	// recipe file.
	RecipeCommandFile    Key = "recipe.command.file"
	RecipeCommandExample Key = "recipe.command.example"
	RecipeCommandSaved   Key = "recipe.command.saved"
	RecipeCommandUnsaved Key = "recipe.command.unsaved"
	RecipeStopRun        Key = "recipe.stop-run"
	// The recipe as a file (DEC-342, piece 8a): the buttons beside the heading
	// of the field, the line naming the file, and the questions asked before a
	// recipe nobody saved is lost or a file changed behind the window replaced.
	RecipeOpen          Key = "recipe.file.open"
	RecipeSave          Key = "recipe.file.save"
	RecipeSaveAs        Key = "recipe.file.save-as"
	RecipeFileOpening   Key = "recipe.file.opening"
	RecipeFileSaving    Key = "recipe.file.saving"
	RecipeFileNone      Key = "recipe.file.none"
	RecipeFileChanged   Key = "recipe.file.changed"
	RecipeNotOpened     Key = "recipe.file.not-opened"
	RecipeNotSaved      Key = "recipe.file.not-saved"
	RecipeKeepTitle     Key = "recipe.keep.title"
	RecipeKeepUntitled  Key = "recipe.keep.untitled"
	RecipeKeepChanged   Key = "recipe.keep.changed"
	RecipeKeepDiscard   Key = "recipe.keep.discard"
	RecipeChangedTitle  Key = "recipe.changed.title"
	RecipeChangedOnDisk Key = "recipe.changed.on-disk"
	RecipeReplaceFile   Key = "recipe.changed.replace"
	// What the card says about a run: the files it would write before one, and
	// what it left behind after one.
	RecipePlanWrites    Key = "recipe.plan.writes"
	RecipeNeedDirectory Key = "recipe.need-directory"
	// RecipeOutAtHome says that a folder typed without its whole path went
	// inside the home folder, under the whole path it became.
	RecipeOutAtHome     Key = "recipe.out.at-home"
	RecipeDirHint       Key = "recipe.dir-hint"
	RecipeWriting       Key = "recipe.writing"
	RecipeStopping      Key = "recipe.stopping"
	RecipeResultWritten Key = "recipe.result.written"
	RecipeResultRows    Key = "recipe.result.rows"
	RecipeIn            Key = "recipe.in"
	RecipeRunStopped    Key = "recipe.run-stopped"
	RecipeRunFailed     Key = "recipe.run-failed"
	// RecipeResultNone is what a run with a policy says when the policy chose
	// no row, in the words of this screen (DEC-345).
	RecipeResultNone Key = "recipe.result.none"
	// What a run would do with the dataset of the recipe, counted from the
	// draws the run makes: the rows it chooses, and why nothing would be damaged
	// when that is none. The words of this screen for what the take screen says
	// about a file, because a recipe has rows and a policy.
	RecipePlanDataset    Key = "recipe.plan.dataset"
	RecipePlanChosen     Key = "recipe.plan.chosen"
	RecipePlanNoRows     Key = "recipe.plan.no-rows"
	RecipePlanNoneChosen Key = "recipe.plan.none-chosen"
	// What the card says about the damage a recipe orders (DEC-252): that the
	// rows of the sample are the rows before it, and that an extra form of the
	// manifest has nothing to export when the recipe orders none.
	RecipeSampleBeforeDamage Key = "recipe.sample-before-damage"
	RecipeFormUnused         Key = "recipe.form-unused"
	// RunWritten and RunWrittenCount are the line under a run in flight on
	// both screens that run, this one and Damage a file, saying how many
	// records it has written so far of how many it writes (UX-GUI-005). The
	// count takes the two numbers in that order.
	RunWritten      Key = "run.written"
	RunWrittenCount Key = "run.written.count"
)

// The keys more than one screen asks for.
const (
	// The line a person can paste into a terminal to get the same thing.
	// docs/08 asks for this on every screen that produces something, and says
	// why: without it the window and the terminal stop being one product.
	CommandHeading Key = "command.heading"
	CommandCopy    Key = "command.copy"
	CommandCopied  Key = "command.copied"

	// One line at the top of each screen saying what it is for. The column
	// gives a screen its name, and a name is not a purpose: somebody opening
	// this window for the first time read "Take and corrupt", the name of that
	// screen until 2026-10-21, and learned nothing about what it would do to
	// their file.
	PurposeTake     Key = "purpose.take"
	PurposeRecipe   Key = "purpose.recipe"
	PurposeManifest Key = "purpose.manifest"
	PurposeAbout    Key = "purpose.about"
)

// windowKeys is every key of this file: the window itself, the About screen,
// the recipe editor and what several screens share. Every other screen has a
// file with its keys and a list of its own, and Keys joins them all.
var windowKeys = []Key{
	ToolkitOpen, ToolkitSave, ToolkitCancel, ToolkitFile, ToolkitFolder, ToolkitNewFolder,
	ToolkitCreateFolder, ToolkitName, ToolkitParent, ToolkitShowHiddenFiles, ToolkitEnterFilename,
	ToolkitOK, ToolkitError, ToolkitYes, ToolkitNo, ToolkitCut, ToolkitCopy, ToolkitPaste,
	ToolkitSelectAll, ToolkitUndo, ToolkitRedo, ToolkitQuit, ToolkitSelectOne,
	WindowTitle, WindowNotOpened, WindowNotOpenedReason, WindowNotOpenedDo,
	WindowSoftwareAgain, WindowSoftwareDrawing, WindowSoftwareNotShipped, WindowSoftwareNotLoaded,
	WindowSoftwareNotBeside, WindowSoftwareNotReadable, WindowSoftwareStartFailed, WindowSoftwareDidNotHelp,
	ScreenAbout, ScreenManifest, ScreenTake, ScreenRecipe, ScreenQuick,
	SidebarGroupMake, SidebarGroupCheck, SidebarOffline,
	SidebarLinkProject, SidebarLinkSupport, SidebarLinkRefusedTitle, SidebarLinkRefusedBody,
	SidebarLinkRefusedReason,
	FolderOpen, FolderRefusedTitle, FolderRefusedBody, FolderRefusedReason, FolderRefusedMissing,
	FolderThere, FolderThereStops, FolderThereReplaces, FolderTakenDo,

	CommandHeading, CommandCopy, CommandCopied,
	PurposeTake, PurposeRecipe, PurposeManifest, PurposeAbout, AboutSaveJSON,

	AboutHeadingVersions, AboutHeadingLicenses, AboutHeadingComponents,
	AboutHeadingData, AboutHeadingNotices,
	AboutVersionTool, AboutVersionCatalog, AboutVersionManifest, AboutVersionRecipe,
	AboutLicenseAuthor, AboutLicenseCode, AboutLicenseSpec,
	AboutColumnModule, AboutColumnSource, AboutColumnAsset,
	AboutColumnVersion, AboutColumnLicense, AboutColumnChecked,
	AboutCountModule, AboutCountModules, AboutCountList, AboutCountLists,
	AboutCountSource, AboutCountSources, AboutCountAsset, AboutCountAssets,
	AboutEmptyComponents, AboutEmptyData,
	AboutHeadingEmbedded, AboutEmptyEmbedded, AboutSaveNotices,
	AboutHeadingKept, AboutKeptWhat, AboutKeptIn, AboutForget, AboutForgetWhat, AboutForgotten,

	RecipeEmpty, RecipePlaceholder, RecipeChecking, RecipeName, RecipeEditorKeys,
	RecipeKeyVersion, RecipeKeySeed, RecipeKeyLocale, RecipeKeyName, RecipeKeyTag,
	RecipeKeyEntities, RecipeKeyOutput, RecipeKeyPolicy,
	RecipeKeyCount, RecipeKeyPrimaryKey, RecipeKeyFields, RecipeKeyConsistency, RecipeKeyBelongsTo,
	RecipeKeyType, RecipeKeyGenerator, RecipeKeyUnique, RecipeKeyRequired, RecipeKeyMaxLength,
	RecipeKeyCountedIn, RecipeKeyEmpty, RecipeKeyValues, RecipeKeyMinValue, RecipeKeyMaxValue,
	RecipeKeyLayers, RecipeKeyRows, RecipeKeyPerRow, RecipeKeyExcludeFields,
	RecipeKeyFormat, RecipeKeyDialect, RecipeKeyCreateTables, RecipeKeyDir, RecipeKeyFilePerEntity, RecipeKeyEncoding,
	RecipeKeyDelimiter,
	RecipeValueVersion, RecipeValueTypeInteger, RecipeValueTypeDecimal, RecipeValueTypeBoolean,
	RecipeValueTypeUUID, RecipeValueTypeDate, RecipeValueTypeTime, RecipeValueTypeDateTime,
	RecipeValueCountedInCharacters, RecipeValueCountedInBytes, RecipeValueCountedInGraphemes,
	RecipeValueFormatCSV, RecipeValueFormatJSON, RecipeValueFormatJSONL, RecipeValueFormatSQL,
	RecipeValueDialectPostgreSQL, RecipeValueDialectMySQL, RecipeValueDialectSQLServer,
	RecipeValueDialectSQLite, RecipeValueDialectOracle,
	RecipeValueConsistencyMatches, RecipeValueConsistencyDerivedFrom,
	RecipeExample, RecipeCanGenerate, RecipeGenerator, RecipeGenerators,
	RecipeNotIn, RecipeNothingToDrawFrom,
	RecipeHeadingRecipe, RecipeHeadingDescribes, RecipeHeadingResult, RecipeHeadingProblems,
	RecipeProblemsGoTo, RecipeStepGenerate,
	RecipeNoObjections, RecipeLine, RecipeAllowed, RecipeTry,
	RecipeUnchecked, RecipeEntity, RecipeEntities, RecipeField, RecipeFields,
	RecipeShowing, RecipeOf, RecipeRow, RecipeRows, RecipeNoRows, RecipeNoFields,
	RecipeAsText, RecipeParentOutside, RecipeRefused, RecipeCrashed, RecipeWillNotDo,
	RecipeWriteTo, RecipeChooseDir, RecipeReplace, RecipeGenerate, RecipeStopRun,
	RecipeCommandFile, RecipeCommandExample, RecipeCommandSaved, RecipeCommandUnsaved,
	RecipeOpen, RecipeSave, RecipeSaveAs, RecipeFileOpening, RecipeFileSaving, RecipeFileNone,
	RecipeFileChanged, RecipeNotOpened, RecipeNotSaved, RecipeKeepTitle, RecipeKeepUntitled,
	RecipeKeepChanged, RecipeKeepDiscard, RecipeChangedTitle, RecipeChangedOnDisk, RecipeReplaceFile,
	RecipePlanWrites, RecipeNeedDirectory, RecipeOutAtHome, RecipeDirHint, RecipeWriting, RecipeStopping,
	RunWritten, RunWrittenCount,
	RecipeResultWritten, RecipeResultRows, RecipeIn, RecipeRunStopped, RecipeRunFailed,
	RecipeResultNone,
	RecipePlanDataset, RecipePlanChosen, RecipePlanNoRows, RecipePlanNoneChosen,
	RecipeSampleBeforeDamage, RecipeFormUnused,
}

// The catalogue travels inside the binary, because a window that needs a file
// beside it to name its own buttons is a window that breaks when somebody
// moves the executable.
//
//go:embed locales/en.yaml
var englishBytes []byte

// Catalogue is one language.
//
// The words are reached through a function rather than held as a map, so that
// the catalogue every build carries can be read the first time somebody asks
// for a word instead of when the program starts (English).
type Catalogue struct {
	language string
	words    func() map[Key]string
}

// English is the catalogue every build carries.
//
// # Why it is parsed on the first lookup and not at start
//
// Because the command line imports this package, and a run of qadg that asks
// for no sentence from here, which is nearly every run, would still pay for
// reading the whole file. Measured on 2026-12-15 on the 51 725 bytes of the
// file: a median of 3.2 to 4.5 ms per parse in three processes of 40 parses
// each, the first of each dropped, on every start of every command (DEC-376).
// It is parsed once and then kept, and asking from several goroutines at once
// still parses it once. The building once is corpus.Once, the one place the
// product builds something on first use, so this file needs no lock of its own
// and no entry of its own in guard.ConcurrencyAllowed.
//
// Parsing here can fail only if the embedded file stops being the file this
// package ships, which a test rules out, so the failure is turned into a
// catalogue that answers with its own keys rather than into a panic that takes
// the window down.
var English = Catalogue{language: "en", words: corpus.Once(func() map[Key]string {
	loaded, err := Parse("en", englishBytes)
	if err != nil {
		return map[Key]string{}
	}
	return loaded.text()
})}

// Parse reads a catalogue from the bytes of a locale file.
func Parse(language string, raw []byte) (Catalogue, error) {
	var flat map[string]string
	if err := yaml.Unmarshal(raw, &flat); err != nil {
		return Catalogue{}, fmt.Errorf("the %s catalogue is not readable: %w", language, err)
	}
	text := make(map[Key]string, len(flat))
	for name, value := range flat {
		text[Key(name)] = value
	}
	return Catalogue{language: language, words: func() map[Key]string { return text }}, nil
}

// text is every word of the catalogue, and nothing for a catalogue that was
// never filled, so the zero value answers every key with the key itself.
func (c Catalogue) text() map[Key]string {
	if c.words == nil {
		return nil
	}
	return c.words()
}

// Language is the code of this catalogue.
func (c Catalogue) Language() string { return c.language }

// T is the text for a key.
//
// A missing key answers with the key itself. That is deliberate and it is the
// least bad of the three options: an empty string leaves a control with no
// label and looks like a layout fault, a panic takes down a window over a
// missing sentence, and the key at least names what is missing to whoever sees
// it. The pair of tests that close the register makes it unreachable in this
// build.
func (c Catalogue) T(key Key) string {
	if value, found := c.text()[key]; found {
		return value
	}
	return string(key)
}

// Counted is a number with the thing it counts, in whichever of the two forms
// of the word fits it.
//
// # Why here rather than in each screen
//
// Written first in the take screen, then twice more in the manifest browser and
// the recipe screen as copies of each other, and a fourth copy would have come
// with the About screen on 2026-09-23. The two forms are the catalogue's, so
// the choice between them belongs beside the catalogue. The same limit as the
// note on QuickValuesCounted: a language whose number governs more than two
// forms needs a count aware catalogue, not a third key (B-184).
//
// Every screen counts through this since 2026-09-24 (B-294). The take screen
// was the last, and it was also the one adding a letter to a word written in
// the code, so its two words became keys on the way.
func (c Catalogue) Counted(many int, one, rest Key) string {
	if many == 1 {
		return strconv.Itoa(many) + " " + c.T(one)
	}
	return strconv.Itoa(many) + " " + c.T(rest)
}

// Names lists every key the catalogue carries, sorted, so a test comparing it
// against the constants is not also comparing two orderings.
func (c Catalogue) Names() []Key {
	text := c.text()
	return slices.Sorted(maps.Keys(text))
}
