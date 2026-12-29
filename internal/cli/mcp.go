package cli

import (
	"encoding/json"
	"flag"
	"io"
	"runtime"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/mcp"
)

// The words after mcp. Public, like the name of the verb.
const (
	mcpAllow  = "allow"
	mcpDeny   = "deny"
	mcpStatus = "status"
	mcpConfig = "config"

	// The two levels a person allows (DEC-406).
	mcpRead = "read"
	mcpAct  = "act"
)

type mcpFlags struct {
	folder *string
}

func declareMCP(set *flag.FlagSet) *mcpFlags {
	return &mcpFlags{folder: set.String("folder", "", "")}
}

// mcpWith is what assistants may do, how to add this program to an app, and the
// server itself, once its arguments have been read (DEC-406).
//
// The server is the verb without a word after it, because that is the line in
// the settings of every app and it stays short there.
func mcpWith(out *streams, given parsed[*mcpFlags]) int {
	folder, folderGiven := *given.own.folder, isSet(given.set, "folder")
	word, rest := "", given.rest
	if len(rest) > 0 {
		word, rest = rest[0], rest[1:]
	}
	switch {
	case word == mcpAllow && len(rest) == 1 && (rest[0] == mcpRead || rest[0] == mcpAct):
		return mcpChange(out, given, func(store assistants.Store) (changing, error) {
			return allowing(store, rest[0] == mcpAct, folder, folderGiven)
		})
	case word == mcpDeny && (len(rest) == 0 || len(rest) == 1 && rest[0] == mcpAct):
		return mcpChange(out, given, func(assistants.Store) (changing, error) {
			return denying(len(rest) == 1, folder, folderGiven), nil
		})
	case folderGiven:
		return usage(out, problem{what: problemMCPFolder, why: problemMCPFolderWhy,
			allowed: problemMCPFolderAllowed, instead: problemMCPDo})
	case word == mcpStatus && len(rest) == 0:
		return mcpChange(out, given, nil)
	case *given.flags.json:
		return usage(out, problem{what: problemMCPJSON, why: problemMCPJSONWhy,
			allowed: problemMCPJSONAllowed, instead: "qadg mcp status --json"})
	case word == mcpConfig:
		return configure(out, rest)
	case word == "":
		return serveAssistant(out)
	}
	return usage(out, problem{what: problemMCPWords + strings.Join(given.rest, " "), why: problemMCPWordsWhy,
		allowed: problemMCPWordsAllowed, instead: problemMCPDo})
}

// changing is one change of the permission, as assistants.Store takes it.
type changing = func(set assistants.Settings, unusable error) (assistants.Settings, error)

// allowing only ever adds. The way to take a permission back is deny, so a line
// says which way it goes.
func allowing(store assistants.Store, act bool, folder string, given bool) (changing, error) {
	full := ""
	if given {
		var err error
		if full, err = store.Folder(folder); err != nil {
			return nil, err
		}
	}
	return func(set assistants.Settings, _ error) (assistants.Settings, error) {
		// A file that cannot be used counts as nothing allowed, and giving the
		// permission again is what its own message says to do.
		set.Read, set.Act = true, set.Act || act
		if given {
			set = set.With(full)
		}
		return set, nil
	}, nil
}

// denying takes back what is named, and everything when nothing is.
func denying(act bool, folder string, given bool) changing {
	return func(set assistants.Settings, unusable error) (assistants.Settings, error) {
		if !act && !given {
			return assistants.Settings{}, nil
		}
		if unusable != nil {
			return set, unusable
		}
		set.Act = set.Act && !act
		if !given {
			return set, nil
		}
		left, was := set.Without(folder)
		if !was {
			open := problemMCPNoneOpen
			if len(set.Folders) > 0 {
				open = problemMCPOpenNow + fault.Listed(set.Folders)
			}
			return set, fault.New(fault.Usage, fault.Named(folder)+problemMCPNotOpen).DoInstead(open)
		}
		return left, nil
	}
}

// mcpChange changes the permission, or leaves it when there is no change to
// make, and says what is allowed then. So a person never has to ask separately
// whether it took.
func mcpChange(out *streams, given parsed[*mcpFlags], change func(assistants.Store) (changing, error)) int {
	store, err := assistants.Open()
	if err != nil {
		return fail(out, err)
	}
	var set assistants.Settings
	if change == nil {
		set, err = store.Load()
	} else {
		var edit changing
		if edit, err = change(store); err == nil {
			set, err = store.Change(edit)
		}
	}
	if err != nil {
		return fail(out, err)
	}
	if !*given.flags.json {
		out.emit(allowedNow(set))
		return finish(out, codeOK)
	}
	encoded, err := json.Marshal(mcpAllowed{Read: set.Read, Act: set.Act, Folders: append([]string{}, set.Folders...), File: store.Path()})
	if err != nil {
		return fail(out, fault.Wrap(fault.Runtime, err, "cannot write what is allowed as JSON"))
	}
	out.emit(string(encoded))
	return finish(out, codeOK)
}

// mcpAllowed is what is allowed, for a script.
type mcpAllowed struct {
	Read    bool     `json:"read"`
	Act     bool     `json:"act"`
	Folders []string `json:"folders"`
	File    string   `json:"file"`
}

