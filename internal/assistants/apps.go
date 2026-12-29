package assistants

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
)

// ServerName is what this program is called in the settings of every assistant
// app, the same everywhere, so a person finds it in any of them.
const ServerName = "qa-data-generator"

// App is an assistant app that starts a server on this computer.
type App struct {
	// ID is the name of the app in a command.
	ID string
	// Name is the product name, the same in every language. Empty for Other.
	Name string
	// File is the settings file the text goes into, from the home folder and
	// with slashes. Empty where there is none, or where the app opens it itself.
	File string

	shape func(words []string, windows bool) string
	howTo i18n.Key
}

// Other is the id of the entry for an app this program has no text for.
const Other = "other"

// Apps are the assistant apps, in the order they are offered. Each one's place
// for a server that starts as a command was read from its own documentation on
// 2026-12-07, for Bean Network Tester. Only apps that start the server on this
// computer are here: one whose servers are reached by an address from its
// maker's cloud cannot use a program that listens to nothing.
//
// Grok Build has the file of Cursor on purpose. Its own documentation names
// ~/.cursor/mcp.json as the one for every project, read by its window and by its
// terminal alike (docs.x.ai/build/agents-window/mcp, read on 2026-12-24). The
// ~/.grok/config.toml it also has is described for the terminal alone.
func Apps() []App {
	return []App{
		{ID: "claude-desktop", Name: "Claude Desktop", shape: sharedJSON, howTo: i18n.AssistantsFromItsSettings},
		{ID: "claude-code", Name: "Claude Code", shape: claudeCodeLine, howTo: i18n.AssistantsRunTheLine},
		{ID: "vs-code", Name: "VS Code", File: ".copilot/mcp-config.json", shape: copilotJSON, howTo: i18n.AssistantsAddToTheFile},
		{ID: "codex", Name: "Codex / ChatGPT", File: ".codex/config.toml", shape: codexTOML, howTo: i18n.AssistantsAddAtTheEnd},
		{ID: "gemini-cli", Name: "Gemini CLI", File: ".gemini/settings.json", shape: sharedJSON, howTo: i18n.AssistantsAddToTheFile},
		{ID: "grok-build", Name: "Grok Build", File: ".cursor/mcp.json", shape: sharedJSON, howTo: i18n.AssistantsAddToTheFile},
		{ID: "kimi-code", Name: "Kimi Code", File: ".kimi-code/mcp.json", shape: sharedJSON, howTo: i18n.AssistantsAddToTheFile},
		{ID: "qwen-code", Name: "Qwen Code", File: ".qwen/settings.json", shape: sharedJSON, howTo: i18n.AssistantsAddToTheFile},
		{ID: Other, shape: fields, howTo: i18n.AssistantsFillIn},
	}
}

// AppIDs is every app by the name it has in a command.
func AppIDs() []string {
	var ids []string
	for _, app := range Apps() {
		ids = append(ids, app.ID)
	}
	return ids
}

// AppByID is one app of the list.
func AppByID(id string) (App, bool) {
	all := Apps()
	at := slices.IndexFunc(all, func(app App) bool { return app.ID == id })
	if at < 0 {
		return App{}, false
	}
	return all[at], true
}

// HowTo is what a person does with the text of Setup, the same sentence on the
// command line and in the window.
func (a App) HowTo(text i18n.Catalogue) string {
	// Not fmt, which would add what it was given and not asked for to the
	// sentence that names neither the app nor its file.
	return strings.NewReplacer("%[1]s", a.Name, "%[2]s", a.File, "%[3]s", ServerName).Replace(text.T(a.howTo))
}

// Setup is the text that adds this program to the app. program is the full path
// of qadg: an app starts its servers in a folder of its own choosing and, on
// macOS, without the PATH of a terminal.
func (a App) Setup(program string, windows bool) string {
	return a.shape([]string{program, commandline.MCP}, windows)
}

// server is one entry of the file shape most apps share.
type server struct {
	Type    string   `json:"type,omitempty"`
	Command string   `json:"command"`
	Args    []string `json:"args"`
	Tools   []string `json:"tools,omitempty"`
}

// file is the settings file of an app with this one server in it.
func (s server) file() string {
	// A server is strings and lists of strings, which always encode.
	text, _ := json.MarshalIndent(map[string]map[string]server{"mcpServers": {ServerName: s}}, "", "  ")
	return string(text)
}

func sharedJSON(words []string, _ bool) string {
	return server{Command: words[0], Args: words[1:]}.file()
}

// copilotJSON is the shape of Copilot in VS Code. Its tools say which tools of
// the server the assistant may use, and * is all of them.
func copilotJSON(words []string, _ bool) string {
	return server{Type: "stdio", Command: words[0], Args: words[1:], Tools: []string{"*"}}.file()
}

func codexTOML(words []string, _ bool) string {
	var args []string
	for _, word := range words[1:] {
		args = append(args, tomlString(word))
	}
	return fmt.Sprintf("[mcp_servers.%s]\ncommand = %s\nargs = [%s]", ServerName, tomlString(words[0]), strings.Join(args, ", "))
}

// tomlString is text as a TOML basic string. A JSON string is one already, the
// two sharing the quotes and every escape the encoder writes, except for DEL,
// which JSON leaves as it is and TOML does not allow.
func tomlString(text string) string {
	quoted, _ := json.Marshal(text)
	return strings.ReplaceAll(string(quoted), "\x7f", `\`+"u007F")
}

// claudeCodeLine is the line that adds the server for every project of the
// person.
//
// The two dashes are quoted for PowerShell, which takes a bare pair as its own
// mark on the way into a script: through the claude.ps1 that npm installs they
// never reached claude, which then refused the word after them (measured in
// Bean Network Tester on 2026-12-08, PowerShell 7.7 and 5.1).
func claudeCodeLine(words []string, windows bool) string {
	end := "--"
	if windows {
		end = `"--"`
	}
	return "claude mcp add --transport stdio --scope user " + ServerName + " " + end + " " + line(words, windows)
}

func fields(words []string, windows bool) string {
	return "command: " + words[0] + "\narguments: " + line(words[1:], windows)
}

func line(words []string, windows bool) string {
	quoted := make([]string, len(words))
	for i, word := range words {
		quoted[i] = commandline.QuoteFor(word, windows)
	}
	return strings.Join(quoted, " ")
}
