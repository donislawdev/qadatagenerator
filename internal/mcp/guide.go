package mcp

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// keyDoc is one key of a recipe and what it does.
type keyDoc struct{ key, does string }

// recipeKeys is made when it is asked for, because every start of the program
// would otherwise pay for it.
//
// It is what an assistant is told about the keys of a recipe, by the
// part of the recipe they stand in. A test holds it to the keys the reader of
// recipes knows, so a key added there and not described here fails.
func recipeKeys() map[string][]keyDoc {
	return map[string][]keyDoc{
		"recipe": {
			{"version", `always "0.1", in quotes`},
			{"seed", "any text in quotes. The same seed gives the same files on every computer"},
			{"locale", "en-US or pl-PL: where names, towns and other lists come from"},
			{"name", "what the recipe is called, for people"},
			{"tag", "a word of your own, for people"},
			{"entities", "the tables, each by its name"},
			{"output", "the form of the files"},
			{"policy", "what to damage. Leave it out for data that is all correct"},
		},
		"entity": {
			{"count", "how many rows. A table with belongs_to takes none, because its parent decides"},
			{"primary_key", "the field or fields that identify a row, such as [id]"},
			{"fields", "the columns, each by its name"},
			{"consistency", "rules between fields, such as - first_name matches: [gender] or - email derived_from: [first_name, last_name]"},
			{"belongs_to", "the parent table and how many rows each of its rows gets, such as { customer: 0-5 }. The parent needs a primary_key"},
		},
		"field": {
			{"type", "a field described by its type alone: " + strings.Join(values.New("", "").FilledTypes(), ", ") + ". Beside values it says how they are written"},
			{"generator", "what fills the field, one of the kinds of values"},
			{"values", `a list to draw from, such as [free, pro]. Numbers and true or false need a type and quotes: { type: integer, values: ["1", "2"] }`},
			{"min_value", "the smallest number, for type integer or decimal"},
			{"max_value", "the largest number, for type integer or decimal"},
			{"unique", "true when no value repeats"},
			{"required", "true when the field is never empty"},
			{"max_length", "the longest value allowed"},
			{"counted_in", "what max_length counts: characters, bytes or graphemes"},
			{"empty", "the share of rows left empty, such as 15%"},
		},
		"policy": {
			{"layers", "which kinds of damage, such as [L2, L3]. list_catalog with damage lists them"},
			{"rows", "the share of rows to damage, such as 10%"},
			{"per_row", "exactly_one or any, how many values of a damaged row are damaged"},
			{"exclude_fields", "fields to leave alone, such as [id]"},
		},
		"output": {
			{"format", strings.Join(dataset.Forms(), ", ") + ". csv when left out"},
			{"dialect", "for sql, the database: " + strings.Join(dataset.Dialects(), ", ")},
			{"create_tables", "for sql, true starts each table with CREATE TABLE"},
			{"dir", "the folder. The folder given to plan_dataset takes its place"},
			{"file_per_entity", "true writes a file for each table, for json, jsonl and sql"},
			{"encoding", "utf-8, the only one"},
			{"delimiter", "for csv, the character between values, in quotes"},
		},
	}
}

// recipeParts is the parts of a recipe in the order a person writes them.
var recipeParts = []string{"recipe", "entity", "field", "policy", "output"}

const exampleRecipe = `version: "0.1"
seed: "shop"
locale: en-US
entities:
  customer:
    count: 50
    primary_key: [id]
    fields:
      id: { generator: uuid }
      first_name: { generator: first_name, required: true, max_length: 30 }
      last_name: { generator: last_name, required: true, max_length: 40 }
      email: { generator: email, unique: true }
      plan: { values: [free, pro, team] }
      card: { generator: card, brand: visa }
  order:
    primary_key: [number]
    belongs_to: { customer: 0-5 }
    fields:
      number: { generator: sku, pattern: "ORD-######", unique: true }
      placed: { generator: date, first_date: 2026-01-01, last_date: 2026-06-30 }
      quantity: { type: integer, min_value: 1, max_value: 20 }
policy:
  layers: [L2, L3]
  rows: 10%
  per_row: exactly_one
output:
  format: json
`

// recipeGuide is how to write a recipe, with one that shows most of it.
func recipeGuide() string {
	out := []string{"A recipe is YAML. This one makes two related tables with damage in a tenth of the rows:", exampleRecipe,
		"A field takes generator, type or values. list_catalog with values lists the generators, and most need nothing else."}
	keys := recipeKeys()
	for _, part := range recipeParts {
		where := "Keys of " + part + ":"
		if part == "recipe" {
			where = "Keys at the top:"
		}
		out = append(out, "", where)
		for _, doc := range keys[part] {
			out = append(out, "  "+doc.key+": "+doc.does)
		}
	}
	return strings.Join(append(out, "", "Some generators take settings, written beside generator in the field: "+
		strings.Join(quick.SettingNames(), ", ")+". describe says which kind takes which, and what each may be.",
		"Emails, towns with their postal codes and similar fields of one row agree without a rule. plan_dataset says which do."), "\n")
}
