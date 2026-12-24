package manifestexport

import (
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
)

// cellsOf is one entry as the row of a table with pipes between its cells, which
// two of the forms are.
func cellsOf(defect manifest.Defect) [4]string {
	return [4]string{
		strconv.Itoa(defect.Location.Row),
		escapeCell(defect.Location.Named()),
		escapeCell(string(defect.Mutator)),
		escapeCell(string(defect.Expectation)),
	}
}

// paddedRow is one line of such a table, each cell padded to the width of its
// column.
//
// The name of the field is padded to its heading and no further, because its
// content has no upper bound and padding to the widest value seen would multiply
// one hostile name across every row.
func paddedRow(cells [4]string, widths [4]int) string {
	var line strings.Builder
	line.WriteString("|")
	for at, cell := range cells {
		line.WriteString(" " + cell)
		if pad := widths[at] - runeCount(cell); pad > 0 {
			line.WriteString(strings.Repeat(" ", pad))
		}
		line.WriteString(" |")
	}
	line.WriteString("\n")
	return line.String()
}
