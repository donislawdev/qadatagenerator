package response_test

import (
	"reflect"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// TestStatusesAreReadAsTheyAreWritten holds the spelling of --accept and
// --reject, which go into scripts, and the word a refusal names.
func TestStatusesAreReadAsTheyAreWritten(t *testing.T) {
	for _, c := range []struct {
		written, said, wrong string
		spans                []response.StatusSpan
	}{
		{written: "201", said: "201", spans: []response.StatusSpan{{From: 201, To: 201}}},
		{written: "2xx", said: "200 to 299", spans: []response.StatusSpan{{From: 200, To: 299}}},
		{written: "400, 4xx ,422", said: "400, 400 to 499 and 422",
			spans: []response.StatusSpan{{From: 400, To: 400}, {From: 400, To: 499}, {From: 422, To: 422}}},
		{written: "100,599", said: "100 and 599", spans: []response.StatusSpan{{From: 100, To: 100}, {From: 599, To: 599}}},
		{written: ""}, {written: "400,"}, {written: ",400"},
		{written: "4XX", wrong: "4XX"}, {written: "099", wrong: "099"}, {written: "600", wrong: "600"},
		{written: "2x1", wrong: "2x1"}, {written: "+20", wrong: "+20"}, {written: "4-9", wrong: "4-9"},
		{written: "201,ok,x", wrong: "ok"}, {written: "4000", wrong: "4000"}, {written: "400;422", wrong: "400;422"}, // punctuation: test data
	} {
		read, wrong, ok := response.StatusesOf(c.written)
		if ok != (c.spans != nil) || wrong != c.wrong {
			t.Errorf("%q: read %v, stopped at %q, want %q", c.written, ok, wrong, c.wrong)
			continue
		}
		if ok && (!reflect.DeepEqual(read.Spans(), c.spans) || read.Said() != c.said || read.String() != c.written) {
			t.Errorf("%q was read as %v, said %q, written %q", c.written, read.Spans(), read.Said(), read)
		}
	}
}

func reading(t *testing.T, accept, reject string) response.Reading {
	t.Helper()
	taken, _, ok := response.StatusesOf(accept)
	refused, _, also := response.StatusesOf(reject)
	if !ok || !also {
		t.Fatalf("%q or %q cannot be read", accept, reject)
	}
	return response.Reading{Accept: taken, Reject: refused}
}

// TestAStatusMeansOneThing holds that a status in both lists is found, because
// an answer with it would agree with any manifest.
func TestAStatusMeansOneThing(t *testing.T) {
	for _, c := range []struct {
		accept, reject string
		both           int
	}{
		{"2xx", "400,413,415,422", 0}, {"2xx", "201", 201}, {"200,404", "4xx", 404},
		{"4xx", "4xx", 400}, {"200", "201", 0}, {"409,422", "400,422", 422},
	} {
		if both := reading(t, c.accept, c.reject).Both(); both != c.both {
			t.Errorf("%s beside %s share %d, want %d", c.accept, c.reject, both, c.both)
		}
	}
	if both := response.UsualReading().Both(); both != 0 {
		t.Errorf("the usual reading holds %d on both sides", both)
	}
}

func TestAVerdictComesFromTheStatusesGiven(t *testing.T) {
	theirs := reading(t, "200,302", "4xx")
	for status, want := range map[int]response.Verdict{
		200: response.Accepted, 302: response.Accepted, 201: response.Errored,
		404: response.Rejected, 499: response.Rejected, 500: response.Errored,
	} {
		if got := theirs.VerdictOf(status); got != want {
			t.Errorf("%d is %s, want %s", status, got, want)
		}
	}
}

// TestOneRequestGetsOneAnswer holds the check of rows sent together. The
// original of a damaged row was sent apart from it, so the two may differ.
func TestOneRequestGetsOneAnswer(t *testing.T) {
	row := func(number int, request string, verdict response.Verdict) response.Row {
		return response.Row{Number: number, Request: request, Verdict: verdict}
	}
	sound := response.Record{SpecVersion: "0.3", HasRows: true,
		Rows: []response.Row{row(1, "a", response.Rejected), row(2, "a", response.Rejected),
			row(3, "b", response.Accepted), row(4, "", response.Accepted), row(5, "", response.Rejected)},
		Originals: []response.Row{row(1, "a", response.Accepted)}}
	if problems := sound.Problems(); len(problems) != 0 {
		t.Errorf("a sound record has %q", problems)
	}
	split := sound
	split.Rows = append(split.Rows, row(6, "a", response.Accepted))
	if problems := split.Problems(); len(problems) != 1 ||
		problems[0] != "row 6 has another verdict than a row sent in the same request, and one request gets one answer" {
		t.Errorf("two answers to one request gave %q", problems)
	}
	twice := sound
	twice.Originals = append(twice.Originals, row(1, "c", response.Accepted))
	if problems := twice.Problems(); len(problems) != 1 || !contains(problems, "row 1 sent as original is answered twice") {
		t.Errorf("an original answered twice gave %q", problems)
	}
}

// FuzzStatusesAreReadOrRefused holds that every text is read or refused, and
// that what is read says what it holds.
func FuzzStatusesAreReadOrRefused(f *testing.F) {
	for _, written := range []string{"2xx", "400,413,415,422", "", ",", "xxx", " 201 ", "\u0662xx"} {
		f.Add(written)
	}
	f.Fuzz(func(t *testing.T, written string) {
		read, _, ok := response.StatusesOf(written)
		if !ok {
			return
		}
		for _, span := range read.Spans() {
			if span.From < 100 || span.To > 599 || span.From > span.To || !read.Holds(span.From) || !read.Holds(span.To) {
				t.Fatalf("%q was read as %v", written, read.Spans())
			}
		}
		if len(read.Spans()) == 0 || read.Said() == "" {
			t.Fatalf("%q was read as nothing", written)
		}
	})
}
