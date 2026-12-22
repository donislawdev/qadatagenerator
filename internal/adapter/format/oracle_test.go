package format_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// sqlplusReads is the longest line SQL*Plus 21 was seen to read, in bytes. It
// lost one of 4000, and the row in it with it.
const sqlplusReads = 3000

// longestLine is the length of the longest line of a text, in bytes.
func longestLine(text string) int {
	longest := 0
	for line := range strings.SplitSeq(text, "\n") {
		longest = max(longest, len(line))
	}
	return longest
}

// oracleRead reads the text a literal of the Oracle form stands for, the way
// the database does: pieces joined by two bars, each in quotes, and inside
// UNISTR a backslash with four hexadecimal digits for each UTF-16 unit.
func oracleRead(t *testing.T, literal string) string {
	t.Helper()
	var units []uint16
	for piece := range strings.SplitSeq(literal, " ||\n  ") {
		if inner, long := strings.CutPrefix(piece, "TO_CLOB("); long {
			piece = strings.TrimSuffix(inner, ")")
		}
		inner, numbered := strings.CutPrefix(piece, "UNISTR(")
		if numbered {
			inner = strings.TrimSuffix(inner, ")")
		}
		if len(inner) < 2 || inner[0] != '\'' || inner[len(inner)-1] != '\'' {
			t.Fatalf("a piece is not in quotes: %.80s", piece)
		}
		inner = strings.ReplaceAll(inner[1:len(inner)-1], "''", "'")
		for at := 0; at < len(inner); at++ {
			switch {
			case !numbered || inner[at] != '\\':
				units = append(units, uint16(inner[at]))
			case inner[at+1] == '\\':
				units = append(units, '\\')
				at++
			default:
				unit, err := strconv.ParseUint(inner[at+1:at+5], 16, 16)
				if err != nil {
					t.Fatalf("UNISTR holds something else than a number: %v", err)
				}
				units = append(units, uint16(unit))
				at += 4
			}
		}
	}
	return string(utf16.Decode(units))
}

// valueIn is the literal of the one row of the one column a file holds.
func valueIn(t *testing.T, file string) string {
	t.Helper()
	_, rest, found := strings.Cut(file, `INSERT INTO "T" ("V") VALUES (`)
	literal, _, closed := strings.Cut(rest, ");\nCOMMIT") // punctuation: test data
	if !found || !closed {
		t.Fatalf("the file holds no row of the table:\n%.200s", file)
	}
	return strings.TrimPrefix(literal, "\n  ")
}

// A value of any length reaches Oracle whole, in lines SQL*Plus reads.
//
// SQL*Plus ignores a line that is too long, and the row in it with it, and the
// database refuses ordinary text joined to more than 4000 bytes, so a long
// value is joined from pieces on lines of their own and the first one is made
// long text. No piece ends inside a character of two UTF-16 units.
func TestALongValueReachesOracleWholeInLinesSQLPlusReads(t *testing.T) {
	for name, value := range map[string]string{
		"plain":              strings.Repeat("abcdefghi ", 1000),
		"quotes":             strings.Repeat("'", 3000),
		"backslashes":        strings.Repeat(`\ż`, 1500),
		"Polish letters":     strings.Repeat("ż", 5000),
		"emoji":              "a" + strings.Repeat("😀", 1500),
		"one letter in many": strings.Repeat("a", 4000) + "ż" + strings.Repeat("b", 4000),
		"short of the limit": strings.Repeat("a", 2000),
		"one line":           strings.Repeat("a", 1800),
	} {
		file := writtenBy(t, sqlRecipe("oracle", false, entityT), oneColumn(value)).written["dataset.sql"].String()
		literal := valueIn(t, file)
		if got := oracleRead(t, literal); got != value {
			t.Errorf("%s: %d characters read back as %d other ones", name, len(value), len(got))
		}
		if longest := longestLine(file); longest > sqlplusReads {
			t.Errorf("%s: a line of the file is %d bytes long, want %d at most", name, longest, sqlplusReads)
		}
		units := len(utf16.Encode([]rune(value)))
		if long := strings.HasPrefix(literal, "TO_CLOB("); long != (units > 2000) {
			t.Errorf("%s: %d units, made long text: %v", name, units, long)
		}
	}
}

// A statement of many columns or of a long list is broken between two of them
// for Oracle, and stands on one line for a database whose client reads any.
func TestAStatementOfManyItemsIsBrokenForOracleOnly(t *testing.T) {
	entity := recipe.Entity{Name: "t", Count: 1, HasCount: true}
	one := table{planned: dataset.Table{Entity: "t", Rows: 1}, records: []dataset.Record{{Parent: dataset.NoParent}}}
	for index := range 120 {
		name := "column_of_a_long_name_" + strconv.Itoa(index)
		field := recipe.Field{Name: name, Generator: values.City}
		if index == 0 {
			for value := range 400 {
				field.Values = append(field.Values, "value "+strconv.Itoa(value))
			}
			field.Generator = ""
		}
		entity.Fields = append(entity.Fields, field)
		one.planned.Columns = append(one.planned.Columns, name)
		one.records[0].Values = append(one.records[0].Values, strings.Repeat("v", 40))
	}
	for dialect, broken := range map[string]bool{"oracle": true, "postgresql": false} {
		rec := sqlRecipe(dialect, false, entity)
		rec.Output.CreateTables = true
		file := writtenBy(t, rec, one).written["dataset.sql"].String()
		if longest := longestLine(file); (longest <= sqlplusReads) != broken {
			t.Errorf("%s: the longest line is %d bytes long", dialect, longest)
		}
		// Joined back, the lines are the statement on one line.
		if joined := strings.ReplaceAll(file, ",\n  ", ", "); strings.Count(joined, "'"+strings.Repeat("v", 40)+"'") != 120 ||
			strings.Count(joined, "'value ") != 400 {
			t.Errorf("%s: the broken statements lost a value", dialect)
		}
	}
}

