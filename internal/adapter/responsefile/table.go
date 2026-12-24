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
	columnRequest = "request"
	columnSent    = "sent"
)

var columnNames = []string{columnRow, columnEntity, columnVerdict, columnStatus, columnCode, columnMessage,
	columnRequest, columnSent}

// sentOriginal is what the column sent holds in the answer to a damaged record
// sent once more as it was. The answer to the record of the dataset holds
// nothing there.
const sentOriginal = "original"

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

// layout is how the lines of one kind of table become rows. A line says one
// thing about every row it holds, and whether they were sent as they were before
// their damage.
type layout interface {
	rows(fields []string, line int, wrong fault.Grouped) (rows []response.Row, original bool)
}

// tableOf reads the results as a table with a header.
func tableOf(raw []byte, path string, statuses response.Reading) (response.Record, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return response.Record{}, fault.New(fault.Config, path+" is empty, so it says nothing about "+
			"what the application did").DoInstead(writeATable)
	}
	built := response.Record{SpecVersion: version.Response, HasRows: true}
	separator, header := headerOf(raw)
	var lines layout
	if columns, theirs := jmeterOf(header, statuses); theirs {
		lines, built.ByStatus = columns, true
	} else {
		columns, err := columnsOf(header, path)
		if err != nil {
			return response.Record{}, err
		}
		columns.statuses, built.Unread, built.ByStatus = statuses, columns.unread, columns.has(columnStatus)
		lines = columns
	}
	if err := addLines(&built, newTable(raw, separator), lines, path); err != nil {
		return response.Record{}, err
	}
	return built, nil
}

// addLines reads every line after the header into the record.
func addLines(built *response.Record, table *csv.Reader, lines layout, path string) error {
	// Read again so that the parser holds every line after it to the same number
	// of fields.
	header, err := table.Read()
	if err != nil {
		return unparsed(err, path)
	}
	wrong := fault.Grouped{}
	for {
		fields, err := table.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return unparsed(err, path)
		}
		line, _ := table.FieldPos(0)
		if slices.Equal(fields, header) {
			return twoRuns(path, line)
		}
		rows, original := lines.rows(fields, line, wrong)
		if len(built.Rows)+len(built.Originals)+len(rows) > MaxRows {
			return fault.New(fault.Data, path+" has more than "+
				strconv.Itoa(MaxRows)+" rows, which is as many results as this build reads at once").
				DoInstead(splitTheRun)
		}
		if original {
			built.Originals = append(built.Originals, rows...)
			continue
		}
		built.Rows = append(built.Rows, rows...)
	}
	if len(wrong) > 0 {
		return fault.New(fault.Config, path+" cannot be compared: "+
			fault.Sentences(wrong.SaidOf("line")))
	}
	return nil
}

// twoRuns refuses a file that begins a second time. Some tools add to a file of
// results rather than starting it again, and then every row is answered twice,
// which says less about what happened than this does.
func twoRuns(path string, line int) error {
	return fault.New(fault.Config, path+" holds the results of more than one run, because its header stands "+
		"again in line "+strconv.Itoa(line)).
		DoInstead("delete the file, send the requests again, and compare the new one")
}

func newTable(raw []byte, separator rune) *csv.Reader {
	table := csv.NewReader(bytes.NewReader(raw))
	table.Comma = separator
	return table
}

// headerOf finds the separator by the one that yields a column called row or the
// columns of JMeter, and nothing when none does.
func headerOf(raw []byte) (rune, []string) {
	for _, separator := range separators {
		header, err := newTable(raw, separator).Read()
		if err != nil {
			continue
		}
		if _, theirs := jmeterOf(header, response.Reading{}); theirs {
			return separator, header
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
	at       map[string]int
	unread   []string
	statuses response.Reading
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
	noSent = fault.Reason{
		One:  "has something other than " + sentOriginal + " or nothing in the column sent",
		Many: "have something other than " + sentOriginal + " or nothing in the column sent",
	}
)

// rows is the one row a line of the table is about, with what cannot be read
// noted against its line. The verdict written out wins over the status, because
// whoever wrote both looked at more than the status.
func (c columns) rows(fields []string, line int, wrong fault.Grouped) ([]response.Row, bool) {
	made := response.Row{Entity: strings.TrimSpace(c.value(fields, columnEntity)),
		Verdict: response.Verdict(strings.TrimSpace(c.value(fields, columnVerdict))),
		Code:    strings.TrimSpace(c.value(fields, columnCode)),
		Message: c.value(fields, columnMessage),
		Request: strings.TrimSpace(c.value(fields, columnRequest))}
	number, err := strconv.Atoi(strings.TrimSpace(c.value(fields, columnRow)))
	if err != nil {
		wrong.Add(noNumber, line)
	}
	made.Number = number
	original, known := originalOf(c.value(fields, columnSent))
	if !known {
		wrong.Add(noSent, line)
	}
	c.answer(&made, fields, line, wrong)
	return []response.Row{made}, original
}

// answer fills in what the application did with the row.
func (c columns) answer(made *response.Row, fields []string, line int, wrong fault.Grouped) {
	if !c.has(columnStatus) {
		if made.Verdict == "" {
			wrong.Add(noVerdict, line)
		}
		return
	}
	status, verdict, read := statusOf(c.value(fields, columnStatus), c.statuses)
	if !read {
		wrong.Add(noStatus, line)
	}
	if made.Verdict == "" {
		made.Verdict = verdict
	}
	if made.Code == "" {
		made.Code = status
	}
}

// originalOf reads whether a record was sent as it was before its damage, and
// whether what is written there says that or nothing.
func originalOf(written string) (original, known bool) {
	switch strings.TrimSpace(written) {
	case "":
		return false, true
	case sentOriginal:
		return true, true
	}
	return false, false
}

// statusOf reads an HTTP status. Nothing at all and nought are both a request
// that got no answer: the first is what a script leaves when its client failed,
// and the second is what curl and k6 write themselves.
func statusOf(written string, statuses response.Reading) (code string, verdict response.Verdict, read bool) {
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
	return strconv.Itoa(status), statuses.VerdictOf(status), true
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
