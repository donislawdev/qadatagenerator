package responsefile

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The table JMeter keeps of a run, which has columns of its own.
//
// # Why it is read rather than asked to be converted
//
// curl and k6 print what they are told to, so the requests made for them print
// a table of this format. JMeter writes its own, and the only thing in it that
// comes from the requests is the name of each. So the name says which rows were
// sent (request.Read), and the other columns are left alone.

// The columns read from it, in the small letters this reader compares names in.
const (
	jmeterLabel   = "label"
	jmeterStatus  = "responsecode"
	jmeterMessage = "responsemessage"
)

// jmeter is where the columns of such a table stand.
type jmeter struct {
	label, status, message int
	statuses               response.Reading
}

// jmeterOf recognises the table by its header.
func jmeterOf(header []string, statuses response.Reading) (jmeter, bool) {
	found := jmeter{label: -1, status: -1, message: -1, statuses: statuses}
	for at, written := range header {
		switch named(written) {
		case jmeterLabel:
			found.label = at
		case jmeterStatus:
			found.status = at
		case jmeterMessage:
			found.message = at
		}
	}
	return found, found.label >= 0 && found.status >= 0
}

// noRecords is a line about a request this program did not write.
var noRecords = fault.Reason{
	One: "is about a request whose name does not say which row it sent, so it is not one of the requests " +
		"made with the dataset",
	Many: "are about requests whose names do not say which row they sent, so they are not the requests " +
		"made with the dataset",
}

// rows is every row the request of a line carried. All of them got its answer.
func (j jmeter) rows(fields []string, line int, wrong fault.Grouped) ([]response.Row, bool) {
	label := fields[j.label]
	sent, original, ok := request.Read(label)
	if !ok {
		wrong.Add(noRecords, line)
		return nil, false
	}
	code, verdict, read := statusOf(fields[j.status], j.statuses)
	said := ""
	if !read {
		// JMeter puts the name of the error where the status would be when no
		// answer came, and says what happened beside it.
		code, verdict = response.NoAnswer, response.Errored
	}
	if j.message >= 0 {
		said = strings.TrimSpace(fields[j.message])
	}
	rows := make([]response.Row, 0, 1)
	for _, of := range sent {
		for number := of.From; number <= of.To; number++ {
			if len(rows) > MaxRows {
				// Refused by the count of the whole table.
				return rows, original
			}
			rows = append(rows, response.Row{Entity: of.Entity, Number: number, Verdict: verdict,
				Code: code, Message: said, Request: label})
		}
	}
	return rows, original
}