// A name a recipe writes in small letters stands for the name Oracle keeps for
// it, in capitals, and any other name is written exactly as it is.
func TestANameIsWrittenTheWayOracleKeepsIt(t *testing.T) {
	for name, want := range map[string]string{
		"customer": "CUSTOMER", "first_name": "FIRST_NAME", "order": "ORDER", "line2": "LINE2", "a$b#": "A$B#",
		"zamówienie": "ZAMÓWIENIE", "CUSTOMER": "CUSTOMER", "firstName": "firstName", "Customer": "Customer",
		"first name": "first name", "2nd": "2nd", "_id": "_id", "it's": "it's", "rowid": "rowid", "名前": "名前",
	} {
		entity := recipe.Entity{Name: name, Count: 1, HasCount: true, Fields: []recipe.Field{{Name: name}}}
		one := table{planned: dataset.Table{Entity: name, Columns: []string{name}, Rows: 1},
			records: []dataset.Record{{Values: []string{"x"}, Parent: dataset.NoParent}}}
		file := writtenBy(t, sqlRecipe("oracle", false, entity), one).written["dataset.sql"].String()
		if statement := `INSERT INTO "` + want + `" ("` + want + `") VALUES ('x')`; !strings.Contains(file, statement) {
			t.Errorf("%s is not written as %s:\n%s", name, want, file)
		}
	}
}

// A list on a check holds up to 1000 values, the most Oracle 21 takes in one,
// and leaves out an empty text. Oracle reads that as NULL, and a list with NULL
// on it lets every value through.
func TestAListForOracleIsSplitAndLeavesOutTheEmptyText(t *testing.T) {
	for _, one := range []struct {
		values []string
		lists  int
	}{
		{[]string{"", "free"}, 1},
		{[]string{""}, 0},
		{slices.Repeat([]string{"v"}, 1000), 1},
		{slices.Repeat([]string{"v"}, 2001), 3},
	} {
		rec := sqlRecipe("oracle", false, recipe.Entity{Name: "t", Count: 1, HasCount: true,
			Fields: []recipe.Field{{Name: "v", Values: one.values}}})
		rec.Output.CreateTables = true
		file := writtenBy(t, rec, table{planned: dataset.Table{Entity: "t", Columns: []string{"v"}}}).
			written["dataset.sql"].String()
		if lists := strings.Count(file, `"V" IN (`); lists != one.lists {
			t.Errorf("%d values stand in %d lists, want %d", len(one.values), lists, one.lists)
		}
		if one.lists > 1 != strings.Contains(file, `CHECK (("V" IN (`) || strings.Count(file, " OR\n") != max(one.lists-1, 0) {
			t.Errorf("%d values are not joined into one check:\n%.400s", len(one.values), file)
		}
		if strings.Contains(file, "''") || strings.Contains(file, "IN ()") || strings.Contains(file, "CHECK ()") {
			t.Errorf("%d values: the check holds an empty text or nothing:\n%.400s", len(one.values), file)
		}
	}
}

// A check of a list compares a number with numbers and a date with dates,
// because text there would be read by the settings of the database.
func TestACheckForOracleNamesTheTypeOfWhatItLists(t *testing.T) {
	rec := sqlRecipe("oracle", false, recipe.Entity{Name: "t", Count: 1, HasCount: true, Fields: []recipe.Field{
		{Name: "score", Type: values.TypeInteger, Values: []string{"1", "20"}},
		{Name: "rate", Type: values.TypeDecimal, Values: []string{"1.5", "-2.25"}},
		{Name: "joined", Type: values.TypeDate, Values: []string{"2020-01-01"}},
		{Name: "plan", Values: []string{"free", "Łódź"}},
	}})
	rec.Output.CreateTables = true
	file := writtenBy(t, rec, table{planned: dataset.Table{Entity: "t",
		Columns: rec.Entities[0].FieldNames()}}).written["dataset.sql"].String()
	for _, check := range []string{`"SCORE" IN (1, 20)`, `"RATE" IN (1.5, -2.25)`,
		`"JOINED" IN (DATE '2020-01-01')`, `"PLAN" IN ('free', UNISTR('\0141\00F3d\017A'))`} {
		if !strings.Contains(file, "CHECK ("+check+")") {
			t.Errorf("no check says %s in:\n%s", check, file)
		}
	}
}
