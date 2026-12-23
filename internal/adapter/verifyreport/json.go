// Package verifyreport writes what a comparison found in the two forms a
// machine reads: a JSON document for a script, and JUnit XML for the page of
// test results a CI server shows.
//
// Both surfaces write the same bytes from here, so a report saved from the
// window and one written by a pipeline can be compared.
package verifyreport

import (
	"encoding/json"

	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
)

// document is the JSON form, and every name in it is a contract: a pipeline
// reads them. A field may be added, and one that is here stays.
type document struct {
	// Passed is false exactly when qadg verify ends with the expectation code,
	// so a script that has only the file knows what the run ended with.
	Passed bool `json:"passed"`
	// Compared is how many entries of the manifest were held against an answer,
	// and NotApplied how many the manifest lists as damage that did not happen,
	// which leaves nothing to compare.
	Compared   int `json:"compared"`
	NotApplied int `json:"not_applied"`
	// NeverAnswered is how many records of the dataset got no answer.
	NeverAnswered int        `json:"never_answered"`
	Findings      []finding  `json:"findings"`
	Unsettled     []question `json:"unsettled"`
	Limits        []string   `json:"limits"`
}

// finding is one disagreement. Row, field and mutator are left out of one that
// is about a table rather than about an entry, and records is left out of one
// that is about an entry.
type finding struct {
	Kind       string `json:"kind"`
	Confidence string `json:"confidence"`
	Entity     string `json:"entity,omitempty"`
	Row        int    `json:"row,omitempty"`
	Field      string `json:"field,omitempty"`
	Mutator    string `json:"mutator,omitempty"`
	Records    int    `json:"records,omitempty"`
	Message    string `json:"message"`
}

// question is one entry the comparison could not judge.
type question struct {
	Entity  string `json:"entity,omitempty"`
	Row     int    `json:"row"`
	Field   string `json:"field,omitempty"`
	Mutator string `json:"mutator"`
	Reason  string `json:"reason"`
}

// JSON is the report as one line of JSON.
func JSON(promised manifest.Manifest, report verify.Report) ([]byte, error) {
	written := document{
		Passed:        !report.Failed(),
		Compared:      report.Compared,
		NotApplied:    len(promised.Defects()) - report.Compared,
		NeverAnswered: report.NeverReacted,
		Findings:      make([]finding, 0, len(report.Findings)),
		Unsettled:     make([]question, 0, len(report.Unsettled)),
		Limits:        append([]string{}, report.Limits...),
	}
	for _, found := range report.Findings {
		written.Findings = append(written.Findings, finding{
			Kind: found.Kind.Name(), Confidence: string(found.Confidence),
			Entity: tableOf(report, found.Entity), Row: found.Row, Field: found.Field,
			Mutator: string(found.Mutator), Records: found.Records, Message: found.Said(),
		})
	}
	for _, open := range report.Unsettled {
		written.Unsettled = append(written.Unsettled, question{
			Entity: tableOf(report, open.Entity), Row: open.Row, Field: open.Field,
			Mutator: string(open.Mutator), Reason: open.Reason,
		})
	}
	return json.Marshal(written)
}

// tableOf is the table a finding is in. The report leaves the name out of some
// findings when there is only one table to be in, and a program reading a file
// should not have to know that.
func tableOf(report verify.Report, named string) string {
	if len(report.Entities) == 1 {
		return report.Entities[0]
	}
	return named
}
