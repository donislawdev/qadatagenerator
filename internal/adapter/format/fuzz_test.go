package format_test

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// textSeeds are texts that end a value early, start another one or vanish in
// one format or another.
var textSeeds = []string{
	"", "plain", "O'Brien", "''", `a\b`, `a\`, `\'`, `a'\`, "a\nb", "a\r\nb", "\r", "x\x00y", "\x1a",
	"\xff", "\xa5\x8e", "\xed\xa0\x80", "$(SQLCMDSERVER)", "$$(", "&variable", `","`, `"`, `a""b`, "a,b", "=1+1", "GO\n", " || ", "' + '",
	"Zażółć gęślą jaźń", "e\xcc\x81", "\xef\xbb\xbfx", "\xf0\x9f\x98\x80", "NULL", "</script>", "{{x}}",
}

// asText is a value the way every form that holds text holds it: a byte that is
// not UTF-8 becomes the replacement character, one for each such byte.
func asText(value string) string {
	var text strings.Builder
	for _, symbol := range value {
		text.WriteRune(symbol)
	}
	return text.String()
}

// oneValueWith writes one table of one column and one row, and returns the text
// of the file.
func oneValueWith(t *testing.T, rec recipe.Recipe, value string) string {
	t.Helper()
	files := newHeld()
	writer, err := format.For(files, rec, values.New(rec.Locale, rec.Seed), generate.NeverStops{})
	if err != nil {
		t.Fatalf("the writer was refused: %v", err)
	}
	planned := dataset.Table{Entity: "t", Columns: []string{"v"}, Rows: 1}
	steps := []func() error{
		func() error { return writer.Begin(planned) },
		func() error { return writer.Write(dataset.Record{Values: []string{value}, Parent: dataset.NoParent}) },
		func() error { return writer.End(planned) },
		writer.Finish,
	}
	for at, step := range steps {
		if err := step(); err != nil {
			t.Fatalf("step %d of writing %q failed: %v", at, value, err)
		}
	}
	if len(files.written) != 1 {
		t.Fatalf("one table became the files %v", names(files))
	}
	return files.written[names(files)[0]].String()
}

// literalReader reads a text the way a database reads it out of a statement.
//
// It is written from what each database documents about its literals and calls,
// and shares nothing with the writer. What it returns beside the text is what
// is left of the statement, which is how a value that ended early shows itself.
type literalReader struct{ rest string }

func (r *literalReader) take(prefix string) bool {
	rest, found := strings.CutPrefix(r.rest, prefix)
	if found {
		r.rest = rest
	}
	return found
}

// text reads one or more terms joined by the operator of any of the databases.
func (r *literalReader) text() (string, error) {
	var read strings.Builder
	for {
		term, err := r.term()
		if err != nil {
			return "", err
		}
		read.WriteString(term)
		if !r.take(" || ") && !r.take(" + ") && !r.take(" ||\n  ") {
			return read.String(), nil
		}
	}
}

// term reads one literal, one character given by its number, or one of either
// inside a call that only changes its type.
func (r *literalReader) term() (string, error) {
	switch {
	case r.take("TO_CLOB("):
		return r.closedBy(")", r.term)
	case r.take("CAST("):
		return r.closedBy(" AS nvarchar(max))", r.term)
	case r.take("UNISTR("):
		return r.closedBy(")", func() (string, error) { return r.quoted(numbered) })
	case r.take("NCHAR("), r.take("char("):
		return r.character()
	case r.take("E"):
		return r.quoted(escaped)
	}
	r.take("N")
	return r.quoted(nil)
}

// closedBy reads what stands inside a call, and the end of the call after it.
func (r *literalReader) closedBy(closing string, inside func() (string, error)) (string, error) {
	read, err := inside()
	if err == nil && !r.take(closing) {
		err = fmt.Errorf("a call that ends with %q goes on with %.40q", closing, r.rest)
	}
	return read, err
}

