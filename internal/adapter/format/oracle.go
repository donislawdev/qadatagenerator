package format

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
)

// oracle is the dialect of Oracle Database.
//
// # What sets it apart
//
// It keeps an empty text as no value at all, reads dates and numbers by the
// country of the session, keeps a name in capitals unless it was quoted, and is
// usually loaded with SQL*Plus, which reads lines of a limited length, replaces
// an ampersand and what follows it, and reads the file in the character set of
// NLS_LANG rather than in one the file could name.
func oracle() dialect {
	return dialect{
		name: dataset.DialectOracle,
		opening: []string{
			// Every value is text, and the session turns it into a date or a
			// number by the habits of its country: a German one refuses both a
			// decimal point and a date starting with its year (measured).
			"ALTER SESSION SET NLS_DATE_FORMAT = 'YYYY-MM-DD'" + statementEnd,
			"ALTER SESSION SET NLS_TIMESTAMP_FORMAT = 'YYYY-MM-DD HH24:MI:SS.FF'" + statementEnd,
			"ALTER SESSION SET NLS_NUMERIC_CHARACTERS = '.,'" + statementEnd,
		},
		// Nothing is kept until a session says so, and the other databases keep
		// each row as it is loaded.
		closing:  []string{"COMMIT" + statementEnd},
		quote:    func(name string) string { return `"` + oracleKept(name) + `"` },
		literal:  oracleLiteral,
		nameFits: oracleNameFits,
		kept:     oracleKept,
		sameName: func(kept string) (string, string) {
			return "are both " + kept + " in Oracle, which keeps a name written without quotes in capitals",
				"rename one of them"
		},
		width: oracleLine,
		table: tableRules{typeOf: oracleType, refuses: oracleRefuses, listed: oracleListed,
			longestList: oracleList, emptyIsNull: true},
	}
}

const (
	// oracleLine is where this form breaks a line for Oracle, in bytes. SQL*Plus
	// 21 reads a line of 3000 and loses one of 4000, and SQL*Plus 26 loses one
	// of 4999 (measured). The rest is room for older releases.
	oracleLine = 2000
	// oraclePiece is how much of a line one literal takes at most, in bytes as
	// written.
	oraclePiece = 1800
	// oracleJoined is how many UTF-16 units literals joined together hold
	// before the database refuses to join them, unless the first is made long.
	oracleJoined = 2000
	// oracleVarchar is the longest varchar2 a database of the default settings
	// declares, in characters and in bytes alike.
	oracleVarchar = 4000
	// oracleName is the longest name, in bytes.
	oracleName = 128
	// oracleNumber is how many digits a number holds.
	oracleNumber = 38
	// oracleKey is how many bytes the columns of one key hold together.
	oracleKey = 6398
	// oracleList is how many values one list holds in Oracle 21, where one more
	// is an error. Oracle 26 takes tens of thousands.
	oracleList = 1000
	// oracleLongText is the type of text too long for a varchar2.
	oracleLongText = "clob"
)

// oracleKept is the name Oracle keeps for the one a recipe gives.
//
// Oracle turns a name written without quotes into capitals, which is how nearly
// every table there is named, and a quoted name has to match it letter for
// letter. So a name a recipe writes in small letters, one Oracle would take
// without quotes, stands for the name in capitals, and "customer" finds the
// table somebody created as customer. A name with a capital letter in it, a
// space or anything else that needs quotes is kept exactly as it is.
//
// The capitals are written and quoted rather than left to the database, so that
// a reserved word such as order needs no list of them here.
func oracleKept(name string) string {
	for at, symbol := range name {
		switch {
		case unicode.IsUpper(symbol) || unicode.IsTitle(symbol):
			return name
		case unicode.IsLetter(symbol):
		case at == 0 || (symbol < '0' || symbol > '9') && !strings.ContainsRune("_$#", symbol):
			return name
		}
	}
	capitals := strings.ToUpper(name)
	if capitals == oracleRowID {
		return name
	}
	return capitals
}

// oracleRowID is the one name no column may have in capitals, quoted or not.
const oracleRowID = "ROWID"

