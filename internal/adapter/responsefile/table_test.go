package responsefile_test

import (
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/responsefile"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Every table here is one somebody would really have, and says the same thing:
// row 1 was taken with 201 and row 2 refused with 422.
func TestATableOfResultsIsReadHoweverItWasWritten(t *testing.T) {
	for what, content := range map[string]string{
		"as a loop in a shell writes it": "row,status\n1,201\n2,422\n",
		"without a line end at the end":  "row,status\n1,201\n2,422",
		"saved on Windows":               "\xef\xbb\xbfrow,status\r\n1,201\r\n2,422\r\n",
		"by a Polish spreadsheet":        "row;status\n1;201\n2;422\n", // punctuation: test data
		"with tabs":                      "row\tstatus\n1\t201\n2\t422\n",
		"with quotes and capitals":       "\"Row\",\"Status\"\n\"1\",\"201\"\n\"2\",\"422\"\n",
		"with spaces":                    " row , status \n 1 , 201 \n 2 , 422 \n",
		"the other way round":            "status,row\n201,1\n422,2\n",
		"with an empty line in it":       "row,status\n1,201\n\n2,422\n",
	} {
		record, err := responsefile.Load(written(t, content))
		if err != nil {
			t.Errorf("a table written %s was refused: %v", what, err)
			continue
		}
		want := []response.Row{{Number: 1, Verdict: response.Accepted, Code: "201"},
			{Number: 2, Verdict: response.Rejected, Code: "422"}}
		if !reflect.DeepEqual(record.Rows, want) || len(record.Unread) != 0 {
			t.Errorf("a table written %s came back as %+v", what, record)
		}
	}
}

// 🔴 What a status says about the record. An answer about the request and not
// about the data is neither a rejection nor silence, which is the difference
// between a report about validation and one about an expired token (B-496).
func TestAStatusIsReadAsWhatItSaysAboutTheRecord(t *testing.T) {
	for status, want := range map[string]response.Row{
		"200": {Verdict: response.Accepted, Code: "200"}, "204": {Verdict: response.Accepted, Code: "204"},
		"400": {Verdict: response.Rejected, Code: "400"}, "413": {Verdict: response.Rejected, Code: "413"},
		"415": {Verdict: response.Rejected, Code: "415"}, "422": {Verdict: response.Rejected, Code: "422"},
		"302": {Verdict: response.Errored, Code: "302"}, "401": {Verdict: response.Errored, Code: "401"},
		"404": {Verdict: response.Errored, Code: "404"}, "409": {Verdict: response.Errored, Code: "409"},
		"500": {Verdict: response.Errored, Code: "500"},
		// curl writes 000 and k6 writes 0 for a request nothing answered.
		"000": {Verdict: response.Errored, Code: "000"}, "0": {Verdict: response.Errored, Code: "000"},
		"": {Verdict: response.Errored, Code: "000"},
	} {
		want.Number = 1
		record, err := responsefile.Load(written(t, "row,status\n1,"+status+"\n"))
		if err != nil || len(record.Rows) != 1 || !reflect.DeepEqual(record.Rows[0], want) {
			t.Errorf("the status %q came back as %+v, %v, want %+v", status, record.Rows, err, want)
		}
	}
}

// The columns beside the status, and a verdict written out winning over it.
func TestTheOtherColumnsOfATableAreRead(t *testing.T) {
	record, err := responsefile.Load(written(t, "row,entity,status,verdict,code,message,pesel, email\n"+
		"1,customer,200,rejected,ERR_PESEL,\"wrong, by one\",44051401358,a@example.com\n"+
		"2, customer , 200 ,,,,,\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []response.Row{
		{Entity: "customer", Number: 1, Verdict: response.Rejected, Code: "ERR_PESEL", Message: "wrong, by one"},
		{Entity: "customer", Number: 2, Verdict: response.Accepted, Code: "200"},
	}
	if !reflect.DeepEqual(record.Rows, want) {
		t.Errorf("came back as %+v", record.Rows)
	}
	if !reflect.DeepEqual(record.Unread, []string{"pesel", "email"}) {
		t.Errorf("the columns nobody reads came back as %q", record.Unread)
	}
}

// A header alone is an application that reacted to nothing, as an empty list is
// in JSON.
func TestATableOfNoRowsIsAnAnswer(t *testing.T) {
	record, err := responsefile.Load(written(t, "row,status\n"))
	if err != nil || !record.HasRows || len(record.Rows) != 0 {
		t.Errorf("a header alone came back as %+v, %v", record, err)
	}
}

// Everything a table cannot be is refused with the line it is on or the column
// that is missing, and with what to do.
func TestATableThatCannotBeReadIsRefusedWithAReason(t *testing.T) {
	for _, given := range []struct {
		what    string
		content string
		says    string
	}{
		{"an empty file", "", "is empty"},
		{"a file of spaces", " \n\n", "is empty"},
		{"a dataset instead of results", "pesel,email\n44051401359,a@example.com\n", "names no column called row"},
		{"no header", "1,201\n2,422\n", "names no column called row"},
		{"no status", "row,time\n1,20\n", "none called status or verdict"},
		{"two columns of one name", "row,status,Status\n1,201,422\n", "two columns called status"},
		{"a row that is not a number", "row,status\nfirst,201\n", "line 2 does not have a whole number in the column row"},
		{"a row counted from nought", "row,status\n0,201\n", "count from one"},
		{"a row answered twice", "row,status\n1,201\n1,422\n", "answered twice"},
		{"a status that is not one", "row,status\n1,OK\n2,99\n3,1000\n", "lines 2, 3 and 4 have something other than an HTTP status"},
		{"a verdict nobody knows", "row,verdict\n1,maybe\n", `the verdict "maybe"`},
		{"an empty verdict", "row,verdict\n1,\n", "line 2 has nothing in the column verdict"},
		{"a line cut short", "row,status\n1\n", "a different number of fields"},
		{"a quote left open", "row,status\n1,\"201\n", "a quoted field that does not end"},
		{"saved as UTF-16", "\xff\xfer\x00o\x00w\x00", "UTF-16 little endian"},
	} {
		_, err := responsefile.Load(written(t, given.content))
		if err == nil {
			t.Errorf("%s was read", given.what)
			continue
		}
		if !strings.Contains(err.Error(), given.says) || fault.KindOf(err) != fault.Config {
			t.Errorf("%s was refused as %v with %q, which should say %q", given.what, fault.KindOf(err), err, given.says)
		}
	}
}

// The problem that repeats on every line is said once with a few of them.
func TestTheSameProblemOnEveryLineIsSaidOnce(t *testing.T) {
	var table strings.Builder
	table.WriteString("row,status\n")
	for row := 1; row <= 1000; row++ {
		table.WriteString(strconv.Itoa(row) + ",created\n")
	}
	_, err := responsefile.Load(written(t, table.String()))
	if err == nil || !strings.Contains(err.Error(), "lines 2, 3, 4 and 997 more have something other") || len(err.Error()) > 1000 {
		t.Errorf("a thousand lines wrong the same way were refused with %v", err)
	}
	// Each row wrong in a way of its own is not a sentence each either.
	table.Reset()
	table.WriteString("row,verdict\n")
	for row := 1; row <= 1000; row++ {
		table.WriteString(strconv.Itoa(row) + ",v" + strconv.Itoa(row) + "\n")
	}
	_, err = responsefile.Load(written(t, table.String()))
	if err == nil || !strings.Contains(err.Error(), "980 more of the same kind") || len(err.Error()) > 5000 {
		t.Errorf("a thousand different verdicts were refused with %d bytes", len(err.Error()))
	}
}

// A short row costs many times its length in memory, so a table is bounded by
// its rows as well as by its size.
func TestATableOfMoreRowsThanThisBuildHoldsIsRefused(t *testing.T) {
	table := "row,status\n" + strings.Repeat("1,201\n", responsefile.MaxRows+1)
	_, err := responsefile.Load(written(t, table))
	if err == nil || fault.KindOf(err) != fault.Data || !strings.Contains(err.Error(), "more than 1000000 rows") {
		t.Errorf("a table past the limit came back as %v", err)
	}
}
