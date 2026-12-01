package responsejson

import (
	"encoding/json"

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