// oracleNameFits says what Oracle refuses in a name, or what SQL*Plus would
// change in it.
func oracleNameFits(name string) string {
	kept := oracleKept(name)
	switch {
	case strings.Contains(name, `"`):
		return "Oracle takes no double quote inside a name"
	case strings.Contains(name, "&"):
		return "SQL*Plus reads & as the start of a variable of its own and would change the name " +
			"before Oracle saw it"
	case kept == oracleRowID:
		return "Oracle keeps ROWID for itself and refuses a column of that name"
	case len(kept) > oracleName:
		return "Oracle takes names of up to " + strconv.Itoa(oracleName) + " bytes and this one has " +
			strconv.Itoa(len(kept))
	}
	return ""
}

// oracleLiteral writes a value as Oracle reads it.
//
// Printable ASCII is written plain. Anything else goes through UNISTR, which
// names each character by its number, because the file has no way to say it is
// UTF-8: SQL*Plus takes the character set from NLS_LANG, and when that names a
// Windows code page each Polish letter arrives as two others without a word
// (measured). An ampersand goes the same way, because SQL*Plus would ask for a
// value to put in its place.
//
// A value too long for one line is joined from pieces, each on a line of its
// own. Joined pieces are ordinary text and may not be longer than ordinary text
// can be, so the first of many is made long text.
func oracleLiteral(value string) string {
	value = valid(value)
	pieces := oraclePieces(value)
	if len(pieces) > 1 && utf16Units(value) > oracleJoined {
		pieces[0] = "TO_CLOB(" + pieces[0] + ")"
	}
	return strings.Join(pieces, " ||\n  ")
}

// oraclePieces are the literals a value is written as, one unless it is long.
func oraclePieces(value string) []string {
	var pieces []string
	start, taken := 0, 0
	for at, symbol := range value {
		cost := 1
		switch {
		case oracleEscaped(symbol):
			cost = 6 * utf16.RuneLen(symbol)
		case symbol == '\'' || symbol == '\\':
			cost = 2
		}
		if taken+cost > oraclePiece {
			pieces = append(pieces, oraclePieceOf(value[start:at]))
			start, taken = at, 0
		}
		taken += cost
	}
	return append(pieces, oraclePieceOf(value[start:]))
}

// oracleEscaped reports whether a character is written by its number.
func oracleEscaped(symbol rune) bool { return symbol < ' ' || symbol > '~' || symbol == '&' }

// oraclePieceOf writes a part of a value as one literal.
func oraclePieceOf(part string) string {
	quoted := strings.ReplaceAll(part, "'", "''")
	if !strings.ContainsFunc(part, oracleEscaped) {
		return "'" + quoted + "'"
	}
	var built strings.Builder
	built.WriteString("UNISTR('")
	for _, symbol := range quoted {
		switch {
		case symbol == '\\':
			built.WriteString(`\\`)
		case oracleEscaped(symbol):
			for _, unit := range utf16.AppendRune(nil, symbol) {
				fmt.Fprintf(&built, `\%04X`, unit)
			}
		default:
			built.WriteRune(symbol)
		}
	}
	built.WriteString("')")
	return built.String()
}

// utf16Units is how many UTF-16 units a value takes.
func utf16Units(value string) int {
	units := 0
	for _, symbol := range value {
		units += utf16.RuneLen(symbol)
	}
	return units
}

// oracleLength is the length of a varchar2 column in characters, and whether
// the column is one rather than long text.
//
// Long text cannot be compared, sorted or indexed there, so a column is long
// text only when the recipe allows more than varchar2 holds and does not list
// its values.
func oracleLength(c sqlColumn) (int, bool) {
	switch {
	case c.shape.Kind == generate.ShapeBoolean:
		return len("false"), true
	case c.limited && c.length <= oracleVarchar:
		return max(c.length, 1), true
	case c.shape.Kind == generate.ShapeUUID && !c.limited:
		return uuidWidth, true
	case c.limited && len(c.values) == 0:
		return 0, false
	case !c.limited && c.key:
		return keyWidth, true
	}
	return oracleVarchar, true
}

