package cli

// What every command and every flag says about itself, and the help built from
// it. The rest of the words of this surface are in messages.go, under the rules
// written there, and the words of the settings of a generator in settings.go.

import (
	"fmt"
	"sort"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/infer"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestexport"
	"github.com/donislawdev/qadatagenerator/internal/adapter/responsefile"
	"github.com/donislawdev/qadatagenerator/internal/assistants"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// flagDoc is one entry of the single list of flags.
//
// The help text renders this list and the failure that names what would be
// accepted reads the same list. Two lists would answer the same question
// differently the first time somebody adds a flag and updates one of them.
type flagDoc struct {
	// shown is how the flag appears in the help text.
	shown string
	// names is every spelling accepted for it.
	names []string
	// what says what the flag does, in one sentence.
	what string
}

// localeFlagDoc is --locale, which every verb taking it spells the same way and
// uses for something of its own.
func localeFlagDoc(what string) flagDoc {
	return flagDoc{"--locale <name>", []string{"--locale"}, what}
}

// commandDoc is everything one verb says about itself.
//
// # Why the verbs describe themselves in one place
//
// The list of commands in the help, the help of a single command, the names the
// dispatcher accepts and the refusal that names what would have worked all
// answer the same question. Until 2026-08-05 three of them were written by
// hand, and two were wrong from the day the second verb was released. A reader
// cannot tell prose about the code from the code, so the prose has to be the
// code.
type commandDoc struct {
	// name is the verb as typed. It is a frozen contract from the first release.
	name string
	// summary is the one line in the list of commands.
	summary string
	// arguments is what follows the verb in the usage pattern, or empty.
	arguments string
	// what says what the command does and then its most important limit. Two
	// sentences at most, because a third is never read.
	what string
	// input is what a file the verb reads has to hold, when that file is one
	// somebody writes by hand or with their own code, and empty otherwise. A
	// recipe has validate and a manifest is written by this tool, so only the
	// response record of verify has one: without it the help named a file
	// nobody could make without reading the specification (UX-GUI-009).
	input string
	// example is a line somebody can paste.
	example string
	// flags are the flags of this verb alone. The flags of the tool are shown
	// beside them and come from the list below.
	flags []flagDoc
	// json reports that the verb has a machine readable form of what it says,
	// which is what --json asks for. A verb without one refuses the flag.
	json bool
}

// manifestFlagDoc is what --manifest does, for both verbs that write a
// manifest.
//
// 🔴 The list of forms is read from the register rather than typed here. This
// flag was accepted, refused with a list and named in two examples while being
// absent from the help of both verbs, so the one thing worth guarding is that
// the sentence describing it cannot fall behind what the build writes.
var manifestFlagDoc = flagDoc{"--manifest <form>", []string{"--manifest"},
	"Also write the manifest in this form beside the JSON one: " +
		strings.Join(manifestexport.Forms(), ", ") +
		". Without it only the JSON is written."}

// usualStatuses is what a status means when neither flag below is given.
var usualStatuses = response.UsualReading()

// What the statuses of an application mean, for the verb that reads its answers
// and the verbs that write the requests it answers.
var (
	acceptFlagDoc = flagDoc{"--accept <statuses>", []string{"--accept"},
		"HTTP statuses that mean your application took the row, such as 201 or 2xx. Defaults to " +
			usualStatuses.Accept.String() + "."}
	rejectFlagDoc = flagDoc{"--reject <statuses>", []string{"--reject"},
		"HTTP statuses that mean it refused the row, such as 400,422. Defaults to " +
			usualStatuses.Reject.String() + "."}
)

// responseFormatPage is where the whole format of the response record is
// written down, for the help of verify. An address printed, not opened: this
// binary connects to nothing, and the line is there for somebody holding only
// the binary, who has no other way to find the specification.
const responseFormatPage = "https://github.com/donislawdev/qadatagenerator/blob/main/spec/application-response.md"

// indented is lines set two spaces in, each ending its line, the way the help
// sets a line somebody could copy.
func indented(lines []string) string {
	var b strings.Builder
	for _, line := range lines {
		b.WriteString("  " + line + "\n")
	}
	return b.String()
}

// commandDocs is the register of verbs. Adding one here is what makes it
// appear in the help, in the refusals and in the near miss suggestion.
var commandDocs = []commandDoc{
	{
		name:      commandGenerate,
		summary:   "Produce the dataset a recipe describes.",
		arguments: "<recipe> | -",
		what: "Reads a recipe, produces the records it describes and writes them as CSV, as JSON or\n" +
			"as SQL statements, beside a note saying what the run made. Nothing appears under its\n" +
			"real name until the whole run has succeeded, so a run that fails or is stopped leaves\n" +
			"nothing behind. Given - it reads the recipe from standard input.",
		example: "qadg generate --out ./data recipe.yaml",
		json:    true,
		flags: append([]flagDoc{
			{"--out <dir>", []string{"--out"}, "Write the dataset here rather than where the recipe says."},
			{"--seed <text>", []string{"--seed"}, "Draw from this seed rather than the one in the recipe. The same seed gives the same data."},
			{"--format <name>", []string{"--format"}, "Write csv, json, jsonl or sql rather than the format the recipe asks for. jsonl is JSON with one record on each line."},
			{"--dialect <name>", []string{"--dialect"}, "Write sql for postgresql, mysql, sqlserver, sqlite or oracle. sql needs one, from here or from the recipe."},
			manifestFlagDoc,
			{"--overwrite", []string{"--overwrite"}, "Write over files that are already there. Without it an existing file stops the run."},
			{"--dry-run", []string{"--dry-run"}, "Say what would be produced and write nothing."},
		}, requestFlagDocs()...),
	},
	{
		name:      commandVerify,
		summary:   "Compare a manifest against what your application did.",
		arguments: "<manifest> <response>",
		what: "Reads the manifest a run wrote and a record of what your application did with that\n" +
			"data, and reports where the two disagree. It is the only command that fails because\n" +
			"of your application rather than because of itself.",
		input: "The response is a file your own test writes after your application has read the data,\n" +
			"with one entry for each row it was sent. A row is numbered within its table, the first\n" +
			"record after the header being 1. It is JSON:\n" +
			indented(responsefile.Example("")) +
			"or CSV, where an HTTP status can take the place of the verdict:\n" +
			indented(responsefile.ExampleTable("")) +
			"A status from " + usualStatuses.Accept.Said() + " is read as accepted, " +
			usualStatuses.Reject.Said() + " as rejected, and\n" +
			"any other as error, the verdict for an application that did neither, as when the test\n" +
			"was not signed in. That fails the run, and so does a row left out, which is reported as\n" +
			"never answered. A dataset of several tables names the table of each row in \"entity\".\n" +
			"The optional code, message, stored and warnings each let the report say more. The table\n" +
			"JMeter writes is read as it is. The whole format:\n" +
			"  " + responseFormatPage,
		example: "qadg verify --junit verify.xml expectation-manifest.json response.json",
		json:    true,
		flags: []flagDoc{
			acceptFlagDoc, rejectFlagDoc,
			{"--junit <file>", []string{"--junit"}, "Also write the result as JUnit XML, the test report GitLab and Jenkins show. Every damage is one test."},
			{"--overwrite", []string{"--overwrite"}, "Write over the file --junit names when it is already there. Without it an existing file stops the run."},
		},
	},
	{
		name:      commandCorrupt,
		summary:   "Damage a file this tool did not make.",
		arguments: "<file>",
		what: "Reads a comma separated file, works out what its columns hold by looking at the values,\n" +
			"and writes them back with damage in them beside a manifest saying what should happen to\n" +
			"each one. What could not be worked out is listed rather than guessed.\n\n" +
			"The file has to be UTF-8. In Excel, save it as CSV UTF-8 (Comma delimited).",
		example: "qadg corrupt --layers L2,L3 --rows 5% contacts.csv",
		flags: append([]flagDoc{
			{"--layers <list>", []string{"--layers"}, "Which lines of defence to attack, such as L2,L3. Required, because there is no safe default."},
			{"--rows <share>", []string{"--rows"}, "The share of rows to damage, such as 5%. Defaults to 5%."},
			{"--out <dir>", []string{"--out"}, "Write the damaged file and the manifest here. Defaults to the current directory."},
			{"--seed <text>", []string{"--seed"}, "Draw from this seed. The same seed and the same file give the same damage."},
			{"--delimiter <char>", []string{"--delimiter"}, "The character between fields, for reading and for writing back. Defaults to a comma."},
			{"--per-row <how>", []string{"--per-row"}, "exactly_one or any, for how many defects one damaged row carries."},
			{"--exclude-fields <list>", []string{"--exclude-fields"}, "Columns to leave alone, whatever the layers say."},
			localeFlagDoc("Which locale's damage is available. It does not decide what the columns hold, the values do. A locale this build has no data for is refused."),
			manifestFlagDoc,
			{"--overwrite", []string{"--overwrite"}, "Write over files that are already there. Without it an existing file stops the run."},
			{"--dry-run", []string{"--dry-run"}, "Say what was worked out and what would be damaged, and write nothing."},
			{"--types <list>", []string{"--types"}, "What columns hold, such as quantity=integer,active=boolean: " +
				strings.Join(infer.Declarable(), ", ") + ". Nothing is guessed from the values, so without it numbers " +
				"are damaged as text and sent as text. An empty value of such a column is sent as null."},
		}, requestFlagDocs()...),
	},
	{
		name:      commandRecipe,
		summary:   "Write a recipe from the description of an API.",
		arguments: "<openapi> | -",
		what: "Reads a description in OpenAPI 3, as YAML or JSON, and writes a recipe for the body of one\n" +
			"operation to standard output. The generators are chosen by the names and formats of the\n" +
			"properties and tried against the lengths, patterns and lists the description gives. It is\n" +
			"a first version to look over, and a comment in it says what could not be followed. Only\n" +
			"the file given is read: nothing is fetched, and other files it points at are not opened.",
		example: "qadg recipe openapi.yaml --operation createCustomer > recipe.yaml",
		flags: []flagDoc{
			{"--operation <name>", []string{"--operation"}, "The operation whose body to describe, by its operationId or by its method and path, such as \"POST /customers\". It can be left out when only one operation takes data."},
			localeFlagDoc("Which locale the names, towns and other data come from. Defaults to en-US."),
		},
	},
	{
		name:      commandValidate,
		summary:   "Read a recipe and report every problem it has.",
		arguments: "<recipe> | -",
		what: "Reports every problem at once rather than stopping at the first, and lists separately\n" +
			"what it did not check. A recipe that passes says what would be generated, not that the\n" +
			"data exists. Given - it reads the recipe from standard input.",
		example: "qadg validate --json recipe.yaml",
		json:    true,
	},
	{
		name:      commandQuick,
		summary:   "Produce values, with no recipe and nothing written.",
		arguments: "<generator>",
		what: "Writes values of the kind named, one to a line, and nothing else. It is the only\n" +
			"command whose runs differ from each other: without a seed it draws a new one every\n" +
			"time, so asking twice gives different values, and naming a seed makes it repeatable.",
		example: "qadg quick pesel --count 10 --gender female",
		flags: append([]flagDoc{
			{"--count <number>", []string{"--count"}, "How many values to produce, one to a line. They are drawn rather than dealt, so with a short list of data behind them some may repeat."},
			localeFlagDoc("Which locale to draw from. A generator that has no data for it is refused with the reason."),
			{"--seed <text>", []string{"--seed"}, "Draw from this seed. Without it a fresh one is drawn and named on the log channel."},
			refusedElsewhere(genderFlagDoc),
			refusedElsewhere(birthDateFlagDoc),
		}, settingFlagDocs()...),
	},
	{
		name:      commandInspect,
		summary:   "Say whether values are correct, and why not.",
		arguments: "<value>... | -",
		what: "Says of each value whether it is correct for its kind, which kind it was read as, and\n" +
			"why it is wrong where it is. Values come as arguments, or one to a line from standard\n" +
			"input after -, where list markers such as 1. or - are left out. One value is also broken\n" +
			"into its parts. It checks how a value is written and whether its check digits agree, and\n" +
			"never asks a register whether the number was issued. It ends with INVALID when a value\n" +
			"is wrong, unrecognised or reads as several kinds that disagree.",
		example: "qadg inspect 44051401458",
		flags: []flagDoc{
			{"--kind <generator>", []string{"--kind"}, "Read every value as this kind rather than letting each value say what it is. The kinds with a rule a value can break are the ones it takes."},
		},
	},
	{
		name:      commandMCP,
		summary:   "Let an AI assistant on this computer use qadg.",
		arguments: "[allow|deny|status|config]",
		what: "Says what an AI assistant app on this computer may do with qadg, and is the server the app\n" +
			"starts. Everything is off until you allow it here or in the window, on the Settings screen.\n" +
			"Nothing listens on the network, but what qadg answers goes on to the company that runs the\n" +
			"assistant, so open a folder made for test data.",
		input: "What to write after it:\n" +
			indented([]string{
				"allow read --folder <dir>   assistants may ask, plan and read files in the folder",
				"allow act --folder <dir>    they may make new files in the folder as well",
				"config <app>                the text that adds qadg to an app",
				"status                      what is allowed now",
				"deny                        stop allowing everything",
				"deny act                    stop allowing them to make files",
				"deny --folder <dir>         close one folder",
				"nothing                     the server, which the app starts",
			}) +
			"The apps are " + strings.Join(assistants.AppIDs(), ", ") + ".\n" +
			"A change works from the next thing an assistant asks for. They never write over a file\n" +
			"or delete one.",
		example: "qadg mcp allow act --folder ./test-data",
		json:    true,
		flags: []flagDoc{
			{"--folder <dir>", []string{"--folder"}, "The folder to open to assistants, or with deny to close. It can be given again to open another one."},
		},
	},
	{
		name:      commandHelp,
		summary:   "Print this text, the help of one command, or what this build can generate.",
		arguments: "[<command>|generators|<generator>]",
		what: "With nothing after it, it prints what qadg --help prints. A command named after it is\n" +
			"described on its own, with the flags it takes. The word generators lists every value\n" +
			"this build can fill a field with, and a generator named after it is described on its\n" +
			"own: what it writes, whether a value could belong to somebody, and an example.",
		example: "qadg help pesel",
	},
}

// genderFlagDoc and birthDateFlagDoc are flags of quick, and the page of every
// generator that reads the value beside it lists them too, in the same words.
var (
	genderFlagDoc    = flagDoc{"--gender <female|male>", []string{"--gender"}, "The gender the value has to agree with."}
	birthDateFlagDoc = flagDoc{"--birth-date <YYYY-MM-DD>", []string{"--birth-date"}, "The date of birth the value has to agree with."}
)

// refusedElsewhere is a flag of a value beside the one asked for as the help of
// quick lists it, saying what happens with a generator that does not read it.
// The page of a generator lists only the flags it reads, so it leaves this out.
func refusedElsewhere(doc flagDoc) flagDoc {
	doc.what += " Refused for a generator that takes no account of it."
	return doc
}

// commandDocFor returns what a verb says about itself.
func commandDocFor(name string) (commandDoc, bool) {
	for _, doc := range commandDocs {
		if doc.name == name {
			return doc, true
		}
	}
	return commandDoc{}, false
}

// jsonAnswers is everything that answers --json, as a sentence lists it. Read
// from the verbs rather than typed, because the help and the refusal both say
// it and a verb gaining the form would otherwise have to be added to each.
func jsonAnswers() string {
	var names []string
	for _, report := range reportFlagDocs {
		names = append(names, report.shown)
	}
	for _, doc := range commandDocs {
		if doc.json {
			names = append(names, doc.name)
		}
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}

// reportFlagDocs are the flags that make the tool report about itself instead
// of doing anything. A command never takes them: asking for a report and for a
// command at once would leave one of the two unanswered, so both are refused.
var reportFlagDocs = []flagDoc{
	{"--version", []string{"--version"}, "Print the four version numbers this build speaks."},
	{"--license", []string{"--license"}, "Print the licenses of this tool and of everything inside it."},
}

// crossCuttingFlagDocs are the flags every command accepts, on either side of
// the verb.
var crossCuttingFlagDocs = []flagDoc{
	{"--json", []string{"--json"}, "Print machine readable output. Supported by " + jsonAnswers() + ". One report at a time."},
	{"--no-color", []string{"--no-color"}, "Turn color off even when the output is a terminal."},
	{"--quiet", []string{"--quiet"}, "Print failures only on the log channel."},
	{"--verbose", []string{"--verbose"}, "Print progress detail on the log channel."},
	{"-h, --help", []string{"-h", "--help"}, "Print this text."},
}

// flagDocs is every flag of the tool, for the main help and for the refusal
// that names what would have been accepted there.
//
// 🔴 The split above is not tidiness. This was one list until 2026-08-05, and
// the refusal shown for a bad flag after a verb listed --version and --license
// among the accepted ones, which that parser has never taken. A message naming
// something that does not work sends the reader to look for their own mistake.
var flagDocs = append(append([]flagDoc{}, reportFlagDocs...), crossCuttingFlagDocs...)

// renderFlags formats the flags of the tool for the help text.
func renderFlags() string { return renderFlagList(flagsHeading, flagDocs) }

// renderFlagList formats one heading and the flags under it, aligned.
func renderFlagList(heading string, docs []flagDoc) string {
	width := 0
	for _, doc := range docs {
		if len(doc.shown) > width {
			width = len(doc.shown)
		}
	}
	var b strings.Builder
	b.WriteString(heading)
	for _, doc := range docs {
		fmt.Fprintf(&b, "\n  %-*s   %s", width, doc.shown, doc.what)
	}
	return b.String()
}

// renderCommands formats the list of verbs for the main help.
//
// It is built from the register rather than written out, so that a verb cannot
// exist and go unmentioned. That is not a hypothetical: the list said no command
// generates data for as long as the command that does had been released.
func renderCommands() string {
	width := 0
	for _, doc := range commandDocs {
		if len(doc.name+" "+doc.arguments) > width {
			width = len(doc.name + " " + doc.arguments)
		}
	}
	var b strings.Builder
	b.WriteString(commandsHeading)
	for _, doc := range commandDocs {
		fmt.Fprintf(&b, "\n  %-*s   %s", width, doc.name+" "+doc.arguments, doc.summary)
	}
	b.WriteString("\n\n" + commandsNote)
	return b.String()
}

// renderCommandHelp is the help of one verb.
//
// The flags of the verb and the flags of the tool are both shown, under headings
// that say which is which. Both are accepted here, so leaving either out would
// send somebody to the source to find out what they may write.
func renderCommandHelp(doc commandDoc) string {
	blocks := []string{doc.summary, doc.what}
	if doc.input != "" {
		blocks = append(blocks, doc.input)
	}
	blocks = append(blocks,
		usageHeading+"\n  qadg "+usageLine(doc),
		exampleHeading+"\n  "+doc.example)
	if len(doc.flags) > 0 {
		blocks = append(blocks, renderFlagList(flagsOfHeading+doc.name+":", doc.flags))
	}
	return strings.Join(append(blocks, renderFlagList(flagsSharedHeading, crossCuttingFlagDocs)), "\n\n")
}

// usageLine builds the pattern of one command, leaving out the parts it has
// none of rather than printing a gap where they would go.
func usageLine(doc commandDoc) string {
	parts := []string{doc.name}
	if len(doc.flags) > 0 {
		parts = append(parts, "[flags]")
	}
	if doc.arguments != "" {
		parts = append(parts, doc.arguments)
	}
	return strings.Join(parts, " ")
}

// acceptedFlags lists every spelling, for the moment something else was given.
func acceptedFlags() string { return spellingsOf(flagDocs) }

// acceptedFlagsOf lists what one command takes, which is its own flags and the
// ones every command shares. It is not the list of what the tool takes: the
// reports are refused after a verb, so naming them here would send the reader
// after a flag that cannot work where they are standing.
func acceptedFlagsOf(command string) string {
	docs := append([]flagDoc{}, crossCuttingFlagDocs...)
	if doc, found := commandDocFor(command); found {
		docs = append(docs, doc.flags...)
	}
	return spellingsOf(docs)
}

func spellingsOf(docs []flagDoc) string {
	var names []string
	for _, doc := range docs {
		names = append(names, doc.names...)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// acceptedInvocations lists the commands as well, for the moment nothing at
// all was given and naming only the flags would hide half the answer.
//
// The commands come from the same list the dispatcher switches on. This named
// one of them by hand until 2026-08-04 and had been wrong since the day the
// second verb arrived: somebody who ran qadg with nothing was told about
// validate and never learned that generate exists.
func acceptedInvocations() string {
	return strings.Join(knownCommands(), ", ") + ", " + acceptedFlags()
}
