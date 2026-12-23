package response_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// contains reports whether any problem carries the fragment, so that a test can
// name the fault it means without freezing the whole sentence.
func contains(problems []string, fragment string) bool {
	for _, problem := range problems {
		if strings.Contains(problem, fragment) {
			return true
		}
	}
	return false
}

// Whoever produced this file is going to run the tool again after fixing what
// it named, so a reader that stopped at the first fault would turn one mistake
// into as many runs as there are mistakes.
func TestEveryFaultOfARecordIsNamedInOnePass(t *testing.T) {
	record := response.Record{
		Rows: []response.Row{
			{Number: 0, Verdict: response.Accepted},
			{Number: 2, Verdict: "maybe"},
			{Number: 3, Verdict: response.Rejected},
			{Number: 3, Verdict: response.Rejected},
		},
	}

	problems := record.Problems()
	named := map[string]string{
		"the version of the format nobody wrote": "which version of the format",
		"a row numbered below one":               "rows count from one",
		"a verdict that is neither of the two":   `"maybe"`,
		"a row answered twice":                   "answered twice",
	}
	for fault, fragment := range named {
		if !contains(problems, fragment) {
			t.Errorf("%s was not named: %v", fault, problems)
		}
	}
	if len(problems) != len(named) {
		t.Errorf("a record with %d faults named %d problems: %v",
			len(named), len(problems), problems)
	}
}

// Two documents describing one run have to be comparable line by line, which is
// the same rule the rest of this project follows about iteration order.
func TestTheProblemsComeBackInOneOrderRatherThanTheOrderTheyWereFound(t *testing.T) {
	record := response.Record{
		Rows: []response.Row{
			{Number: 9, Verdict: "no idea"},
			{Number: 1, Verdict: "also no idea"},
			{Number: 0, Verdict: response.Accepted},
		},
	}
	problems := record.Problems()
	if !sort.StringsAreSorted(problems) {
		t.Errorf("the problems came back in the order they were found: %v", problems)
	}
}

// 🔴 An empty list and no list are two answers (DEC-271). The first says the
// application reacted to nothing, which is every row going missing and, for a
// dataset of no rows, the only true answer. The second says nothing, and reading
// it as the first would blame the application for a producer that wrote no list.
// Until 2026-11-03 both were refused, so a dataset of no rows could not be
// compared at all (B-338).
func TestAnEmptyListOfRowsIsAnAnswerAndNoListIsNot(t *testing.T) {
	empty := response.Record{SpecVersion: "0.2", HasRows: true}
	if problems := empty.Problems(); len(problems) != 0 {
		t.Errorf("a record saying the application reacted to nothing was refused: %v", problems)
	}

	unlisted := response.Record{SpecVersion: "0.2"}
	problems := unlisted.Problems()
	if !contains(problems, "carries no list of rows") {
		t.Fatalf("a record without a list of rows was not refused: %v", problems)
	}
	if len(problems) != 1 {
		t.Errorf("a record whose only fault is having no list named %d problems: %v",
			len(problems), problems)
	}
}

// The other side of the same rule. A record this reader accepts has to come
// back with nothing to say, or the faults above would be true of every file.
func TestARecordWithNothingWrongWithItNamesNoProblem(t *testing.T) {
	record := response.Record{
		SpecVersion: "1.0",
		Rows: []response.Row{
			{Number: 1, Verdict: response.Accepted},
			{Number: 2, Verdict: response.Rejected, Code: "22001", Message: "value too long"},
		},
	}
	if problems := record.Problems(); len(problems) != 0 {
		t.Fatalf("a usable record was refused: %v", problems)
	}
}

