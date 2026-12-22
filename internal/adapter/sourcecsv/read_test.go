package sourcecsv_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/sourcecsv"
	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// written puts a file on the disk exactly as given, bytes and all.
//
// The bytes matter here more than anywhere else in this project: this is the one
// package whose whole job is to accept what somebody else wrote, so a helper
// that normalised line endings on the way in would test a file nobody has.
func written(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("cannot write the file this test reads: %v", err)
	}
	return path
}

// allRows walks a file to the end and returns what came out.
func allRows(t *testing.T, file *sourcecsv.File) [][]string {
	t.Helper()
	var rows [][]string
	for {
		record, more, err := file.Next()
		if err != nil {
			t.Fatalf("reading stopped: %v", err)
		}
		if !more {
			return rows
		}
		rows = append(rows, record.Values)
	}
}

func TestAFileIsReadIntoATableAndItsRecords(t *testing.T) {
	path := written(t, "contacts.csv", "id,name\n1,Ada\n2,Grace\n")
	file, err := sourcecsv.Open(path, ',', corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("cannot open an ordinary file: %v", err)
	}
	defer func() { _ = file.Close() }()

	table := file.Table()
	if table.Entity != "contacts" {
		t.Errorf("the records were called %q rather than after the file", table.Entity)
	}
	if want := []string{"id", "name"}; strings.Join(table.Columns, ",") != strings.Join(want, ",") {
		t.Errorf("the columns came out as %v", table.Columns)
	}
	if table.Rows != 2 {
		t.Errorf("2 records went in and the table says %d", table.Rows)
	}
	if rows := allRows(t, file); len(rows) != 2 || rows[1][1] != "Grace" {
		t.Errorf("the records came out as %v", rows)
	}
}

