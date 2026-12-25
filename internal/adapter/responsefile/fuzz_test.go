package responsefile

import (
	"slices"
	"testing"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// told is what is wrong with an answer of this reader, whichever way it went.
//
// A record read is one the comparison can hold to a manifest: every row has a
// number from one up, a verdict of the format and a place of its own. Anything
// else is refused as a document that is wrong or as more than this build holds,
// in readable text of a bounded length.
func told(record response.Record, err error) string {
	if err != nil {
		switch {
		case fault.KindOf(err) != fault.Config && fault.KindOf(err) != fault.Data:
			return "refused as " + fault.KindOf(err).String()
		case err.Error() == "" || !utf8.ValidString(err.Error()):
			return "refused in words nobody can read"
		}
		return ""
	}
	seen := map[response.Place]bool{}
	for _, row := range record.Rows {
		switch {
		case row.Number < 1:
			return "a row below one was read"
		case !slices.Contains([]response.Verdict{response.Accepted, response.Rejected, response.Errored}, row.Verdict):
			return "a verdict outside the format was read"
		case seen[row.Place()]:
			return "one place was read twice"
		}
		seen[row.Place()] = true
	}
	return ""
}

// 🔴 Whatever bytes somebody hands over, the reader gives a record that can be
// compared or a reason in words. The file comes from a program this project has
// never seen.
func FuzzAnyFileOfResultsIsReadOrRefusedInWords(f *testing.F) {
	for _, seed := range []string{
		"row,status\n1,201\n2,422\n", "\xef\xbb\xbfrow\tstatus\r\n1\t000\r\n",
		"row;status\n1;201\n", // punctuation: test data
		"row,entity,verdict,code,message\n1,customer,error,E1,\"a \"\"b\"\"\n\"\n", "row,status\n1,-0\n", "row,status\n9999999999999999999,201\n",
		"row,row\n", "row,status\n1,201,\n", "\"", "", "\xff\xfe", "row,status\n\x00,\x00\n",
		`{"spec_version":"0.3","rows":[{"row":1,"verdict":"error","code":"503"}]}`,
		`{"spec_version":"0.9","rows":[{"row":1,"verdict":"accepted","new":1}]}`, `[{}]`, `{"rows":null}`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		if wrong := told(decode(raw, "results.csv", response.UsualReading())); wrong != "" {
			t.Errorf("%s\n%q", wrong, raw)
		}
	})
}

// The check above has to see each of these, or the target proves nothing.
func TestTheCheckOfTheFuzzTargetSeesABrokenReader(t *testing.T) {
	row := func(number int, verdict response.Verdict) response.Row {
		return response.Row{Number: number, Verdict: verdict}
	}
	for what, rows := range map[string][]response.Row{
		"a row of nought":   {row(0, response.Accepted)},
		"a verdict of none": {row(1, "")},
		"one row twice":     {row(1, response.Accepted), row(1, response.Rejected)},
	} {
		if told(response.Record{Rows: rows}, nil) == "" {
			t.Errorf("%s was not noticed", what)
		}
	}
	for _, err := range []error{fault.New(fault.IO, "x"), fault.New(fault.Config, "\xff")} {
		if told(response.Record{}, err) == "" {
			t.Errorf("the refusal %q was not noticed", err)
		}
	}
	if wrong := told(response.Record{Rows: []response.Row{row(1, response.Errored)}}, nil); wrong != "" {
		t.Errorf("a sound record was called wrong: %s", wrong)
	}
}
