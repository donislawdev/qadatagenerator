package format_test

import (
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// True and false reach each database as true and false: in a column of the type
// it has for them, in the list a CHECK holds the column to, and in a child
// naming its parent by such a key.
//
// Every form here is one the database took and answered as true on 2026-12-23.
// MySQL and MariaDB refused 'true' in quotes, and SQLite kept it as a text that
// no query for true finds. A damaged value is a text in every one of them,
// TRUE in capitals included, because that is what the manifest says the row
// holds.
func TestTrueAndFalseReachEachDatabaseAsWhatTheyAre(t *testing.T) {
	want := map[string]struct{ column, truth, damaged string }{
		"postgresql": {`"id" boolean NOT NULL`, `'true'`, `'TRUE'`},
		"mysql":      {"`id` boolean NOT NULL", `TRUE`, `'TRUE'`},
		"sqlserver":  {`[id] bit NOT NULL`, `N'true'`, `N'TRUE'`},
		"sqlite":     {`"id" boolean NOT NULL`, `TRUE`, `'TRUE'`},
		"oracle":     {`"ID" varchar2(5 char) NOT NULL`, `'true'`, `'TRUE'`},
	}
	for _, dialect := range dataset.Dialects() {
		t.Run(dialect, func(t *testing.T) {
			parent := recipe.Entity{Name: "t", Count: 1, HasCount: true, PrimaryKey: []string{"id"},
				Fields: []recipe.Field{{Name: "id", Type: values.TypeBoolean, Values: []string{"true"}},
					{Name: "word", Values: []string{"true"}}}}
			child := recipe.Entity{Name: "u", Parents: []recipe.Parent{{Entity: "t", Min: 1, Max: 1}},
				Fields: []recipe.Field{{Name: "on", Type: values.TypeBoolean}}}
			rec := sqlRecipe(dialect, false, parent, child)
			rec.Output.CreateTables = true
			row := func(entity recipe.Entity, parentRow int, cells ...string) table {
				return table{planned: dataset.Table{Entity: entity.Name, Columns: entity.FieldNames(), Rows: 1},
					records: []dataset.Record{{Values: cells, Parent: parentRow}}}
			}
			children := row(child, 0, "TRUE")
			children.planned.Parent = "t"
			file := writtenBy(t, rec, row(parent, dataset.NoParent, "true", "true"), children).
				written["dataset.sql"].String()

			given := want[dialect]
			text := strings.Replace(given.damaged, "TRUE", "true", 1)
			for what, piece := range map[string]string{
				"the column":            given.column + ",\n",
				"the list of the CHECK": " IN (" + given.truth + ")",
				"the row":               "VALUES (" + given.truth + ", " + text + ")",
				"the damaged row and the key of its parent": "VALUES (" + given.damaged + ", " + given.truth + ")",
			} {
				if !strings.Contains(file, piece) {
					t.Errorf("%s is not %q in\n%s", what, piece, file)
				}
			}
		})
	}
}
