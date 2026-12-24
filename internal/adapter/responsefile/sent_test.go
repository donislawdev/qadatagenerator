package responsefile_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/responsefile"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The tests of what a table says about how the rows were sent: which of them
// went in one request, and which were sent once more as they were.

// TestRowsSentTogetherAndOriginalsAreRead holds both columns, and that the JSON
// record says the same with its members.
func TestRowsSentTogetherAndOriginalsAreRead(t *testing.T) {
	want := response.Record{SpecVersion: "0.3", HasRows: true,
		Rows: []response.Row{
			{Entity: "order", Number: 1, Verdict: response.Rejected, Code: "422", Request: "7"},
			{Entity: "line", Number: 1, Verdict: response.Rejected, Code: "422", Request: "7"}},
		Originals: []response.Row{
			{Entity: "order", Number: 1, Verdict: response.Accepted, Code: "201", Request: "8"}}}
	for shape, content := range map[string]string{
		"a table": "request,entity,row,sent,status\n7,order,1,,422\n7,line,1, ,422\n8,order,1,original,201\n",
		"JSON": `{"spec_version":"0.3","rows":[
			{"request":7,"entity":"order","row":1,"verdict":"rejected","code":422},
			{"request":"7","entity":"line","row":1,"sent":"","verdict":"rejected","code":422},
			{"request":"8","entity":"order","row":1,"sent":"original","verdict":"accepted","code":201}]}`,
	} {
		// The table gives statuses and the JSON verdicts.
		want.ByStatus = shape == "a table"
		record, err := load(written(t, content))
		if err != nil || !reflect.DeepEqual(record, want) {
			t.Errorf("%s came back as %+v, %v", shape, record, err)
		}
	}
	if record, err := load(written(t, "row,verdict\n1,accepted\n")); err != nil || record.ByStatus {
		t.Errorf("a table of verdicts came back as read off statuses: %+v, %v", record, err)
	}
	for shape, content := range map[string]string{
		"a table": "row,sent,status\n1,Original,201\n",
		"JSON":    `{"spec_version":"0.3","rows":[{"row":1,"sent":"again","verdict":"accepted"}]}`,
		"a flag":  `{"spec_version":"0.3","rows":[{"row":1,"sent":true,"verdict":"accepted"}]}`,
	} {
		if _, err := load(written(t, content)); err == nil || !strings.Contains(err.Error(), "original") {
			t.Errorf("%s with another word was read or refused without the word it takes: %v", shape, err)
		}
	}
}

// TestTheTableOfJMeterIsReadByTheNamesOfItsRequests uses the header JMeter 5.6.3
// writes. A request carries several rows and gets one answer.
func TestTheTableOfJMeterIsReadByTheNamesOfItsRequests(t *testing.T) {
	const header = "timeStamp,elapsed,label,responseCode,responseMessage,threadName,dataType,success," +
		"failureMessage,bytes,sentBytes,grpThreads,allThreads,URL,Latency,IdleTime,Connect\n"
	const rest = ",Thread Group 1-1,text,true,,100,200,1,1,http://localhost/customers,1,0,1\n"
	record, err := load(written(t, header+
		`1,2,"order row 3, line rows 7-8: line row 8 quantity L2.type.string_in_numeric",422,Unprocessable Entity`+rest+
		`1,2,"order row 3, line rows 7-8 (original)",201,Created`+rest+
		`1,2,order row 4,Non HTTP response code: java.net.ConnectException,Connection refused`+rest))
	if err != nil {
		t.Fatal(err)
	}
	const damaged = "order row 3, line rows 7-8: line row 8 quantity L2.type.string_in_numeric"
	const original = "order row 3, line rows 7-8 (original)"
	refused := func(entity string, number int) response.Row {
		return response.Row{Entity: entity, Number: number, Verdict: response.Rejected, Code: "422",
			Message: "Unprocessable Entity", Request: damaged}
	}
	taken := func(entity string, number int) response.Row {
		return response.Row{Entity: entity, Number: number, Verdict: response.Accepted, Code: "201",
			Message: "Created", Request: original}
	}
	want := response.Record{SpecVersion: record.SpecVersion, HasRows: true, ByStatus: true,
		Rows: []response.Row{refused("order", 3), refused("line", 7), refused("line", 8),
			{Entity: "order", Number: 4, Verdict: response.Errored, Code: response.NoAnswer,
				Message: "Connection refused", Request: "order row 4"}},
		Originals: []response.Row{taken("order", 3), taken("line", 7), taken("line", 8)}}
	if !reflect.DeepEqual(record, want) {
		t.Errorf("came back as\n%+v\nwant\n%+v", record, want)
	}
}

// TestAFileOfResultsNobodyCanCompareIsRefused holds the refusals that come with
// how the requests were sent.
func TestAFileOfResultsNobodyCanCompareIsRefused(t *testing.T) {
	for _, given := range []struct {
		what, content, says string
		kind                fault.Kind
	}{
		{"two runs in one file", "row,status\n1,201\nrow,status\n1,201\n", "header stands again in line 3", fault.Config},
		{"somebody's own requests", "label,responseCode\nHTTP Request,200\n",
			"line 2 is about a request whose name does not say which row it sent", fault.Config},
		{"two answers to one request", "row,request,status\n1,a,201\n2,a,422\n",
			"another verdict than a row sent in the same request", fault.Config},
		{"a name with more rows than are read", "label,responseCode\ncustomer rows 1-999999999,200\n",
			"more than 1000000 rows", fault.Data},
	} {
		_, err := load(written(t, given.content))
		if err == nil || fault.KindOf(err) != given.kind || !strings.Contains(err.Error(), given.says) {
			t.Errorf("%s came back as %v, which should say %q", given.what, err, given.says)
		}
	}
}

// TestTheStatusesGivenDecideTheVerdict holds that the reader asks for them
// rather than knowing its own.
func TestTheStatusesGivenDecideTheVerdict(t *testing.T) {
	accept, _, _ := response.StatusesOf("200")
	reject, _, _ := response.StatusesOf("4xx")
	for shape, content := range map[string]string{
		"a table of ours": "row,status\n1,200\n2,404\n3,201\n",
		"JMeter":          "label,responseCode\nc row 1,200\nc row 2,404\nc row 3,201\n",
	} {
		record, err := responsefile.Load(written(t, content), response.Reading{Accept: accept, Reject: reject})
		if err != nil || len(record.Rows) != 3 {
			t.Fatalf("%s came back as %+v, %v", shape, record, err)
		}
		for at, want := range []response.Verdict{response.Accepted, response.Rejected, response.Errored} {
			if got := record.Rows[at].Verdict; got != want {
				t.Errorf("%s: row %d is %s, want %s", shape, at+1, got, want)
			}
		}
	}
}
