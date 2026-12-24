package take

import (
	"cmp"

	"github.com/donislawdev/qadatagenerator/internal/adapter/infer"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/adapter/sourcecsv"
	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// The records of somebody else's file, sent as requests.
//
// # Why there is a recipe here after all
//
// The writer of requests asks a recipe which columns there are and what each of
// them holds, because that decides what is written in quotes. A file has no
// recipe, so one is made of its header and of what was declared about it, and it
// says nothing else. Text is what every other column is, for the reason a shape
// is never read off the look of the values (DEC-161).

// CheckRequests refuses requests that could not be written whatever the file
// holds, before it is opened.
func CheckRequests(source string, settings Settings) error {
	_, err := settings.Requests.For(recipeOf(sourcecsv.EntityOf(source), nil))
	return err
}

// ShapeFor is what the columns hold, with what the settings declare about them.
func (o *Opened) ShapeFor(settings Settings) (infer.Schema, error) {
	return o.shape.Declaring(settings.Types)
}

// Accepts says what of the settings this file cannot be run with: a type declared
// for a column it does not have, or requests that could not be written. It counts
// nothing and writes nothing.
func (o *Opened) Accepts(settings Settings) error {
	_, err := o.read(settings)
	return err
}

// asked is what one run of the file is, once the settings are read against it.
type asked struct {
	shape infer.Schema
	rec   recipe.Recipe
	sends requests.Settings
}

func (o *Opened) read(settings Settings) (asked, error) {
	shape, err := o.ShapeFor(settings)
	if err != nil {
		return asked{}, err
	}
	table := o.file.Table()
	rec := recipeOf(table.Entity, shape.Findings())
	sends, err := settings.Requests.For(rec)
	if err != nil {
		return asked{}, err
	}
	if sends.Asked() {
		if err := sends.Fits(func(string) int { return table.Rows }); err != nil {
			return asked{}, err
		}
	}
	return asked{shape: shape, rec: rec, sends: sends}, nil
}

// records is the records of the file the way the run reads them.
//
// An empty cell among numbers, or among true and false, is a value nobody gave.
// Somebody said what the column holds, and the empty text is neither. So a
// request says null there, and the file written back is as empty as it was.
func (a asked) records(file corrupt.Source) corrupt.Source {
	var bare []int
	for at, field := range a.shape.FieldsOf(file.Table().Entity) {
		if field.InJSON != jsontext.Text {
			bare = append(bare, at)
		}
	}
	if len(bare) == 0 {
		return file
	}
	return nothings{Source: file, columns: bare}
}

// nothings is a file whose empty cells in some of the columns hold no value.
type nothings struct {
	corrupt.Source
	columns []int
}

// Next is the next record with those cells said to hold nothing.
func (n nothings) Next() (dataset.Record, bool, error) {
	record, more, err := n.Source.Next()
	for _, column := range n.columns {
		if column >= len(record.Values) || record.Values[column] != "" {
			continue
		}
		if record.Absent == nil {
			record.Absent = make([]bool, len(record.Values))
		}
		record.Absent[column] = true
	}
	return record, more, err
}

// recipeOf is a recipe of one entity with the columns of a file.
func recipeOf(entity string, columns []infer.Finding) recipe.Recipe {
	fields := make([]recipe.Field, 0, len(columns))
	for _, column := range columns {
		fields = append(fields, recipe.Field{Name: column.Field, Type: cmp.Or(column.Declared, column.Type)})
	}
	return recipe.Recipe{Name: entity, Entities: []recipe.Entity{{Name: entity, Fields: fields}}}
}
