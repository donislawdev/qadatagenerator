package i18n

// The keys of the chooser of files and folders (DEC-351).
const (
	// PickEveryFile is the last kind of file a chooser offers, after the
	// kinds the screen asked for, so that a file named in a way nobody
	// foresaw can still be chosen.
	PickEveryFile Key = "pick.every-file"

	// The titles of the choosers, one for each thing the window asks for.
	PickDamageTitle   Key = "pick.damage.title"
	PickOutTitle      Key = "pick.out.title"
	PickManifestTitle Key = "pick.manifest.title"
	PickResponseTitle Key = "pick.response.title"
	PickRecipeTitle   Key = "pick.recipe.title"
	PickAPITitle      Key = "pick.api.title"
	PickSaveAsTitle   Key = "pick.save-as.title"
	PickReportTitle   Key = "pick.report.title"
	PickResultTitle   Key = "pick.result.title"

	// The kinds of file the choosers offer first.
	PickSortText    Key = "pick.sort.text"
	PickSortRecipe  Key = "pick.sort.recipe"
	PickSortAPI     Key = "pick.sort.api"
	PickSortJSON    Key = "pick.sort.json"
	PickSortAnswers Key = "pick.sort.answers"
	PickSortJUnit   Key = "pick.sort.junit"

	// The dialog a file to write is chosen in where the system has no
	// chooser of its own, and the answers it can give back. The question
	// before a file is replaced takes its title and its button from the one
	// the recipe screen asks, which are the same words for the same act.
	PickSaveWhere    Key = "pick.save.where"
	PickSaveField    Key = "pick.save.field"
	PickSaveFolder   Key = "pick.save.folder"
	PickSaveNotWhole Key = "pick.save.not-whole"
	PickSaveIsFolder Key = "pick.save.is-folder"
	PickSaveNoFolder Key = "pick.save.no-folder"
	PickReplaceSays  Key = "pick.replace.says"

	// What the window says while the chooser of the system is open in a
	// window of its own, which does not hold this one still, and the answer
	// that closes it from here.
	PickWaiting Key = "pick.waiting"
	PickStop    Key = "pick.stop"
	// PickNotHere follows an address the chooser of the system answered with
	// that is not a file on a disk of this computer.
	PickNotHere Key = "pick.not-here"
)

// pickKeys is every key of this file. Keys, beside the keys of the screens, is
// what the test closes.
var pickKeys = []Key{
	PickEveryFile, PickDamageTitle, PickOutTitle, PickManifestTitle, PickResponseTitle,
	PickRecipeTitle, PickAPITitle, PickSaveAsTitle, PickReportTitle, PickResultTitle, PickSortText, PickSortRecipe,
	PickSortAPI, PickSortJSON,
	PickSortAnswers, PickSortJUnit, PickSaveWhere, PickSaveField, PickSaveFolder, PickSaveNotWhole, PickSaveIsFolder,
	PickSaveNoFolder, PickReplaceSays, PickWaiting, PickStop, PickNotHere,
}
