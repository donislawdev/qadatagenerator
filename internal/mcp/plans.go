package mcp

import (
	"cmp"
	"context"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/recipeyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/produce"
)

// plan is what an assistant showed the person before anything was written. It
// holds everything the run needs, so what is made is what was shown: a recipe
// is kept word for word, and a file to damage is refused once it has changed.
type plan struct {
	id string
	// command is the run itself, without its dry run.
	command Command
	// into is the folder the files go to, and nil for a plan that was only a
	// check and a preview.
	into *spot
	// recipe is empty for a plan that damages a file.
	recipe string
	source *seenFile
}

// seenFile is a file as it was when a plan was made from it.
type seenFile struct {
	at   spot
	info os.FileInfo
}

// keptPlans is how many plans one connection remembers. A recipe is at most
// 256 kB, so they stay small.
const keptPlans = 50

// plans is the plans of one connection, the latest last.
type plans struct {
	sync.Mutex
	made int
	kept []plan
}

// add names a plan and keeps it, letting the oldest go.
func (p *plans) add(made plan) string {
	p.Lock()
	defer p.Unlock()
	p.made++
	made.id = "p" + strconv.Itoa(p.made)
	p.kept = append(p.kept, made)
	if len(p.kept) > keptPlans {
		p.kept = p.kept[1:]
	}
	return made.id
}

func (p *plans) find(id string) (plan, error) {
	p.Lock()
	defer p.Unlock()
	for _, made := range p.kept {
		if strings.EqualFold(made.id, strings.TrimSpace(id)) {
			return made, nil
		}
	}
	return plan{}, refuse("There is no plan %s in this conversation. Make one with plan_dataset or plan_damage, and use the name in its answer.",
		fault.Quoted(id))
}

// sending is what a plan takes about the files that send the rows to an API.
type sending struct {
	Requests     string   `json:"requests" one:"postman,bruno,curl,k6,jmeter" says:"Also write the rows as requests to an API, for this tool. Nothing is sent: the person runs them."`
	URL          []string `json:"url" most:"50" says:"The whole address the rows are sent to, http://localhost:3000/customers for example. With several tables one for each, with the name of the table in front, customer=http://localhost:3000/customers for example."`
	Method       string   `json:"method" one:"POST,PUT,PATCH" says:"The method of the requests, POST when left out."`
	Auth         string   `json:"auth" one:"bearer" says:"bearer sends a token the tool reads from the environment variable QADG_API_TOKEN. Never ask the person for the token itself."`
	Accept       string   `json:"accept" says:"HTTP statuses that mean the application took the row, such as 201 or 2xx."`
	Reject       string   `json:"reject" says:"HTTP statuses that mean it refused the row, such as 400,422."`
	SendOriginal bool     `json:"send_original" says:"Also write requests with the rows as they were before the damage."`
	Manifest     string   `json:"manifest" one:"gherkin,csv,markdown" says:"Also write the manifest in this form beside the JSON one."`
}

func (s sending) flags(command *Command) {
	command.flag(commandline.Requests, s.Requests)
	for _, address := range s.URL {
		command.flag(commandline.URL, address)
	}
	command.flag(commandline.Method, s.Method)
	command.flag(commandline.Auth, s.Auth)
	command.flag(commandline.Accept, s.Accept)
	command.flag(commandline.Reject, s.Reject)
	if s.SendOriginal {
		command.Flags = append(command.Flags, commandline.SendOriginal)
	}
	command.flag(commandline.Manifest, s.Manifest)
}

type datasetInput struct {
	Recipe string `json:"recipe" says:"The recipe itself, in YAML. Give this or path. list_catalog with recipe says how to write one."`
	Path   string `json:"path" says:"A recipe file in an open folder."`
	Folder string `json:"folder" says:"The folder the files go to, such as test-data/customers. It takes the place of output.dir in the recipe. Leave it out to only check the recipe and see the first rows."`
	Rows   int    `json:"rows_shown" most:"50" says:"How many rows of each table to show, 5 when left out."`
	sending
}

func planDataset(ctx context.Context, c *call, in datasetInput) (string, error) {
	text, err := c.recipe(in)
	if err != nil {
		return "", err
	}
	made := plan{recipe: text, command: checking(text)}
	trial := made.command
	if in.Folder == "" {
		var beside Command
		if in.flags(&beside); len(beside.Flags) > 0 {
			return "", refuse("What goes beside the data needs a folder to go to. Give folder as well, or leave out requests and manifest.")
		}
	} else {
		into, err := c.folders().folder(in.Folder)
		if err != nil {
			return "", err
		}
		made.into = &into
		made.command.Verb, made.command.From = commandline.Generate, into.folder
		made.command.flag(commandline.Out, into.inside)
		in.flags(&made.command)
		trial = made.command.with(commandline.DryRun)
	}
	if in.Rows == 0 {
		in.Rows = 5
	}
	return c.working(ctx, func(ctx context.Context) (string, error) {
		said, err := c.runs(ctx, trial)
		if err != nil {
			return "", c.everyProblem(ctx, text, err)
		}
		rows, err := firstRows(text, in.Rows, halting(ctx.Err))
		if err != nil {
			return "", err
		}
		return joined(opening(c.plans.add(made), made), said, rows), nil
	})
}

// everyProblem is what is wrong with a recipe, all of it at once. A run names
// the first problem and stops, and a model would then mend one for each call.
func (c *call) everyProblem(ctx context.Context, text string, first error) error {
	_, err := c.runs(ctx, checking(text))
	return cmp.Or(err, first)
}

func checking(text string) Command {
	return Command{Verb: commandline.Validate, Rest: []string{commandline.StandardInput}, Stdin: text}
}

