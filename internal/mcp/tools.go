package mcp

import (
	"context"
	"encoding/json/jsontext"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/mcp/protocol"
	"github.com/donislawdev/qadatagenerator/internal/quick"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

// offer is one tool: what an assistant is told about it, what the person has to
// have allowed, and what it does.
type offer struct {
	protocol.Tool
	level level
	run   func(ctx context.Context, c *call, arguments jsontext.Value) (string, error)
}

// tool makes an offer out of the struct it takes and the work it does with it.
func tool[In any](name, title, description string, needs level,
	run func(ctx context.Context, c *call, in In) (string, error)) offer {
	return offer{
		Tool: protocol.Tool{
			Name: name, Title: title, Description: description, Input: schemaOf(reflect.TypeFor[In]()),
			// Nothing here writes over a file or removes one, and nothing leaves
			// this computer.
			Hints: protocol.Hints{Title: title, ReadOnly: needs == reads, Idempotent: needs == reads},
		},
		level: needs,
		run: func(ctx context.Context, c *call, arguments jsontext.Value) (string, error) {
			var in In
			if err := read(arguments, &in); err != nil {
				return "", err
			}
			return run(ctx, c, in)
		},
	}
}

// tools is every tool of this server, in the order an assistant is told of them.
// The names are public: people write them into the rules of their apps.
func tools() []offer {
	return []offer{
		tool("get_status", "What is allowed", "What the person allows and which folders are open. Ask first when a call was refused or when you need a folder.", reads, getStatus),
		tool("list_catalog", "What it can make", "Lists the kinds of values, the kinds of damage, the keys of a recipe or the example recipes. Read recipe before you write your first recipe.", reads, listCatalog),
		tool("describe", "One thing in detail", "Everything about one kind of value with its settings, one kind of damage, or one example recipe in full.", reads, describe),
		tool("quick_values", "Make a few values", "Correct test values of one kind, such as ten PESEL numbers or IBANs, without a file. For whole records use plan_dataset.", reads, quickValues),
		tool("check_values", "Check values", "Says of each value whether it is correct for its kind and why not: check digits, length, dates inside a number. Asks no register, so a correct number may still belong to nobody or to somebody.", reads, checkValues),
		tool("draft_recipe", "Recipe from an API", "Writes a first recipe for the body of one operation of an API described in OpenAPI 3. Look it over, then give it to plan_dataset.", reads, draftRecipe),
		tool("plan_dataset", "Plan test data", "Checks a recipe and shows what it would make, with the first rows, and writes nothing. Without folder it is a check and a preview. With folder it is a plan that make_files can carry out.", reads, planDataset),
		tool("plan_damage", "Plan damage to a file", "Says what would be damaged in a CSV file the person already has, and writes nothing. The file itself is never changed: make_files writes a damaged copy.", reads, planDamage),
		tool("read_manifest", "Read what to expect", "The damaged values of a run, page by page: where each one is, what it was and is now, and whether a correct application should reject or accept it. Write the assertions of a test from it.", reads, readManifest),
		tool("verify_results", "Compare with the application", "Compares a manifest with a record of what the application did with the data, and says where the two disagree.", reads, verifyResults),
		tool("make_files", "Make the files of a plan", "Writes the files of a plan. Show the person the plan first. It never writes over a file that is there.", acts, makeFiles),
		tool("save_recipe", "Keep the recipe of a plan", "Writes the recipe of a plan to a new file, so that the person can run it again and in CI.", acts, saveRecipe),
	}
}

type statusInput struct{}

// getStatus says what the person allows, in the words of the levels.
func getStatus(_ context.Context, c *call, _ statusInput) (string, error) {
	lines := []string{"QA Data Generator " + version.Tool + "."}
	if c.set.Act {
		lines = append(lines, "Allowed: ask, read files in the open folders, and make new files in them.")
	} else {
		lines = append(lines, "Allowed: ask, and read files in the open folders. Not allowed: make files. "+
			"The person can allow it with qadg mcp allow act --folder <dir>.")
	}
	if len(c.set.Folders) == 0 {
		return joined(append(lines, errNoFolder.Error())...), nil
	}
	lines = append(lines, "Open folders:")
	for _, folder := range c.set.Folders {
		lines = append(lines, "  "+folder)
	}
	return strings.Join(append(lines, c.folders().startsFrom()), "\n"), nil
}

type quickInput struct {
	Kind      string           `json:"kind" need:"" says:"The kind of value, such as pesel, iban or email. list_catalog with values lists them."`
	Count     int              `json:"count" most:"200" says:"How many, 10 when left out."`
	Locale    string           `json:"locale" says:"Where names, towns and other lists come from: en-US or pl-PL."`
	Seed      loose            `json:"seed" says:"Any text. The same seed gives the same values. Without it they differ each time."`
	Gender    string           `json:"gender" one:"female,male" says:"The gender the value has to agree with, for the kinds that read it."`
	BirthDate string           `json:"birth_date" says:"The date of birth the value has to agree with, as YYYY-MM-DD, for the kinds that read it."`
	Settings  map[string]loose `json:"settings" says:"Settings of the kind by name, such as {\"brand\": \"visa\"} for card. describe says which it takes."`
}

func quickValues(ctx context.Context, c *call, in quickInput) (string, error) {
	command := Command{Verb: commandline.Quick, Rest: []string{in.Kind}}
	if in.Count == 0 {
		in.Count = 10
	}
	command.flag(commandline.Count, strconv.Itoa(in.Count))
	command.flag(commandline.Locale, in.Locale)
	command.flag(commandline.Seed, string(in.Seed))
	command.flag(commandline.Gender, in.Gender)
	command.flag(commandline.BirthDate, in.BirthDate)
	known := quick.SettingNames()
	for _, name := range known {
		if value, given := in.Settings[name]; given {
			// Given whatever it holds: an empty setting is refused by the kind.
			command.Flags = append(command.Flags, commandline.Setting(name)+"="+string(value))
			delete(in.Settings, name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(in.Settings)) {
		return "", refuse("There is no setting %s. The settings are %s, and describe says which of them %s takes.",
			fault.Quoted(name), strings.Join(known, ", "), fault.Quoted(in.Kind))
	}
	return c.command(ctx, command)
}

type checkInput struct {
	Values []loose `json:"values" need:"" most:"200" says:"The values, as text so that zeros at the front stay."`
	Kind   string  `json:"kind" says:"Read every value as this kind, such as pesel. Without it each value says what it is."`
}

func checkValues(ctx context.Context, c *call, in checkInput) (string, error) {
	command := Command{Verb: commandline.Inspect}
	command.flag(commandline.Kind, in.Kind)
	for i, value := range in.Values {
		if value := strings.TrimSpace(string(value)); value == "" || value == commandline.StandardInput {
			return "", refuse("values[%d] is %q, which is not a value to check. Leave it out.", i, value)
		}
		command.Rest = append(command.Rest, string(value))
	}
	return c.command(ctx, command)
}

type draftInput struct {
	OpenAPI   string `json:"openapi" says:"The description itself, as YAML or JSON. Give this or path."`
	Path      string `json:"path" says:"The file that holds the description, in an open folder. Better than openapi for a long one."`
	Operation string `json:"operation" says:"The operation whose body to describe, by its operationId or by method and path, such as POST /customers. It can be left out when only one takes data."`
	Locale    string `json:"locale" says:"Where names, towns and other lists come from: en-US or pl-PL."`
}

func draftRecipe(ctx context.Context, c *call, in draftInput) (string, error) {
	command := Command{Verb: commandline.Recipe, Rest: []string{commandline.StandardInput}, Stdin: in.OpenAPI}
	switch {
	case (in.OpenAPI == "") == (in.Path == ""):
		return "", refuse("Give either openapi, the description itself, or path, the file that holds it.")
	case in.Path != "":
		at, _, err := c.folders().file(in.Path)
		if err != nil {
			return "", err
		}
		command.Rest = []string{at.full()}
	}
	command.flag(commandline.Operation, in.Operation)
	command.flag(commandline.Locale, in.Locale)
	return c.command(ctx, command)
}

// oneOf is the first name that is asked for, whatever its letters are cased.
func oneOf(names []string, asked string) (string, bool) {
	i := slices.IndexFunc(names, func(name string) bool { return strings.EqualFold(name, asked) })
	if i < 0 {
		return "", false
	}
	return names[i], true
}