// allowedNow is what is allowed, as a person reads it.
func allowedNow(set assistants.Settings) string {
	if !set.Read {
		return mcpNothingAllowed
	}
	lines := []string{mcpMayRead, mcpMayNotAct}
	if set.Act {
		lines[1] = mcpMayAct
	}
	if len(set.Folders) == 0 {
		return strings.Join(append(lines, mcpNoFolder), "\n")
	}
	lines = append(lines, mcpOpenFolders)
	for _, folder := range set.Folders {
		lines = append(lines, "  "+fault.Named(folder))
	}
	return strings.Join(lines, "\n")
}

// configure prints what adds this program to an app. The text goes to the data
// channel and what to do with it to the log, so it can be piped into a file.
func configure(out *streams, rest []string) int {
	named := strings.Join(rest, " ")
	app, known := assistants.AppByID(named)
	if !known {
		what := problemMCPApp
		if named != "" {
			what = problemMCPUnknownApp + fault.Named(named)
		}
		return usage(out, problem{what: what, why: problemMCPAppWhy,
			allowed: strings.Join(assistants.AppIDs(), ", "), instead: "qadg mcp config claude-code"})
	}
	if out.program == "" {
		return fail(out, fault.New(fault.IO, problemMCPProgram).DoInstead(problemMCPProgramDo))
	}
	out.note(app.HowTo(i18n.English))
	out.emit(app.Setup(out.program, runtime.GOOS == "windows"))
	return finish(out, codeOK)
}

// serveAssistant is the server, on the two channels the app holds.
func serveAssistant(out *streams) int {
	// A person who types this to see what happens gets told rather than left
	// with a program that waits.
	if out.in == nil || out.typed {
		return usage(out, problem{what: problemMCPTyped, why: problemMCPTypedWhy,
			allowed: problemMCPWordsAllowed, instead: problemMCPDo})
	}
	store, err := assistants.Open()
	if err != nil {
		return fail(out, err)
	}
	watcher := watchSignals()
	defer watcher.release()
	ctx, end := watcher.context()
	defer end()
	mcp.Serve(ctx, mcp.Connection{Store: store, Run: out.runFor, In: out.in, Out: out.data, Log: out.log})
	if err := watcher.Stopped(); err != nil {
		return fail(out, err)
	}
	return finish(out, codeOK)
}

// runFor runs one command for an assistant, inside this process and with
// channels of its own.
//
// Never the one that says what assistants may do. No tool asks for it, and here
// is where that holds whatever a tool is changed to do.
func (s *streams) runFor(command mcp.Command, halt generate.Halt, data, log io.Writer) mcp.Ending {
	if command.Verb == commandMCP {
		return mcp.Refused
	}
	code := s.again(Environment{Args: command.Args(), Stdin: strings.NewReader(command.Stdin), Stdout: data, Stderr: log,
		From: command.From, Halt: halt})
	switch exitCode(code) {
	case codeOK, codeExpectation, codeInvalid:
		// The last two are findings about somebody's application or data, which
		// is what was asked for.
		return mcp.Done
	case codeInterrupted, codeTerminated:
		return mcp.Stopped
	default:
		return mcp.Refused
	}
}

// What is allowed, in the words of the terminal.
const (
	mcpNothingAllowed = `AI assistants are not allowed to use qadg.
To let them ask, plan and read files in a folder: qadg mcp allow read --folder <dir>
To let them make files there as well: qadg mcp allow act --folder <dir>`
	mcpMayRead     = "AI assistants may ask what qadg can make, plan it, and read files in the open folders."
	mcpMayAct      = "They may make new files there as well. They never write over a file or delete one."
	mcpMayNotAct   = "They may not make files. To allow it: qadg mcp allow act"
	mcpNoFolder    = "No folder is open, so for now they can only ask, plan and check values. To open one: qadg mcp allow read --folder <dir>"
	mcpOpenFolders = "Open folders:"

	problemMCPWords        = "mcp does not take "
	problemMCPWordsWhy     = "it says what an AI assistant may do, and each word after it stands for one thing"
	problemMCPWordsAllowed = "allow read, allow act, deny, deny act, status, or config and the name of an app"
	problemMCPDo           = "qadg help mcp"

	problemMCPFolder        = "--folder is given where no folder is opened or closed"
	problemMCPFolderWhy     = "only allow opens a folder to assistants and only deny closes one"
	problemMCPFolderAllowed = "--folder with allow read, allow act, deny or deny act"

	problemMCPJSON        = "this part of mcp has no machine readable form"
	problemMCPJSONWhy     = "ignoring the request would leave a pipeline parsing text meant for a person"
	problemMCPJSONAllowed = "--json with status, allow or deny"

	problemMCPNotOpen  = " is not open to assistants"
	problemMCPNoneOpen = "no folder is open now"
	problemMCPOpenNow  = "name one that is: "

	problemMCPApp        = "mcp config needs the app to set up"
	problemMCPUnknownApp = "mcp config has no text for "
	problemMCPAppWhy     = "each app keeps the programs it may start in a place and a form of its own"

	problemMCPProgram   = "this program cannot tell where it is installed, so there is nothing to give the app"
	problemMCPProgramDo = "start qadg by its full path and run the command again"

	problemMCPTyped    = "this is the server an assistant app starts, and here a person did"
	problemMCPTypedWhy = "it answers the app over standard input and output, so in a terminal it would only wait"
)