// recipe is the text of the recipe a call gives, itself or by its file.
func (c *call) recipe(in datasetInput) (string, error) {
	if (in.Recipe == "") == (in.Path == "") {
		return "", refuse("Give either recipe, the text itself, or path, the file that holds it.")
	}
	if in.Path == "" {
		return in.Recipe, nil
	}
	at, _, err := c.folders().file(in.Path)
	if err != nil {
		return "", err
	}
	return at.text(recipeyaml.MaxSize)
}

// opening is how the answer to a plan begins, before anything that could be cut.
func opening(id string, made plan) string {
	if made.into == nil {
		return "This is plan " + id + ", a check and a preview. save_recipe can keep its recipe. To have the files made, plan it again with folder."
	}
	said := "This is plan " + id + ". Nothing is written yet. Show the person what it makes, and make_files with plan " + id + " writes it."
	if len(made.into.names()) > 0 {
		said += " Its folder is not empty. Nothing in there is written over, so a name that is taken would stop make_files. A new folder is the safe choice."
	}
	return said
}

// firstRows is the beginning of every file a recipe makes, as the file holds it.
func firstRows(text string, rows int, stop halting) (string, error) {
	decoded := recipeyaml.Decode([]byte(text)).ReadBy(values.New("", ""))
	rec := decoded.Recipe
	sample, err := produce.Preview(rec, values.New(rec.Locale, rec.Seed), rows, stop)
	if err != nil {
		return "", err
	}
	out := []string{"The first rows, at most " + strconv.Itoa(rows) + " of each table:"}
	if rec.Policy.Asks() {
		out = append(out, i18n.English.T(i18n.RecipeSampleBeforeDamage))
	}
	for _, file := range sample.Files {
		out = append(out, file.Name, strings.TrimRight(file.Text, "\r\n"))
	}
	return strings.Join(out, "\n"), nil
}

type damageInput struct {
	File      string            `json:"file" need:"" says:"The CSV file to damage a copy of, in an open folder. It has to be UTF-8 with a header row."`
	Folder    string            `json:"folder" need:"" says:"The folder the damaged copy and the manifest go to, such as test-data/damaged."`
	Layers    []string          `json:"layers" need:"" most:"9" says:"What to damage: L0 file bytes, L1 file structure, L2 field format, L3 value meaning, L4 rules between fields, L5 rules across the set, UNI Unicode characters, REV correct but unusual values an application should take. Take what the test is about, and ask the person when it is not clear."`
	Rows      loose             `json:"rows" says:"The share of rows to damage, such as 10%. 5% when left out."`
	PerRow    string            `json:"per_row" one:"exactly_one,any" says:"How many values of one damaged row are damaged."`
	Exclude   []string          `json:"exclude_fields" most:"500" says:"Columns to leave alone."`
	Types     map[string]string `json:"types" says:"Which columns hold integer, decimal or boolean, such as {\"quantity\": \"integer\", \"active\": \"boolean\"}. The rest are text, and a number with check digits is recognised without being named here."`
	Delimiter string            `json:"delimiter" says:"The character between values, a comma when left out."`
	Seed      loose             `json:"seed" says:"Any text. The same seed and file give the same damage."`
	Locale    string            `json:"locale" says:"Whose damage is available: en-US or pl-PL."`
	sending
}

func planDamage(ctx context.Context, c *call, in damageInput) (string, error) {
	at, info, err := c.folders().file(in.File)
	if err != nil {
		return "", err
	}
	into, err := c.folders().folder(in.Folder)
	if err != nil {
		return "", err
	}
	made := plan{into: &into, source: &seenFile{at: at, info: info}}
	if made.command, err = damaging(in, at, into); err != nil {
		return "", err
	}
	return c.working(ctx, func(ctx context.Context) (string, error) {
		said, err := c.runs(ctx, made.command.with(commandline.DryRun))
		if err != nil {
			return "", err
		}
		return joined(opening(c.plans.add(made), made), said), nil
	})
}

// declared is what columns hold, as the command line lists it, in one order
// whatever order they came in.
func declared(types map[string]string) string {
	var list []string
	for _, column := range slices.Sorted(maps.Keys(types)) {
		list = append(list, column+"="+types[column])
	}
	return strings.Join(list, ",")
}

// damaging is the command that damages a copy of a file.
func damaging(in damageInput, at, into spot) (Command, error) {
	file, out := at.inside, into.inside
	if strings.HasPrefix(file, "-") {
		file = "./" + file
	}
	if into.folder != at.folder {
		out = into.full()
	}
	command := Command{Verb: commandline.Corrupt, Rest: []string{file}, From: at.folder}
	command.flag(commandline.Out, out)
	for _, name := range append(append([]string{}, in.Layers...), in.Exclude...) {
		if strings.Contains(name, ",") {
			return Command{}, refuse("%s has a comma in it, and a comma separates names there. Give each name as an item of its own, "+
				"and tell the person that a column with a comma in its name cannot be left out.", fault.Quoted(name))
		}
	}
	command.flag(commandline.Layers, strings.Join(in.Layers, ","))
	command.flag(commandline.Rows, string(in.Rows))
	command.flag(commandline.PerRow, in.PerRow)
	command.flag(commandline.ExcludeFields, strings.Join(in.Exclude, ","))
	command.flag(commandline.Types, declared(in.Types))
	command.flag(commandline.Delimiter, in.Delimiter)
	command.flag(commandline.Seed, string(in.Seed))
	command.flag(commandline.Locale, in.Locale)
	in.flags(&command)
	return command, nil
}