func oracleType(c sqlColumn) string {
	switch c.shape.Kind {
	case generate.ShapeInteger:
		return wholeType(c.shape.Digits, "number(10)", "number(19)", "number")
	case generate.ShapeDecimal:
		return decimalType("number", c.shape)
	case generate.ShapeDate:
		return "date"
	case generate.ShapeDateTime:
		if oracleTimed(c) {
			return secondsType("timestamp", c.shape)
		}
	// Oracle has no type for a time of day alone, and reads a time with its
	// offset by a setting this file leaves to the session. A boolean is the
	// word it is, because a table with a type for one is not a table for every
	// version this file is written for.
	case generate.ShapeText, generate.ShapeBoolean, generate.ShapeTime, generate.ShapeInstant, generate.ShapeUUID:
	}
	if length, short := oracleLength(c); short {
		// Without char the length would be in bytes, and a Polish name of the
		// longest length would not fit.
		return "varchar2(" + strconv.Itoa(length) + " char)"
	}
	return oracleLongText
}

// oracleTimed reports whether a column of days with their times is a timestamp.
//
// The file tells the session one way of writing them, with a space, so a column
// written with a T is text.
func oracleTimed(c sqlColumn) bool {
	return c.shape.Kind == generate.ShapeDateTime && !c.shape.Lettered
}

// oracleListed writes a value of a CHECK list by the type of its column.
//
// A check may not lean on the settings of a session, so a date says how it is
// written and a number stands as the number it is.
func oracleListed(c sqlColumn, value string) string {
	switch c.shape.Kind {
	case generate.ShapeDate:
		return "DATE " + oracleLiteral(value)
	case generate.ShapeInteger, generate.ShapeDecimal:
		if plainNumber(value) {
			return value
		}
	// A list of times is a list of text, because a recipe that writes its own
	// names no format for them.
	case generate.ShapeText, generate.ShapeBoolean, generate.ShapeTime, generate.ShapeDateTime,
		generate.ShapeInstant, generate.ShapeUUID:
	}
	return oracleLiteral(value)
}

// oracleKeyBytes is how much of a key a column takes at most: its longest
// value and the bytes that hold how long it is.
func oracleKeyBytes(c sqlColumn) int {
	switch c.shape.Kind {
	case generate.ShapeInteger, generate.ShapeDecimal:
		return 22 + 1
	case generate.ShapeDate:
		return 7 + 1
	case generate.ShapeDateTime:
		if oracleTimed(c) {
			return 11 + 1
		}
	case generate.ShapeText, generate.ShapeBoolean, generate.ShapeTime, generate.ShapeInstant, generate.ShapeUUID:
	}
	length, _ := oracleLength(c)
	return min(4*length, oracleVarchar) + 3
}

// oracleRefuses says what Oracle would not create. A key is held to what
// Oracle 21 takes, because 26 takes a longer one (measured).
func oracleRefuses(t sqlTableShape) (string, string) {
	if what, instead := numbersFit(t, oracleNumber, "Oracle"); what != "" {
		return what, instead
	}
	shorter := "lower its max_length, or leave create_tables out and create the table yourself"
	inPrimary := map[string]bool{}
	for _, name := range t.primary {
		inPrimary[name] = true
	}
	primary := 0
	for _, column := range t.columns {
		if column.key && oracleType(column) == oracleLongText {
			return "the column " + column.name + " is in a key and may be " + strconv.Itoa(column.length) +
				" characters long, and Oracle indexes no text longer than " + strconv.Itoa(oracleVarchar), shorter
		}
		if inPrimary[column.name] {
			primary += oracleKeyBytes(column)
		}
		for _, value := range column.values {
			if units := utf16Units(value); units > oracleJoined {
				return "the column " + column.name + " lists a value of " + strconv.Itoa(units) +
						" characters, and a check for Oracle takes text of up to " + strconv.Itoa(oracleJoined),
					"shorten the value, or leave create_tables out and create the table yourself"
			}
		}
	}
	if primary > oracleKey {
		return "the primary key may take " + strconv.Itoa(primary) + " bytes in Oracle, which indexes at most " +
				strconv.Itoa(oracleKey) + ", 4 bytes for each character of a text column",
			"lower max_length of its text fields, or leave create_tables out and create the table yourself"
	}
	return "", ""
}
