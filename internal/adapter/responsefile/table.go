package responsefile

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/csvfault"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

// The columns of a table of results. They are the members of a row in the JSON
// record under the same names, and the HTTP status, which stands for a verdict
// and a code at once.
const (
	columnRow     = "row"
	columnEntity  = "entity"
	columnVerdict = "verdict"
	columnStatus  = "status"
	columnCode    = "code"
	columnMessage = "message"
)

var columnNames = []string{columnRow, columnEntity, columnVerdict, columnStatus, columnCode, columnMessage}

// separators are what the columns of a table may be told apart by, tried in
// this order. A spreadsheet writes the second one wherever a comma is the
// decimal mark, which is most of Europe.
var separators = []rune{',', ';', '\t'}

// MaxRows is how many rows a table of results may have.
//
// The size of the file is not what a table costs. Eight bytes are a whole row
// of one, and the row they become is over a hundred, so a table within the
// limit of a record could still take several times the memory. A record in JSON
// cannot spell a row that short.
const MaxRows = 1_000_000

// tableOf reads the results as a table with a header.
func tableOf(raw []byte, path string) (response.Record, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return response.Record{}, fault.New(fault.Config, path+" is empty, so it says nothing about "+
			"what the application did").DoInstead(writeATable)
	}
	separator, header := headerOf(raw)
	columns, err := columnsOf(header, path)
	if err != nil {
		return response.Record{}, err
	}
	built := response.Record{SpecVersion: version.Response, HasRows: true, Unread: columns.unread}
	table := newTable(raw, separator)
	wrong := fault.Grouped{}
	for first := true; ; first = false {
		fields, err := table.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return response.Record{}, unparsed(err, path)
		}
		if first {
			// The header, read again so that the parser holds every line after
			// it to the same number of fields.
			continue
		}
		if len(built.Rows) == MaxRows {
			return response.Record{}, fault.New(fault.Data, path+" has more than "+
				strconv.Itoa(MaxRows)+" rows, which is as many results as this build reads at once").
				DoInstead(splitTheRun)
		}
		line, _ := table.FieldPos(0)
		built.Rows = append(built.Rows, columns.row(fields, line, wrong))
	}
	if len(wrong) > 0 {
		return response.Record{}, fault.New(fault.Config, path+" cannot be compared: "+
			fault.Sentences(wrong.SaidOf("line")))
	}
	return built, nil
}

func newTable(raw []byte, separator rune) *csv.Reader {
	table := csv.NewReader(bytes.NewReader(raw))
	table.Comma = separator
	return table
}

// headerOf finds the separator by the one that yields a column called row, and
// nothing when none does.
func headerOf(raw []byte) (rune, []string) {
	for _, separator := range separators {
		header, err := newTable(raw, separator).Read()
		if err != nil {
			continue
		}
		for _, name := range header {
			if named(name) == columnRow {
				return separator, header
			}
		}
	}
	return separators[0], nil
}

// named is the name of a column as this reader compares it. A header is written
// by hand, and Row with a space in front of it is still the row.
func named(header string) string { return strings.ToLower(strings.TrimSpace(header)) }

// writeATable is what to do about a file that is neither shape.
const writeATable = "write the results as a table with a header, such as row,status and then 1,201, " +
	"or as the JSON record spec/application-response.md describes"

// columns is where each known column stands, and the names of the others.
type columns struct {
	at     map[string]int
	unread []string
}

func columnsOf(header []string, path string) (columns, error) {
	found := columns{at: map[string]int{}}
	for at, written := range header {
		name := named(written)
		if !slices.Contains(columnNames, name) {
			if name != "" {
				found.unread = append(found.unread, strings.TrimSpace(written))
			}
			continue
		}
		if _, twice := found.at[name]; twice {
			return columns{}, fault.New(fault.Config, path+" has two columns called "+name+
				", and nothing says which one to read").DoInstead("keep one of them")
		}
		found.at[name] = at
	}
	if !found.has(columnRow) {
		return columns{}, fault.New(fault.Config, path+" is not a response record this build can read. "+
			"It is not JSON, and its first line names no column called row").DoInstead(writeATable)
	}
	if !found.has(columnStatus) && !found.has(columnVerdict) {
		return columns{}, fault.New(fault.Config, path+" has a column called row and none called status or "+
			"verdict, so it does not say what the application did").DoInstead(writeATable)
	}
	return found, nil
}

func (c columns) has(name string) bool {
	_, known := c.at[name]
	return known
}

// value is what one line holds in a column, and nothing when the table has no
// such column. The parser has already held the line to the length of the
// header.
func (c columns) value(fields []string, name string) string {
	if at, known := c.at[name]; known {
		return fields[at]
	}
	return ""
}

var (
	noNumber = fault.Reason{
		One:  "does not have a whole number in the column row",
		Many: "do not have a whole number in the column row",
	}
	noStatus = fault.Reason{
		One:  "has something other than an HTTP status, such as 201 or 422, in the column status",
		Many: "have something other than an HTTP status, such as 201 or 422, in the column status",
	}
	noVerdict = fault.Reason{
		One:  "has nothing in the column verdict",
		Many: "have nothing in the column verdict",
	}
)

// row is one line of the table, with what cannot be read noted against its
// line. The verdict written out wins over the status, because whoever wrote
// both looked at more than the status.
func (c columns) row(fields []string, line int, wrong fault.Grouped) response.Row {
	made := response.Row{Entity: strings.TrimSpace(c.value(fields, columnEntity)),
		Verdict: response.Verdict(strings.TrimSpace(c.value(fields, columnVerdict))),
		Code:    strings.TrimSpace(c.value(fields, columnCode)),
		Message: c.value(fields, columnMessage)}
	number, err := strconv.Atoi(strings.TrimSpace(c.value(fields, columnRow)))
	if err != nil {
		wrong.Add(noNumber, line)
	}
	made.Number = number
	if !c.has(columnStatus) {
		if made.Verdict == "" {
			wrong.Add(noVerdict, line)
		}
		return made
	}
	status, verdict, read := statusOf(c.value(fields, columnStatus))
	if !read {
		wrong.Add(noStatus, line)
	}
	if made.Verdict == "" {
		made.Verdict = verdict
	}
	if made.Code == "" {
		made.Code = status
	}
	return made
}

// statusOf reads an HTTP status. Nothing at all and nought are both a request
// that got no answer: the first is what a script leaves when its client failed,
// and the second is what curl and k6 write themselves.
func statusOf(written string) (code string, verdict response.Verdict, read bool) {
	written = strings.TrimSpace(written)
	if written == "" {
		return response.NoAnswer, response.Errored, true
	}
	status, err := strconv.Atoi(written)
	switch {
	case err != nil || status < 0 || status > 599 || (status > 0 && status < 100):
		return "", "", false
	case status == 0:
		return response.NoAnswer, response.Errored, true
	}
	return strconv.Itoa(status), response.VerdictOf(status), true
}

// unparsed words a table the parser stopped at.
func unparsed(err error, path string) error {
	var bad *csv.ParseError
	if errors.As(err, &bad) {
		return fault.New(fault.Config, path+" cannot be read as a table of results: "+csvfault.Said(bad)).
			DoInstead("wrap a value that holds the separator, a quotation mark or a line end in " +
				"quotation marks, or leave the column with it out")
	}
	return fault.Wrap(fault.Config, err, path+" cannot be read as a table of results")
}
