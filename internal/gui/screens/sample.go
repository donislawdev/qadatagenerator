package screens

import (
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// sampleResponseName is what the response record of the sample is called in
// the pictures of the manifest browser. The format names no file of its own,
// since the record is written by somebody else's test harness, so this is a
// name a picture shows rather than one this tool reads or writes.
const sampleResponseName = "application-response.json"

// sampleResultsName is the same for the answers a tool that sends requests wrote.
const sampleResultsName = "results.csv"

// Sample is a manifest and a response record small enough to read and wide
// enough to carry every kind of entry the screen draws differently.
//
// Every colour of the palette that means something appears at least once, and
// so does damage that was ordered and could not be applied and damage no record
// could take, because those are what this product exists to make visible. The
// reasons are the ones a run gives, copied from a manifest of 2026-12-23.
func Sample() Data {
	promised, problems := manifest.New("0.3", manifest.Run{
		GeneratedAt:    "2026-08-18T09:19:59Z",
		Seed:           "policy-walkthrough",
		Locale:         "pl-PL",
		CatalogVersion: "0.1",
		Recipe:         "policy walkthrough",
		RowsTotal:      6,
		RowsMutated:    4,
		Entities:       []manifest.Entity{{Name: "customer", Rows: 6}},
		Skipped: []manifest.Skipped{{
			Mutator: "L2.date.wrong_format", Layer: catalog.FieldShape,
			FailureKind:   manifest.RunLacksCapability,
			FailureReason: "this damage needs a column known to hold dates or times, which this run does not have",
		}, {
			Mutator: "L3.sentinel.placeholder_value", Layer: catalog.Domain,
			FailureKind:   manifest.Unimplemented,
			FailureReason: "this build carries no implementation of this damage, only its description",
		}},
	}, sampleDefects())
	if len(problems) > 0 {
		// A sample that is not a valid manifest would make every golden file
		// below it a statement about a document this tool would refuse.
		panic("the sample manifest is not valid: " + problems[0])
	}
	return Data{Promised: promised, Actual: sampleResponse(), HasActual: true}
}

func sampleDefects() []manifest.Defect {
	return []manifest.Defect{{
		ID:       "one",
		Location: manifest.Location{Entity: "customer", Row: 1, Field: "pesel"},
		Mutator:  "L3.checksum.off_by_one", Layer: catalog.Domain, Applied: true,
		ValueBefore: "44051401359", HasValueBefore: true,
		ValueAfter: "44051401358", HasValueAfter: true,
		Expectation: catalog.Rejection, Confidence: catalog.Hard,
		Rationale: "the check digit no longer agrees with the digits before it",
	}, {
		ID:       "two",
		Location: manifest.Location{Entity: "customer", Row: 2, Field: "last_name"},
		Mutator:  "L2.string.empty", Layer: catalog.FieldShape, Applied: true,
		ValueBefore: "Fronczek", HasValueBefore: true,
		ValueAfter: "", HasValueAfter: true,
		Expectation: catalog.Rejection, Confidence: catalog.Soft,
		Rationale: "a required column arrived empty",
	}, {
		ID:       "three",
		Location: manifest.Location{Entity: "customer", Row: 3, Field: "gender"},
		Mutator:  "L2.coercion.text_to_number", Layer: catalog.FieldShape, Applied: true,
		ValueBefore: "F", HasValueBefore: true,
		ValueAfter: "6", HasValueAfter: true,
		Expectation: catalog.Acceptance, Confidence: catalog.Soft,
		Rationale: "a value outside the set the column is documented to carry",
	}, {
		ID:       "four",
		Location: manifest.Location{Entity: "customer", Row: 4, Field: "quantity"},
		Mutator:  "L2.type.string_in_numeric", Layer: catalog.FieldShape, Applied: true,
		ValueBefore: "3492", HasValueBefore: true,
		ValueAfter: "n/a", HasValueAfter: true,
		Expectation: catalog.Warning, Confidence: catalog.Soft,
		Rationale: "text where the column is documented to carry a number",
	}, {
		ID:       "five",
		Location: manifest.Location{Entity: "customer", Row: 5, Field: "last_name"},
		Mutator:  "UNI.normalization.nfc_vs_nfd", Layer: "UNI", Applied: false,
		FailureKind: manifest.DeclinedByMutator,
		FailureReason: "no character of the value has a decomposed form, so it is written the same in " +
			"NFC and NFD, as plain Latin letters, digits and punctuation always are",
		Expectation: catalog.Acceptance, Confidence: catalog.Hard,
		Rationale: "the same text written with different characters",
	}, {
		ID:       "six",
		Location: manifest.Location{Entity: "customer", Row: 6, Field: "last_name"},
		Mutator:  "UNI.case.turkish_dotless_i", Layer: "UNI", Applied: false,
		FailureKind: manifest.DeclinedByMutator,
		FailureReason: "the value has no letter i or I without an accent, so there is nothing to swap " +
			"for the Turkish dotless i or dotted capital I",
		Expectation: catalog.Acceptance, Confidence: catalog.Soft,
		Rationale: "a letter that changes when its case does",
	}}
}

// refusedResponse answers for a row past the end of the six of the sample,
// which is the record a producer counting the header as a row writes, and
// which the comparison refuses rather than judge the wrong records.
func refusedResponse() response.Record {
	return response.Record{SpecVersion: "0.1", Rows: []response.Row{
		{Number: 7, Verdict: response.Accepted},
	}}
}

// lockedOutResponse is what an application answers when it lets nobody in: some
// of the records come back with a status that judges nothing, and an undamaged
// one is refused like the damaged ones. The last row is left out, so that the
// card holds three findings at once and has to scroll for the last.
func lockedOutResponse() response.Record {
	return response.Record{SpecVersion: "0.3", Rows: []response.Row{
		{Number: 1, Verdict: response.Errored, Code: "401"},
		{Number: 2, Verdict: response.Errored, Code: "401"},
		{Number: 3, Verdict: response.Errored, Code: "401"},
		{Number: 4, Verdict: response.Rejected, Code: "400"},
		{Number: 5, Verdict: response.Rejected, Code: "400"},
	}}
}

// sampleResponse answers about four of the six rows, and that is the point.
//
// One row disagrees with a hard expectation, one disagrees with a soft one, and
// two rows are absent, which is what makes the screen say what the comparison
// could not settle rather than pretending it settled everything.
func sampleResponse() response.Record {
	return response.Record{
		SpecVersion: "0.1",
		Rows: []response.Row{
			{Number: 1, Verdict: response.Rejected, Code: "ERR_CHECKSUM"},
			{Number: 2, Verdict: response.Accepted},
			{Number: 3, Verdict: response.Accepted},
			{Number: 4, Verdict: response.Rejected, Code: "ERR_TYPE"},
		},
	}
}