// A row that is not numbered has no number to have been answered twice about,
// so two of them are two faults about numbering rather than one duplicate. The
// order of the two checks is what decides this, which is why it is named.
//
// Since 2026-11-03 the two are said in one sentence that counts them (B-339),
// where until then they were two sentences, one a row.
func TestARowWithNoUsableNumberIsNotAlsoCountedAsAnsweredTwice(t *testing.T) {
	record := response.Record{
		SpecVersion: "1.0",
		Rows: []response.Row{
			{Number: 0, Verdict: response.Accepted},
			{Number: 0, Verdict: response.Accepted},
		},
	}
	problems := record.Problems()
	if contains(problems, "answered twice") {
		t.Errorf("two unnumbered rows were reported as one row answered twice: %v", problems)
	}
	if len(problems) != 1 || !strings.HasPrefix(problems[0], "2 rows are numbered 0") {
		t.Errorf("two unnumbered rows were not said as two rows numbered 0: %v", problems)
	}
}

// 🔴 Four hundred thousand rows wrong the same way are one reason with a few of
// their numbers, not four hundred thousand sentences (B-339). Measured on
// 2026-10-27 before the change: four repeated numbers were four sentences.
// Two ways a row can be wrong are held here, each repeated over the whole
// record, and each has to come out once and say how many more rows it covers.
func TestRowsWrongTheSameWayAreSaidOnce(t *testing.T) {
	const repeated = 400_000
	rows := make([]response.Row, 0, 3*repeated)
	for number := 1; number <= repeated; number++ {
		rows = append(rows,
			response.Row{Number: number, Verdict: response.Accepted},
			response.Row{Number: number, Verdict: response.Accepted})
	}
	for number := 1; number <= repeated; number++ {
		rows = append(rows, response.Row{Entity: "order", Number: number, Verdict: "maybe"})
	}
	problems := response.Record{SpecVersion: "1.0", Rows: rows}.Problems()
	said := strings.Join(problems, ". ")
	if len(problems) != 2 || len(said) > 600 {
		t.Fatalf("%d rows wrong two ways gave %d problems, %d bytes: %.300s",
			3*repeated, len(problems), len(said), said)
	}
	for _, want := range []string{
		"rows 1, 2, 3 and 399997 more are each answered twice",
		`rows 1, 2, 3 and 399997 more of order have the verdict "maybe"`,
		"Rows of different entities each name their entity",
	} {
		if !strings.Contains(said, want) {
			t.Errorf("the problems do not say %q: %s", want, said)
		}
	}
}

// A field the producer did not mention is not a field that survived. It is a
// field nobody looked at, and the difference is the measured one: a database
// taking a row, turning text into zero and cutting a string to the column width
// reports no error at all. Recorded as DEC-166.
func TestAFieldNobodyReadBackIsNotAFieldThatSurvived(t *testing.T) {
	const sent = "90041158021"

	unread := response.Row{Number: 1, Verdict: response.Accepted}
	if changed, known := unread.Changed("national_id", sent); known {
		t.Errorf("a producer that read nothing back was taken to have answered (changed=%v)", changed)
	}

	elsewhere := response.Row{
		Number: 1, Verdict: response.Accepted,
		Stored: map[string]response.Held{"email": {Text: "somebody@example.test"}}, HasStored: true,
	}
	if changed, known := elsewhere.Changed("national_id", sent); known {
		t.Errorf("a field the producer never mentioned was answered for (changed=%v)", changed)
	}

	held := response.Row{
		Number: 1, Verdict: response.Accepted,
		Stored: map[string]response.Held{"national_id": {Text: sent}}, HasStored: true,
	}
	if changed, known := held.Changed("national_id", sent); !known || changed {
		t.Errorf("a field held as it was sent came back changed=%v known=%v", changed, known)
	}

	cut := response.Row{
		Number: 1, Verdict: response.Accepted,
		Stored: map[string]response.Held{"national_id": {Text: "9004115802"}}, HasStored: true,
	}
	if changed, known := cut.Changed("national_id", sent); !known || !changed {
		t.Errorf("a field cut to the column width came back changed=%v known=%v", changed, known)
	}
}

