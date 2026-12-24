package jsontext_test

import (
	"encoding/json"
	"testing"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
)

// A value goes without quotes only when its column holds that kind and the
// value is one. Everything else is text, whatever it looks like.
func TestAValueGoesWithoutQuotesOnlyWhenItIsWhatItsColumnHolds(t *testing.T) {
	const text, number, truth = jsontext.Text, jsontext.Number, jsontext.Boolean
	for _, given := range []struct {
		kind  jsontext.Kind
		value string
		want  string
	}{
		{text, "42", `"42"`},
		{text, "true", `"true"`},
		{text, "null", `"null"`},
		{text, "", `""`},
		{number, "42", "42"},
		{number, "-0.5", "-0.5"},
		{number, "10.50", "10.50"},
		{number, "1e3", "1e3"},
		{number, "007", `"007"`},
		{number, "abc", `"abc"`},
		{number, " 42", `" 42"`},
		{number, "42\n", `"42\n"`},
		{number, "-", `"-"`},
		{number, "NaN", `"NaN"`},
		{number, "", `""`},
		{number, "true", `"true"`},
		{truth, "true", "true"},
		{truth, "false", "false"},
		{truth, "True", `"True"`},
		{truth, "1", `"1"`},
	} {
		if got := given.kind.Write(given.value); got != given.want {
			t.Errorf("%q in a column of kind %d is written %s, want %s", given.value, given.kind, got, given.want)
		}
	}
}

// 🔴 Whatever a value holds, what is written is JSON and a reader gets the value
// back. The reader is the one of the standard library, which shares nothing
// with the writer here.
func FuzzWhatIsWrittenIsReadBack(f *testing.F) {
	for _, value := range []string{"", "Nowak", "\"", "\\", "\x00\x1f\x7f", "\n\r\t", "</script>", "e\xcc\x81",
		"\xff", "\xed\xa0\x80", "42", "-1.5e+9", "true", "{{token}}", "\xe2\x80\xa8"} {
		for kind := range uint8(3) {
			f.Add(value, kind)
		}
	}
	f.Fuzz(func(t *testing.T, value string, kind uint8) {
		column := jsontext.Kind(kind % 3)
		written := column.Write(value)
		if !json.Valid([]byte(written)) {
			t.Fatalf("%q in a column of kind %d is written %s, which is not JSON", value, column, written)
		}
		if column.Bare(value) {
			if written != value {
				t.Fatalf("%q goes without quotes and was written %s", value, written)
			}
			return
		}
		var read string
		if err := json.Unmarshal([]byte(written), &read); err != nil {
			t.Fatalf("%s is not a text: %v", written, err)
		}
		if utf8.ValidString(value) && read != value {
			t.Fatalf("%q came back as %q", value, read)
		}
	})
}