// character reads the number of one character and the end of the call around it.
func (r *literalReader) character() (string, error) {
	number, rest, closed := strings.Cut(r.rest, ")")
	code, err := strconv.Atoi(number)
	if !closed || err != nil {
		return "", fmt.Errorf("a character has the number %.40q", number)
	}
	r.rest = rest
	return string(rune(code)), nil
}

// quoted reads one literal in single quotes, where two of them stand for one.
// A backslash is handed to backslash, or stands for itself without one.
func (r *literalReader) quoted(backslash func(string) (string, int, error)) (string, error) {
	if !r.take("'") {
		return "", fmt.Errorf("no literal starts at %.40q", r.rest)
	}
	var units []uint16
	var read strings.Builder
	flush := func() {
		read.WriteString(string(utf16.Decode(units)))
		units = nil
	}
	for r.rest != "" {
		switch {
		case r.take("''"):
			flush()
			read.WriteByte('\'')
		case r.take("'"):
			flush()
			return read.String(), nil
		case r.rest[0] == '\\' && backslash != nil:
			meant, used, err := backslash(r.rest)
			if err != nil {
				return "", err
			}
			// Two halves of one character are two escapes, so they wait for
			// each other.
			if len(meant) == 2 && used == 5 {
				units = append(units, uint16(meant[0])<<8|uint16(meant[1]))
			} else {
				flush()
				read.WriteString(meant)
			}
			r.rest = r.rest[used:]
		default:
			flush()
			read.WriteByte(r.rest[0])
			r.rest = r.rest[1:]
		}
	}
	return "", fmt.Errorf("a literal is never closed")
}