// An application answering with a number answers with the value and not with its
// spelling, so 10.5 is the 10.50 it was sent. Text is compared as it stands, and
// a text that is not a number is not one because its digits look like it.
func TestANumberIsHeldWhateverWayItIsWritten(t *testing.T) {
	for _, each := range []struct {
		held, sent string
		number     bool
		same       bool
	}{
		{"10.5", "10.50", true, true},
		{"10.5", "10.50", false, false},
		{"1e5", "100000", true, true},
		{"1.0E+2", "100", true, true},
		{"0", "-0.00", true, true},
		{"0", "0e999999999999999999999", true, false}, // a power past what is counted is compared as text
		{"-7", "-7", true, true},
		{"7", "-7", true, false},
		{"9007199254740993", "9007199254740992", true, false},
		{"0.1", "0.10000000000000001", true, false},
		{"7", "007", true, false},
		{"1", "+1", true, false},
		{"0", "not a number", true, false},
		{"0", "", true, false},
		{"5", "5\n", true, false},
		{"100", "10", true, false},
	} {
		row := response.Row{Number: 1, Verdict: response.Accepted, HasStored: true,
			Stored: map[string]response.Held{"v": {Text: each.held, Number: each.number}}}
		if changed, known := row.Changed("v", each.sent); !known || changed == each.same {
			t.Errorf("%q held as a number=%v where %q was sent came back changed=%v",
				each.held, each.number, each.sent, changed)
		}
	}
}

// The same pair for anything the application said without refusing the row.
// Treating silence as agreement is what this file exists to prevent.
func TestSilenceAboutWarningsIsNotTheAbsenceOfWarnings(t *testing.T) {
	silent := response.Row{Number: 1, Verdict: response.Accepted}
	if marked, known := silent.Marked(); known {
		t.Errorf("a producer that answered nothing about warnings was read as answering (marked=%v)", marked)
	}

	none := response.Row{Number: 1, Verdict: response.Accepted, HasWarnings: true}
	if marked, known := none.Marked(); !known || marked {
		t.Errorf("a producer that said there were no warnings came back marked=%v known=%v", marked, known)
	}

	some := response.Row{
		Number: 1, Verdict: response.Accepted,
		HasWarnings: true, Warnings: []string{"the value was cut to the column width"},
	}
	if marked, known := some.Marked(); !known || !marked {
		t.Errorf("a producer that named a warning came back marked=%v known=%v", marked, known)
	}
}

// The same number under two entities is two rows of a dataset of two tables,
// and only one place named twice is one row answered twice. Whether a row with
// no entity and a row naming one are the same place is for the comparison to
// say, because only the manifest knows how many tables there are.
func TestTheSameNumberUnderTwoEntitiesIsTwoRows(t *testing.T) {
	two := response.Record{SpecVersion: "0.2", Rows: []response.Row{
		{Entity: "customer", Number: 1, Verdict: response.Accepted},
		{Entity: "order", Number: 1, Verdict: response.Rejected},
		{Number: 1, Verdict: response.Rejected},
	}}
	if problems := two.Problems(); len(problems) > 0 {
		t.Errorf("row 1 of two tables and a row 1 of no table named came back as %v", problems)
	}

	twice := response.Record{SpecVersion: "0.2", Rows: []response.Row{
		{Entity: "order", Number: 1, Verdict: response.Accepted},
		{Entity: "order", Number: 1, Verdict: response.Rejected},
	}}
	problems := twice.Problems()
	if len(problems) != 1 || !strings.Contains(problems[0], "row 1 of order is answered twice") {
		t.Errorf("one place named twice came back as %v", problems)
	}

	// Numbered from one in each of two tables and named in neither, which is
	// what a producer of two tables writes first, and the sentence says what
	// is missing rather than only that row 1 repeats.
	unnamed := response.Record{SpecVersion: "0.2", Rows: []response.Row{
		{Number: 1, Verdict: response.Accepted},
		{Number: 1, Verdict: response.Rejected},
	}}
	if said := strings.Join(unnamed.Problems(), ". "); !strings.Contains(said, "row 1 is answered twice") ||
		strings.Count(said, "each name their entity") != 1 {
		t.Errorf("row 1 twice without an entity came back as %q", said)
	}
}
