package format

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// For returns the writer a recipe asks for.
//
// # Why the choice lives here rather than at each surface
//
// It lived in the command line, because that was where the only caller was, and
// the window cannot import the command line. A second spelling of this switch
// in the window would be two answers to the question of what this build can
// write, and the day one of them gained a format the other would go on refusing
// it while both looked right.
//
// # Why it refuses at all, when two other places refuse the same thing first
//
// The reader of recipes refuses a format it does not know, and the command line
// refuses one that arrived on a flag rather than in the file, which is the
// repair of 2026-08-26: until then a dry run returned before any writer was
// made, so `--dry-run --format parquet` printed how many rows it would write
// and ended with nought while the same command without the flag ended with
// three. This is the third and last of those refusals, and it is here for the
// reason the collision beside it is: a function that trusts every caller to
// have checked is a function that stops being right the day it gains one.
//
// # Why a halt comes in when only one of the forms takes it
//
// The object form does all of its writing after the last record has arrived, so
// it is the one writer that has to be told what would stop a run. Handing it in
// here rather than at each surface keeps the two callers from having to know
// which form needs it, which is the same reason the switch itself is here.
//
// # Why the source of values comes in
//
// The object form writes a number without quotes, and the SQL form creates
// tables when a recipe asks it to. Both have to know what the values of each
// field are, and only the source of values does.
func For(files Files, rec recipe.Recipe, values generate.Values, stop generate.Halt) (generate.Writer, error) {
	if err := FileCollision(rec); err != nil {
		return nil, err
	}
	switch rec.Output.Format {
	case "", NameCSV:
		return NewCSV(files, rec)
	case NameJSON, NameJSONL:
		return NewJSON(files, rec, values, stop)
	case NameSQL:
		return NewSQL(files, rec, values)
	}
	return nil, fault.New(fault.Config, "this build writes "+strings.Join(dataset.Forms(), ", ")+
		", and this run asks for "+rec.Output.Format)
}

// Fits asks a recipe every question the writer of its form asks before it
// writes, and says nothing about the questions of other forms.
//
// # Why one door for them
//
// 🔴 A dry run returns before any writer is made, so a refusal that lived only
// in a writer reached a real run and never a dry one: on 2026-11-25 a recipe
// whose tree would give one object two members of one name ended a dry run with
// nought and the same command without --dry-run with three. Surfaces that stop
// short of writing ask here, and so does every writer, so a question added to a
// form is asked by all of them at once.
func Fits(rec recipe.Recipe, values generate.Values) error {
	if err := FileCollision(rec); err != nil {
		return err
	}
	if err := JSONFits(rec); err != nil {
		return err
	}
	return SQLFits(rec, values)
}

// FileCollision refuses a recipe two of whose tables go to files with names
// differing only in the case of their letters.
//
// # Why on every system
//
// 🔴 Windows and macOS take klient.csv and Klient.csv for one file, so there the
// second table would replace the first. Linux keeps the two apart, and the
// recipe is refused there as well, for the reason a name may hold the same
// characters everywhere: a recipe that loses a table on another machine is not
// portable.
func FileCollision(rec recipe.Recipe) error {
	for at, entity := range rec.Entities {
		if !hasAFile(rec, entity) {
			continue
		}
		for _, earlier := range rec.Entities[:at] {
			if hasAFile(rec, earlier) && strings.EqualFold(earlier.Name, entity.Name) {
				return fault.New(fault.Config, recipe.EntityAt(entity.Name)+": its file and the one of "+
					earlier.Name+" have names that differ only in the case of their letters, and "+
					"Windows and macOS take the two for one file").
					DoInstead("rename one of the two entities")
			}
		}
	}
	return nil
}

// hasAFile reports whether the form a recipe asks for writes an entity to a
// file named after it, rather than to one file with the rest or inside the
// records it belongs to.
func hasAFile(rec recipe.Recipe, entity recipe.Entity) bool {
	switch rec.Output.Format {
	case "", NameCSV:
		return true
	case NameJSONL:
		return rec.Output.FilePerEntity || len(entity.Parents) == 0
	}
	return rec.Output.FilePerEntity
}