// 🔴 The two passes are the whole shape of DEC-155, so the count has to be
// right before a single record comes out. A caller building a manifest envelope
// asks for it before the first row is damaged.
func TestTheRowCountIsKnownBeforeTheFirstRecord(t *testing.T) {
	path := written(t, "contacts.csv", "a\n1\n2\n3\n4\n5\n")
	file, err := sourcecsv.Open(path, ',', corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	defer func() { _ = file.Close() }()
	if file.Table().Rows != 5 {
		t.Fatalf("the count is %d before anything was read", file.Table().Rows)
	}
	if rows := allRows(t, file); len(rows) != file.Table().Rows {
		t.Errorf("the count promised %d rows and the walk gave %d", file.Table().Rows, len(rows))
	}
}

// Quoting, embedded delimiters and records spanning lines are the reason this
// side uses a real parser rather than splitting on a character.
func TestQuotedFieldsSurviveTheWayTheyWereWritten(t *testing.T) {
	path := written(t, "notes.csv", "id,note\n1,\"a, b\"\n2,\"line\nbreak\"\n3,\"say \"\"hi\"\"\"\n")
	file, err := sourcecsv.Open(path, ',', corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	defer func() { _ = file.Close() }()
	rows := allRows(t, file)
	want := []string{"a, b", "line\nbreak", `say "hi"`}
	for at, expected := range want {
		if rows[at][1] != expected {
			t.Errorf("row %d carried %q rather than %q", at+1, rows[at][1], expected)
		}
	}
}

// A file whose quoting is broken is refused by name. Reading it into whatever
// the salvage produces would be damage this tool did not order and does not
// describe.
func TestBrokenQuotingIsRefusedRatherThanSalvaged(t *testing.T) {
	path := written(t, "broken.csv", "id,note\n1,\"unclosed\n2,fine\n")
	if _, err := sourcecsv.Open(path, ',', corrupt.NeverStops{}); err == nil {
		t.Fatal("a file with broken quoting was read as though it were fine")
	}
}

// A row with the wrong number of fields is refused rather than read into
// columns that have quietly shifted.
func TestARaggedRowIsRefused(t *testing.T) {
	path := written(t, "ragged.csv", "a,b,c\n1,2,3\n4,5\n")
	_, err := sourcecsv.Open(path, ',', corrupt.NeverStops{})
	if err == nil {
		t.Fatal("a row short of a field was accepted")
	}
	if !strings.Contains(err.Error(), "ragged.csv") {
		t.Errorf("the refusal has to name the file and says %q", err)
	}
}

// A refusal of the parser says what is wrong in words about the file, and a
// file that is not text at all is named as such rather than as a quotation mark
// out of place (UX-GUI-012).
//
// The canary is the last row: text with a zero byte inside a value, which the
// zero byte mutator of this tool writes, has to be read as it always was. A
// check that refused every file holding a zero byte would fail there, and one
// that never looked would fail on the picture.
func TestARefusalOfTheParserSaysWhatIsWrongWithTheFile(t *testing.T) {
	for _, given := range []struct {
		name, content string
		says          string
		never         string
	}{
		{"picture.png", "\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x01\"\x08\n",
			"is not comma separated text", "quotation mark"},
		{"stray.csv", "id,note\n1,say \"hi\"\n",
			"line 2, column 7 has a quotation mark inside a field", "is not comma separated text"},
		{"unclosed.csv", "id,note\n1,\"unclosed\n2,fine\n",
			"does not end where it should", "is not comma separated text"},
		{"ragged.csv", "a,b,c\n1,2,3\n4,5\n",
			"line 3 has a different number of fields from the header row", "is not comma separated text"},
		{"zero.csv", "id,name\n1,\"Kowal\x00ski\"\n", "", ""},
	} {
		_, err := sourcecsv.Open(written(t, given.name, given.content), ',', corrupt.NeverStops{})
		if given.says == "" {
			if err != nil {
				t.Errorf("%s holds a zero byte inside a value that parses, and was refused: %v", given.name, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s was read, and has to be refused", given.name)
			continue
		}
		if !strings.Contains(err.Error(), given.says) {
			t.Errorf("the refusal of %s has to say %q, and says %q", given.name, given.says, err)
		}
		if strings.Contains(err.Error(), given.never) {
			t.Errorf("the refusal of %s must not say %q, and says %q", given.name, given.never, err)
		}
		if strings.Contains(err.Error(), "parse error") {
			t.Errorf("the refusal of %s still speaks the words of the parser: %q", given.name, err)
		}
	}
}

func TestAFileWithNothingInItIsRefused(t *testing.T) {
	if _, err := sourcecsv.Open(written(t, "empty.csv", ""), ',', corrupt.NeverStops{}); err == nil {
		t.Error("an empty file was accepted")
	}
}

// A header with no rows under it is its own refusal, because there is nothing
// to damage and a run that wrote an empty file with a manifest beside it would
// look like a run that did something.
func TestAHeaderWithNoRecordsIsRefused(t *testing.T) {
	_, err := sourcecsv.Open(written(t, "headings.csv", "a,b\n"), ',', corrupt.NeverStops{})
	if err == nil {
		t.Fatal("a file of headings alone was accepted")
	}
	// The move is asked for through fault.Says, which is the whole of what a
	// refusal has to say. It used to be the second sentence of the message,
	// which meant the reader also got the sentence for the failure's kind
	// underneath it and had two next moves to choose between.
	if !strings.Contains(fault.Says(err), "at least one row") {
		t.Errorf("the refusal has to say what would work, and says %q", fault.Says(err))
	}
}

// A column with no name cannot be pointed at in a manifest, and two columns of
// one name make every location ambiguous. Both are refused rather than repaired,
// because repairing invents a name that is not in the file.
func TestAHeaderThatCannotNameAColumnIsRefused(t *testing.T) {
	for _, given := range []struct {
		name    string
		content string
		says    string
	}{
		{"blank.csv", "a,,c\n1,2,3\n", "no name"},
		{"twice.csv", "a,b,a\n1,2,3\n", "two columns"},
	} {
		_, err := sourcecsv.Open(written(t, given.name, given.content), ',', corrupt.NeverStops{})
		if err == nil {
			t.Errorf("%s was accepted", given.name)
			continue
		}
		if !strings.Contains(err.Error(), given.says) {
			t.Errorf("%s was refused with %q, which does not say %q", given.name, err, given.says)
		}
	}
}

// A byte order mark is taken off the first column name and reported, rather
// than left to become part of it. A column whose name still began with one would be a column
// no policy could exclude and no manifest reader could match.
func TestAByteOrderMarkIsTakenOffAndReported(t *testing.T) {
	path := written(t, "excel.csv", "\ufeffid,name\n1,Ada\n")
	file, err := sourcecsv.Open(path, ',', corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	defer func() { _ = file.Close() }()
	if got := file.Table().Columns[0]; got != "id" {
		t.Errorf("the first column is called %q", got)
	}
	if !file.HadByteOrderMark() {
		t.Error("the file began with a byte order mark and nothing says so, " +
			"so the output would lose it in silence")
	}
}

// Blanks are counted rather than sampled. A column of national identifiers with
// gaps in it is still one, and a blank is evidence of nothing either way.
//
// 🔴 A blank cell and a blank LINE are different things, and this test is where
// that was measured rather than assumed. A line with nothing on it at all is not
// a record for a comma separated file, so the parser steps over it and it never
// reaches a sample, a count or the file that gets written back. A line holding a
// space is a record whose one field is blank, and that one is counted.
//
// The consequence is not confined to this package: a file with blank lines in it
// comes back without them, which is a change nobody ordered. It is stated in
// what a run says about itself, beside the encoding and the line endings.
func TestABlankCellIsCountedAndABlankLineIsNotEvenARecord(t *testing.T) {
	path := written(t, "gaps.csv", "a\n1\n\n2\n \n3\n")
	file, err := sourcecsv.Open(path, ',', corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	defer func() { _ = file.Close() }()

	if file.Table().Rows != 4 {
		t.Errorf("6 lines carried 4 records and the count says %d", file.Table().Rows)
	}
	sample := file.Samples()[0]
	if sample.NonEmpty != 3 || sample.Empty != 1 {
		t.Errorf("3 values and 1 blank cell went in, and the sample says %d and %d",
			sample.NonEmpty, sample.Empty)
	}
	if len(sample.Values) != 3 {
		t.Errorf("the kept values are %v", sample.Values)
	}
}

// The sample is capped and the counts are not, which is what lets a report say
// how much of a column was looked at rather than leave it assumed.
func TestTheSampleIsCappedAndTheCountIsNot(t *testing.T) {
	var file strings.Builder
	file.WriteString("a\n")
	rows := sourcecsv.SampleCap + 25
	for row := 0; row < rows; row++ {
		file.WriteString("x\n")
	}
	opened, err := sourcecsv.Open(written(t, "long.csv", file.String()), ',', corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	defer func() { _ = opened.Close() }()

	sample := opened.Samples()[0]
	if len(sample.Values) != sourcecsv.SampleCap {
		t.Errorf("the cap is %d and %d values were kept", sourcecsv.SampleCap, len(sample.Values))
	}
	if sample.NonEmpty != rows {
		t.Errorf("%d values went in and the count says %d", rows, sample.NonEmpty)
	}
	if opened.Table().Rows != rows {
		t.Errorf("the row count is capped too, at %d", opened.Table().Rows)
	}
}

// Another delimiter is read as asked. This is exactly where an import falls
// over, so it is a setting rather than a detail.
func TestAnotherDelimiterIsRead(t *testing.T) {
	file, err := sourcecsv.Open(written(t, "euro.csv", "a;b\n1;2\n"), ';', corrupt.NeverStops{}) // punctuation: test data
	if err != nil {
		t.Fatalf("cannot open a semicolon separated file: %v", err)
	}
	defer func() { _ = file.Close() }()
	if rows := allRows(t, file); len(rows) != 1 || rows[0][1] != "2" {
		t.Errorf("the row came out as %v", rows)
	}
}

// A record carries no parent, because one file is one table. A writer handed
// something else would put a column of relations into a flat file.
func TestARecordFromAFileBelongsToNobody(t *testing.T) {
	file, err := sourcecsv.Open(written(t, "flat.csv", "a\n1\n"), ',', corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	defer func() { _ = file.Close() }()
	record, _, err := file.Next()
	if err != nil {
		t.Fatalf("cannot read: %v", err)
	}
	if record.Parent != dataset.NoParent {
		t.Errorf("a record read from a flat file says its parent is row %d", record.Parent)
	}
}

// Closing twice is the ordinary case rather than a mistake: a walk that reaches
// the end closes itself, and the caller that opened the file closes it too.
func TestClosingTwiceIsAllowed(t *testing.T) {
	file, err := sourcecsv.Open(written(t, "short.csv", "a\n1\n"), ',', corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("cannot open: %v", err)
	}
	allRows(t, file)
	if err := file.Close(); err != nil {
		t.Errorf("closing a file whose walk already ended failed: %v", err)
	}
	if err := file.Close(); err != nil {
		t.Errorf("closing twice failed: %v", err)
	}
}

func TestTheRecordsAreNamedAfterTheFileWithoutItsExtension(t *testing.T) {
	for path, want := range map[string]string{
		"contacts.csv":           "contacts",
		"/tmp/a/b/customers.CSV": "customers",
		"no-extension":           "no-extension",
		"two.dots.csv":           "two.dots",
	} {
		if got := sourcecsv.EntityOf(path); got != want {
			t.Errorf("%s gave the entity %q rather than %q", path, got, want)
		}
	}
}

// A hostile column name does not come back amplified into somebody's log.
//
// 🔴 This is the third road to the same channel, and the first two are worth
// naming because the note left with the first one asked how many there were.
// The recipe reader was bounded on 2026-08-02 after a two hundred kilobyte
// value produced a two hundred kilobyte message. The errors of the numbering
// schemes are the second road and are still open. This is the third, and it is
// the worst placed of them: a recipe has a hard limit of 256 kB, while a data
// file deliberately has none, so a column name here can be as large as the file.
//
// Measured before the bound existed: a name of sixty four kilobytes produced a
// refusal of 65 927 bytes.
func TestALongColumnNameDoesNotComeBackAsALongMessage(t *testing.T) {
	const nameLength = 64 * 1024
	huge := strings.Repeat("k", nameLength)
	path := written(t, "wide.csv", huge+","+huge+"\n1,2\n")

	_, err := sourcecsv.Open(path, ',', corrupt.NeverStops{})
	if err == nil {
		t.Fatal("two columns of one name were accepted, so no manifest location could name either")
	}
	// Generous against the sentence and strict against the name: the four parts
	// of a refusal are allowed to grow, the untrusted part is not.
	if len(err.Error()) > 2000 {
		t.Errorf("the refusal is %d bytes for a column name of %d, so it grows with the input",
			len(err.Error()), nameLength)
	}
	if strings.Contains(err.Error(), huge) {
		t.Error("the refusal carries the whole column name")
	}
}

// A file replaced between the two readings is refused rather than damaged as
// though it were the one that was surveyed.
//
// 🔴 Both halves are here because they fail differently. A changed header means
// the manifest would name columns that are not the ones the values came from. A
// changed record count means the envelope promises a number of rows the output
// does not have, and the writer does not check the width of what it is handed,
// so the output file ends up ragged under its own header.
//
// Measured on 2026-08-11 before either check existed: a survey of two columns
// and three records, a replacement, and then one record of three values handed
// over with no error and an exit code of zero.
func TestAFileReplacedBetweenTheTwoReadingsIsRefused(t *testing.T) {
	for _, given := range []struct {
		what        string
		first, then string
		says        string
	}{
		{
			what:  "different columns",
			first: "a,b\n1,2\n3,4\n",
			then:  "x,y\n1,2\n3,4\n",
			says:  "columns",
		},
		{
			what:  "fewer records",
			first: "a,b\n1,2\n3,4\n5,6\n",
			then:  "a,b\n1,2\n",
			says:  "records",
		},
		{
			what:  "more records",
			first: "a,b\n1,2\n",
			then:  "a,b\n1,2\n3,4\n5,6\n",
			says:  "records",
		},
	} {
		t.Run(given.what, func(t *testing.T) {
			path := written(t, "moving.csv", given.first)
			file, err := sourcecsv.Open(path, ',', corrupt.NeverStops{})
			if err != nil {
				t.Fatalf("the first reading refused a good file: %v", err)
			}
			if err := os.WriteFile(path, []byte(given.then), 0o600); err != nil {
				t.Fatal(err)
			}

			var refusal error
			for {
				_, more, err := file.Next()
				if err != nil {
					refusal = err
					break
				}
				if !more {
					break
				}
			}
			if refusal == nil {
				t.Fatal("the replaced file was read to the end without a word")
			}
			if !strings.Contains(refusal.Error(), "changed while it was being read") {
				t.Errorf("the refusal does not say the file changed: %v", refusal)
			}
			if !strings.Contains(refusal.Error(), given.says) {
				t.Errorf("the refusal does not say what differed, wanted %q: %v",
					given.says, refusal)
			}
		})
	}
}

// A file that did not change is still read to the end, so that the refusal
// above did not buy itself by refusing everything.
func TestAFileThatDidNotChangeIsReadToTheEnd(t *testing.T) {
	path := written(t, "still.csv", "a,b\n1,2\n3,4\n5,6\n")
	file, err := sourcecsv.Open(path, ',', corrupt.NeverStops{})
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	for {
		_, more, err := file.Next()
		if err != nil {
			t.Fatalf("an unchanged file was refused after %d records: %v", seen, err)
		}
		if !more {
			break
		}
		seen++
	}
	if seen != 3 {
		t.Errorf("read %d records, want 3", seen)
	}
}

// A file in an encoding of one byte a letter is refused on the line where it
// shows, in the header and in a record, and in the second reading as well.
//
// Until 2026-12-22 its bytes went out as they came in, under a note saying the
// output is UTF-8. Windows-1250 is what a Polish Excel writes as plain CSV.
func TestAFileThatIsNotUTF8IsRefusedOnItsLine(t *testing.T) {
	for _, tc := range []struct{ name, content, says string }{
		{"in the header", "id,imi\xea\n1,Ola\n", "Line 1 "},
		{"in a record", "id,name\n1,Ola\n2,\xaf\xf3\xb3w\n", "Line 3 "},
		{"after a value of two lines", "id,name\n1,\"a\nb\"\n2,\xb3\n", "Line 4 "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := sourcecsv.Open(written(t, "people.csv", tc.content), ',', corrupt.NeverStops{})
			if err == nil {
				t.Fatal("the file was read as if its letters were UTF-8")
			}
			if fault.KindOf(err) != fault.Data {
				t.Errorf("the refusal is of kind %v, and the file is the data being worked on", fault.KindOf(err))
			}
			if !strings.Contains(err.Error(), tc.says) || !strings.Contains(err.Error(), "people.csv") {
				t.Errorf("the refusal reads %q, without the file or without %q", err, tc.says)
			}
		})
	}
	if _, err := sourcecsv.Open(written(t, "people.csv", "id,name\n1,Żółw\n"), ',', corrupt.NeverStops{}); err != nil {
		t.Errorf("Polish letters in UTF-8 were refused: %v", err)
	}
}

// A file in UTF-16 or UTF-32 is refused by the name of its encoding, whatever
// the parser would have made of it.
//
// The first two were read, damaged and written back as garbage with an exit
// code of zero until 2026-12-22, and the third was called a picture or an
// archive. They are what Windows PowerShell writes when > sends a file through
// it, and what two entries of the save dialog in Notepad do.
func TestAFileInAnotherEncodingIsRefusedByName(t *testing.T) {
	for _, tc := range []struct{ name, mark, before, after, text, says string }{
		{"one column", "\xff\xfe", "", "\x00", "pesel\n44051401359\n", "UTF-16 little endian"},
		{"big endian", "\xfe\xff", "\x00", "", "id,pesel\n1,44051401359\n", "UTF-16 big endian"},
		{"several columns", "\xff\xfe", "", "\x00", "id,pesel\n1,44051401359\n", "UTF-16 little endian"},
		{"four bytes a letter", "\xff\xfe\x00\x00", "", "\x00\x00\x00", "pesel\n44051401359\n", "UTF-32 little endian"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content := tc.mark
			for _, letter := range tc.text {
				content += tc.before + string(letter) + tc.after
			}
			path := written(t, "people.csv", content)
			_, err := sourcecsv.Open(path, ',', nil)
			if err == nil {
				t.Fatal("the file was read as a table")
			}
			if fault.KindOf(err) != fault.Data {
				t.Errorf("the refusal is of kind %v, and the file is the data being worked on", fault.KindOf(err))
			}
			if !strings.Contains(err.Error(), tc.says) || !strings.Contains(err.Error(), "people.csv") {
				t.Errorf("the refusal reads %q, without the file or without %s", err, tc.says)
			}
		})
	}
}
