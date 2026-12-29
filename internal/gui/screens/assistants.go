package screens

// The Settings screen in its states.

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/gui/background"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
	"github.com/donislawdev/qadatagenerator/internal/gui/settingsview"
)

// Assistants is what the Settings screen finds when it is opened.
type Assistants struct {
	// Allowed is what the person allowed before.
	Allowed assistants.Settings
	// App is the assistant app chosen in the list, by its name in a command.
	App string
	// Adds is a folder chosen in the chooser, the way pressing Add a folder does.
	Adds string
	// NoProgram is a window with no command line beside it.
	NoProgram bool
	// Reading leaves the first look at the file unanswered.
	Reading bool
}

// picturedPermission keeps the permission in memory, so a picture changes
// nothing that an assistant on this computer is held to.
type picturedPermission struct{ set assistants.Settings }

func (p *picturedPermission) Load() (assistants.Settings, error) { return p.set, nil }

func (p *picturedPermission) Change(edit func(assistants.Settings, error) (assistants.Settings, error)) (assistants.Settings, error) {
	set, err := edit(p.set, nil)
	if err == nil {
		p.set = set
	}
	return p.set, err
}

// Folder answers in the words of the real one, which refuses a folder of another
// computer before it asks the disk anything.
func (p *picturedPermission) Folder(named string) (string, error) {
	return assistants.At("").Folder(named)
}

func (p *picturedPermission) Path() string { return `C:\Users\you\.qa-data-generator\assistants.json` }

// picturedChoice is a chooser that answers one folder at once.
type picturedChoice string

func (p picturedChoice) Pick(_ pick.Ask, answered pick.Answer) bool {
	answered(string(p), nil)
	return true
}

// settingsScreen builds the Settings screen, which reads what is allowed when the
// frame opens it.
func settingsScreen(text i18n.Catalogue, state Assistants) *settingsview.View {
	kept := &picturedPermission{set: state.Allowed}
	computer := settingsview.Computer{
		Windows:    true,
		Permission: func() (settingsview.Permission, error) { return kept, nil },
		Program: func() (string, error) {
			if state.NoProgram {
				return assistants.Beside("Downloads/qadg-gui.exe", true)
			}
			return `C:\Program Files\QA Data Generator\qadg.exe`, nil
		},
	}
	read := background.ReadHere
	if state.Reading {
		read = readingFor(true)
	}
	return settingsview.New(text, computer, read, picturedChoice(state.Adds), nil)
}

// settleAssistants takes the open screen to its state through the calls a person
// makes.
func settleAssistants(screen *settingsview.View, state Assistants) {
	if state.App != "" {
		screen.Choose(state.App)
	}
	if state.Adds != "" {
		screen.AddFolder()
	}
}

// assistantStates are the states of the Settings screen.
func assistantStates() []State {
	return []State{
		{
			Name: "settings-off",
			Purpose: "what a person finds after installing: nothing allowed, no folder, and the text " +
				"for the first app of the list",
			Screen: screenSettings,
		},
		{
			Name: "settings-allowed",
			Purpose: "both permissions given and two folders added, one with a name longer than its row, " +
				"with an app that is set up by one line for a terminal",
			Screen: screenSettings,
			Assistants: Assistants{App: "claude-code", Allowed: assistants.Settings{Read: true, Act: true, Folders: []string{
				`C:\Projects\shop\test-data`,
				`D:\Work\A customer with a long name\2026\Regression\Order import\Generated records for the nightly run\sets`,
			}}},
		},
		{
			Name: "settings-refused",
			Purpose: "a folder that may not be opened, with the reason where it was asked for, and a " +
				"window that has no command line beside it to give to an app",
			Screen:     screenSettings,
			Assistants: Assistants{Adds: `\\server\share\test-data`, NoProgram: true, Allowed: assistants.Settings{Read: true}},
		},
		{
			Name:       "settings-reading",
			Purpose:    "the moment before the permission has been read, with nothing to press yet",
			Screen:     screenSettings,
			Assistants: Assistants{Reading: true},
		},
	}
}
