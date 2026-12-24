package corrupted

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
)

// objectWith adds one damage to what already became of the object of a record.
func objectWith(object *dataset.Object, change corrupt.Change, column int) *dataset.Object {
	if object == nil {
		object = &dataset.Object{}
	}
	if change.Cell != nil {
		if object.Cells == nil {
			object.Cells = map[int]dataset.Cell{}
		}
		object.Cells[column] = *change.Cell
	}
	if change.Member != nil {
		object.Extra = append(object.Extra, *change.Member)
	}
	if change.Body != dataset.BodyWhole {
		object.Body = change.Body
	}
	return object
}

// keysOf are the names an object of a table can already have at its top: its
// columns, the objects its dotted columns open, and every table of the dataset,
// since a record names its parent and holds its children under their names.
//
// It may hold a name this table does not use. A key passed over costs nothing,
// and one used twice would be another damage than the manifest says.
func keysOf(table dataset.Table, entities []string) map[string]bool {
	keys := make(map[string]bool, 2*len(table.Columns)+len(entities))
	for _, column := range table.Columns {
		outermost, _, _ := strings.Cut(column, ".")
		keys[column], keys[outermost] = true, true
	}
	for _, entity := range entities {
		keys[entity] = true
	}
	return keys
}
