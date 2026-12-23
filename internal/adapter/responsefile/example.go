package responsefile

import (
	"encoding/csv"
	"encoding/json"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/version"
)

// Example is a response record of two rows as somebody writing one would
// write it, line by line, for the help of verify and for the window to show.
//
// # Why it lives beside the reader
//
// Both surfaces show the same record, and the record shown has to be one this
// reader takes, since it is the record somebody copies and builds on. Here it
// is one value with a test reading it back, where two copies in two surfaces
// would be two places for the format to move without them (UX-GUI-009).
//
// The entity names the table of each row, which a dataset of several tables
// needs and a dataset of one leaves out. It is written through the encoder, so
// a table named with a quote in it is still a record this reader takes.
func Example(entity string) []string {
	named := ""
	if entity != "" {
		quoted, err := json.Marshal(entity)
		if err == nil {
			named = `"entity": ` + string(quoted) + `, `
		}
	}
	return []string{
		`{"spec_version": "` + version.Response + `", "rows": [`,
		`  {` + named + `"row": 1, "verdict": "rejected", "code": "ERR_CHECKSUM"},`,
		`  {` + named + `"row": 2, "verdict": "accepted"}]}`,
	}
}

// ExampleTable is two rows of a table of results, the other spelling of a
// response, with the HTTP status that can stand in place of a verdict. It is
// written through the encoder and lives here for the reasons Example does.
func ExampleTable(entity string) []string {
	header, rows := []string{columnRow, columnStatus}, [][]string{{"1", "422"}, {"2", "201"}}
	if entity != "" {
		header = append([]string{columnEntity}, header...)
		for at := range rows {
			rows[at] = append([]string{entity}, rows[at]...)
		}
	}
	var b strings.Builder
	table := csv.NewWriter(&b)
	// A builder takes everything it is given, so there is no error to carry.
	_ = table.WriteAll(append([][]string{header}, rows...))
	return strings.Split(strings.TrimSuffix(b.String(), "\n"), "\n")
}
