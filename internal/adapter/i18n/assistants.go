package i18n

// The keys of what a person does with the text that adds this program to an
// assistant app. The command line prints the sentence and the window shows it
// (DEC-406). In each %[1]s is the app, %[2]s its settings file and %[3]s the
// name of this program there.
const (
	AssistantsRunTheLine      Key = "assistants.run-the-line"
	AssistantsFromItsSettings Key = "assistants.from-its-settings"
	AssistantsAddToTheFile    Key = "assistants.add-to-the-file"
	AssistantsAddAtTheEnd     Key = "assistants.add-at-the-end"
	AssistantsFillIn          Key = "assistants.fill-in"
)

// The keys of the Settings screen, which is where the window lets a person allow
// assistants anything.
const (
	ScreenSettings       Key = "screen.settings"
	PurposeSettings      Key = "purpose.settings"
	SettingsHeading      Key = "settings.heading"
	SettingsStepAllow    Key = "settings.step.allow"
	SettingsRead         Key = "settings.read"
	SettingsReadNote     Key = "settings.read.note"
	SettingsWrite        Key = "settings.write"
	SettingsWriteNote    Key = "settings.write.note"
	SettingsStepFolders  Key = "settings.step.folders"
	SettingsFoldersNote  Key = "settings.folders.note"
	SettingsFoldersNone  Key = "settings.folders.none"
	SettingsFolderAdd    Key = "settings.folder.add"
	SettingsFolderRemove Key = "settings.folder.remove"
	SettingsStepApp      Key = "settings.step.app"
	SettingsApp          Key = "settings.app"
	SettingsAppOther     Key = "settings.app.other"
	SettingsCopy         Key = "settings.copy"
	SettingsTry          Key = "settings.try"
	SettingsKeptIn       Key = "settings.kept.in"
	SettingsKept         Key = "settings.kept"
	SettingsReading      Key = "settings.reading"
	PickAssistantsTitle  Key = "pick.assistants.title"
)

// assistantKeys is every key of this file, for the register of keys.
var assistantKeys = []Key{
	AssistantsRunTheLine, AssistantsFromItsSettings, AssistantsAddToTheFile, AssistantsAddAtTheEnd, AssistantsFillIn,
	ScreenSettings, PurposeSettings, SettingsHeading,
	SettingsStepAllow, SettingsRead, SettingsReadNote, SettingsWrite, SettingsWriteNote,
	SettingsStepFolders, SettingsFoldersNote, SettingsFoldersNone, SettingsFolderAdd, SettingsFolderRemove,
	SettingsStepApp, SettingsApp, SettingsAppOther, SettingsCopy, SettingsTry, SettingsKeptIn, SettingsKept, SettingsReading, PickAssistantsTitle,
}