// escaped is the backslash of the escape form of PostgreSQL and of MySQL.
func escaped(text string) (string, int, error) {
	if hexadecimal, found := strings.CutPrefix(text, `\x`); found && len(hexadecimal) >= 2 {
		code, err := strconv.ParseUint(hexadecimal[:2], 16, 8)
		return string(rune(code)), 4, err
	}
	meant := map[string]string{`\\`: `\`, `\n`: "\n", `\r`: "\r", `\0`: "\x00", `\Z`: "\x1a"}
	if len(text) < 2 || meant[text[:2]] == "" {
		return "", 0, fmt.Errorf("an escape nobody documents: %.8q", text)
	}
	return meant[text[:2]], 2, nil
}

// numbered is the backslash inside UNISTR: four hexadecimal digits of one unit
// of UTF-16, handed back as its two bytes, or a second backslash.
func numbered(text string) (string, int, error) {
	if strings.HasPrefix(text, `\\`) {
		return `\`, 2, nil
	}
	if len(text) < 5 {
		return "", 0, fmt.Errorf("a number cut short: %q", text)
	}
	unit, err := strconv.ParseUint(text[1:5], 16, 16)
	return string([]byte{byte(unit >> 8), byte(unit)}), 5, err
}

// readBack is what a database would hold after running a file with one row, or
// why it would not hold it.
func readBack(dialect, file string) (string, error) {
	_, statement, found := strings.Cut(file, " VALUES (")
	if !found {
		return "", fmt.Errorf("no row in:\n%.200s", file)
	}
	reader := literalReader{rest: strings.TrimPrefix(statement, "\n  ")}
	read := reader.text
	if dialect == dataset.DialectMySQL {
		read = func() (string, error) { return reader.quoted(escaped) }
	}
	value, err := read()
	if err != nil {
		return "", err
	}
	after := map[string]string{dataset.DialectSQLServer: "GO\n", dataset.DialectOracle: "COMMIT;\n"}[dialect] // punctuation: test data
	if reader.rest != ");\n"+after {                                                                          // punctuation: test data
		return "", fmt.Errorf("the statement goes on after the value with %.80q", reader.rest)
	}
	return value, nil
}

// 🔴 Whatever a text holds, each database reads back that text, and the
// statement ends where the writer meant it to.
//
// A value that ended its own literal early would run what follows it as a
// statement, in the database of somebody loading test data.
func FuzzADatabaseReadsBackTheTextItWasGiven(f *testing.F) {
	for _, seed := range append(slices.Clone(textSeeds), strings.Repeat("a", 5000), strings.Repeat("ż'\\", 900)) {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		want := asText(value)
		for _, dialect := range dataset.Dialects() {
			file := oneValueWith(t, sqlRecipe(dialect, false, entityT), value)
			got, err := readBack(dialect, file)
			if err != nil || got != want {
				t.Errorf("%s was given %q and reads %q, %v, from\n%s", dialect, value, got, err, file)
			}
			if at := strings.IndexAny(file, "\x00\r\x1a"); at >= 0 {
				t.Errorf("the file for %s carries the byte %q as it is", dialect, file[at])
			}
			if dialect == dataset.DialectSQLServer && strings.Contains(file, "$(") {
				t.Errorf("the file for %s holds a variable for sqlcmd to replace", dialect)
			}
		}
	})
}

// The reader above has to notice a literal that ends early, a text that changed
// and a statement that goes on, or the target proves nothing.
func TestTheReaderOfLiteralsSeesAValueWrittenWrong(t *testing.T) {
	for _, each := range []struct{ why, dialect, file string }{
		{"a quote left single", dataset.DialectSQLite, "INSERT INTO t VALUES ('O'Brien');\n"},                  // punctuation: test data
		{"a second statement", dataset.DialectPostgreSQL, "INSERT INTO t VALUES ('a'); DROP TABLE t; --');\n"}, // punctuation: test data
		{"a backslash left single", dataset.DialectMySQL, `INSERT INTO t VALUES ('a\');` + "\n"},               // punctuation: test data
		{"a batch that never ends", dataset.DialectSQLServer, "INSERT INTO t VALUES (N'a');\n"},                // punctuation: test data
		{"half a number", dataset.DialectOracle, "INSERT INTO t VALUES (UNISTR('\\00'));\nCOMMIT;\n"},          // punctuation: test data
	} {
		if read, err := readBack(each.dialect, each.file); err == nil {
			t.Errorf("%s was read as %q without a word", each.why, read)
		}
	}
	if read, err := readBack(dataset.DialectOracle, `INSERT INTO t VALUES (UNISTR('\D83D\DE00'));`+"\nCOMMIT;\n"); err != nil || // punctuation: test data
		read != "\xf0\x9f\x98\x80" {
		t.Errorf("one character of two units was read as %q, %v", read, err)
	}
}

// Whatever a text holds, a reader of comma separated text and a reader of JSON
// find it whole and find nothing beside it.
//
// The reader of the standard library turns a carriage return before a line feed
// into the line feed alone, inside a quoted field as well, so the two are
// compared with that done to both.
func FuzzATextFileReadsBackTheTextItWasGiven(f *testing.F) {
	for _, seed := range textSeeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, value string) {
		rec := recipe.Recipe{Version: "0.1", Seed: "text", Locale: "en-US", Entities: []recipe.Entity{entityT}}
		for _, delimiter := range []string{",", ";", "\t"} { // punctuation: test data
			rec.Output = recipe.Output{Format: format.NameCSV, Delimiter: delimiter}
			reader := csv.NewReader(strings.NewReader(oneValueWith(t, rec, value)))
			reader.Comma = rune(delimiter[0])
			rows, err := reader.ReadAll()
			if err != nil || len(rows) != 2 || len(rows[1]) != 1 || oneLineEnd(rows[1][0]) != oneLineEnd(value) {
				t.Errorf("%q written with %q between values reads as %q, %v", value, delimiter, rows, err)
			}
		}
		rec.Output = recipe.Output{Format: format.NameJSON}
		text := oneValueWith(t, rec, value)
		var read map[string][]map[string]string
		if err := json.Unmarshal([]byte(text), &read); err != nil || len(read["t"]) != 1 ||
			read["t"][0]["v"] != asText(value) {
			t.Errorf("%q written as JSON reads as %q, %v, from\n%s", value, read, err, text)
		}
	})
}

// oneLineEnd writes every line end of a text as a line feed.
func oneLineEnd(text string) string {
	for strings.Contains(text, "\r\n") {
		text = strings.ReplaceAll(text, "\r\n", "\n")
	}
	return text
}
