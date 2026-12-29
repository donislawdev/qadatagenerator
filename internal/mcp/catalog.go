package mcp

import (
	"context"
	"fmt"
	"io/fs"
	"strings"

	"github.com/donislawdev/qadatagenerator/examples"
	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/mutators"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

type catalogInput struct {
	What string `json:"what" need:"" one:"values,damage,recipe,examples" says:"values: the kinds of values. damage: what can be broken and what an application should do with it. recipe: how to write a recipe. examples: recipes to start from."`
}

func listCatalog(ctx context.Context, c *call, in catalogInput) (string, error) {
	switch in.What {
	case "values":
		return c.command(ctx, Command{Verb: commandline.Help, Rest: []string{commandline.Generators}})
	case "damage":
		return listDamage()
	case "recipe":
		return recipeGuide(), nil
	default:
		return listExamples()
	}
}

type describeInput struct {
	Name string `json:"name" need:"" says:"A kind of value such as card, a kind of damage such as L3.checksum.off_by_one, or an example such as orders."`
}

// describe looks the name up in the three lists, which share no name.
func describe(ctx context.Context, c *call, in describeInput) (string, error) {
	if kind, ok := oneOf(values.New("", "").Names(), in.Name); ok {
		return c.command(ctx, Command{Verb: commandline.Help, Rest: []string{kind}})
	}
	if name, ok := oneOf(exampleNames(), strings.TrimSuffix(in.Name, exampleEnding)); ok {
		return exampleText(name)
	}
	built, err := builtDamage()
	if err != nil {
		return "", err
	}
	for _, entry := range built {
		if strings.EqualFold(string(entry.ID), in.Name) {
			return describedDamage(entry), nil
		}
	}
	return "", refuse("There is nothing called %s. list_catalog lists the kinds of values, the kinds of damage and the examples.",
		fault.Quoted(in.Name))
}

// builtDamage is the kinds of damage this build carries out. The catalog
// describes more, and a kind an assistant cannot get is of no use to it.
func builtDamage() ([]catalog.Entry, error) {
	described, err := catalogyaml.Load()
	if err != nil {
		return nil, err
	}
	var built []catalog.Entry
	for _, entry := range described.Entries() {
		if _, ok := mutators.Lookup(entry.ID); ok {
			built = append(built, entry)
		}
	}
	return built, nil
}

func listDamage() (string, error) {
	built, err := builtDamage()
	if err != nil {
		return "", err
	}
	out := []string{"The kinds of damage this version carries out. A recipe and plan_damage order them by layer, the letter and digit " +
		"before the first dot, such as layers: [L2, L3]. After each one is what a correct application should do with the value. " +
		"Where that is soft, it depends on the rules of the application, so ask the person."}
	for _, entry := range built {
		out = append(out, fmt.Sprintf("%s (%s, %s): %s", entry.ID, entry.Expectation, entry.Confidence, oneLine(entry.Summary)))
	}
	return strings.Join(out, "\n"), nil
}

func describedDamage(entry catalog.Entry) string {
	return joined(
		string(entry.ID),
		oneLine(entry.Summary),
		fmt.Sprintf("A correct application: %s (%s).", entry.Expectation, entry.Confidence),
		fmt.Sprintf("Example: %q becomes %q.", entry.Example.Before, entry.Example.After),
		oneLine(entry.Example.Note),
		oneLine(entry.ApplicabilityCondition),
		oneLine(entry.Limitation),
	)
}

// oneLine is text of the catalog without the line breaks of the file it is
// written in.
func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

const exampleEnding = ".yaml"

func exampleNames() []string {
	files, _ := fs.Glob(examples.Recipes, "*"+exampleEnding)
	for i, file := range files {
		files[i] = strings.TrimSuffix(file, exampleEnding)
	}
	return files
}

func exampleText(name string) (string, error) {
	text, err := examples.Recipes.ReadFile(name + exampleEnding)
	return string(text), err
}

// listExamples gives each example with the sentence its file begins with.
func listExamples() (string, error) {
	out := []string{"Recipes to start from. describe gives one in full."}
	for _, name := range exampleNames() {
		text, err := exampleText(name)
		if err != nil {
			return "", err
		}
		var about []string
		for line := range strings.Lines(text) {
			line, comment := strings.CutPrefix(strings.TrimSpace(line), "#")
			if !comment || line == "" {
				break
			}
			about = append(about, line)
		}
		out = append(out, name+": "+oneLine(strings.Join(about, " ")))
	}
	return strings.Join(out, "\n"), nil
}
