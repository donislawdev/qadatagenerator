package format

import (
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
)

// The limits of MySQL a table is held to, measured in MySQL 26.7 and MariaDB
// 12.3 (DEC-341).
const (
	// mysqlVarchar is the longest varchar of four byte characters.
	mysqlVarchar = 16383
	// mysqlMediumText is how many four byte characters a mediumtext holds.
	mysqlMediumText = 4194303
	// mysqlKey is how many bytes one index holds.
	mysqlKey = 3072
	// mysqlRow is how many bytes a row holds, long text counted by the few
	// bytes that point at it.
	mysqlRow = 65535
	// mysqlName is the longest name, which a constraint the database names
	// itself may not pass either.
	mysqlName = 64
)

func mysqlType(c sqlColumn) string {
	switch c.shape.Kind {
	case generate.ShapeInteger:
		return wholeType(c.shape.Digits, "int", "bigint", "decimal")
	case generate.ShapeDecimal:
		return decimalType("decimal", c.shape)
	case generate.ShapeBoolean:
		return booleanType
	case generate.ShapeDate:
		return "date"
	case generate.ShapeTime:
		return secondsType("time", c.shape)
	case generate.ShapeDateTime:
		return secondsType("datetime", c.shape)
	// No type of MySQL reads the Z of a time in UTC, nor one of MariaDB any
	// offset (measured on 2026-12-23).
	case generate.ShapeText, generate.ShapeInstant, generate.ShapeUUID:
	}
	if length, inline := mysqlLength(c); inline {
		return varchar(strconv.Itoa(length))
	}
	if c.limited && c.length <= mysqlMediumText {
		return "mediumtext"
	}
	// A field without max_length has no limit, and longtext is the one type
	// of MySQL that holds any value a recipe can give.
	return "longtext"
}

// mysqlLength is the length of a varchar column in characters, and whether
// the column is one. A column of long text is not.
func mysqlLength(c sqlColumn) (int, bool) {
	switch {
	case c.shape.Kind == generate.ShapeUUID && c.limited:
		return max(c.length, 1), true
	case c.shape.Kind == generate.ShapeUUID:
		return uuidWidth, true
	case c.limited && c.length <= mysqlVarchar:
		return max(c.length, 1), true
	case !c.limited && c.key:
		return keyWidth, true
	}
	return 0, false
}

// mysqlBytes is what a column takes of a row of MySQL, the way the database
// counts it: four bytes for each character of a varchar and one or two for its
// length, a few for long text, which lives outside the row.
func mysqlBytes(c sqlColumn) int {
	switch c.shape.Kind {
	case generate.ShapeInteger, generate.ShapeDecimal, generate.ShapeBoolean, generate.ShapeDate,
		generate.ShapeTime, generate.ShapeDateTime:
		return mysqlFixedBytes(c)
	case generate.ShapeText, generate.ShapeInstant, generate.ShapeUUID:
	}
	length, inline := mysqlLength(c)
	if !inline {
		return 12
	}
	if 4*length > 255 {
		return 4*length + 2
	}
	return 4*length + 1
}

// mysqlKeyBytes is what a column takes of an index of MySQL.
func mysqlKeyBytes(c sqlColumn) int {
	switch c.shape.Kind {
	case generate.ShapeInteger, generate.ShapeDecimal, generate.ShapeBoolean, generate.ShapeDate,
		generate.ShapeTime, generate.ShapeDateTime:
		return mysqlFixedBytes(c)
	case generate.ShapeText, generate.ShapeInstant, generate.ShapeUUID:
	}
	if length, inline := mysqlLength(c); inline {
		return 4 * length
	}
	return 4 * max(c.length, 1)
}

// mysqlFixedBytes is what a number, a boolean, a date or a time takes: four
// bytes for each nine digits of a decimal and fewer for the rest, on each side
// of the point, and a byte for each two digits of a second.
func mysqlFixedBytes(c sqlColumn) int {
	switch {
	case c.shape.Kind == generate.ShapeBoolean:
		return 1
	case c.shape.Kind == generate.ShapeDate:
		return 3
	case c.shape.Kind == generate.ShapeTime:
		return 3 + (c.shape.Places+1)/2
	case c.shape.Kind == generate.ShapeDateTime:
		return 5 + (c.shape.Places+1)/2
	case c.shape.Kind == generate.ShapeInteger && c.shape.Digits <= 9:
		return 4
	case c.shape.Kind == generate.ShapeInteger && c.shape.Digits <= 18:
		return 8
	}
	leftover := []int{0, 1, 1, 2, 2, 3, 3, 4, 4}
	part := func(digits int) int { return digits/9*4 + leftover[digits%9] }
	return part(c.shape.Digits) + part(c.shape.Places)
}

func mysqlRefuses(t sqlTableShape) (string, string) {
	if what, instead := numbersFit(t, 65, "MySQL"); what != "" {
		return what, instead
	}
	shorter := "lower max_length of its text fields, or leave create_tables out and create the table yourself"
	row, nullable := 0, 0
	var primary int
	inPrimary := map[string]bool{}
	for _, name := range t.primary {
		inPrimary[name] = true
	}
	for _, column := range t.columns {
		row += mysqlBytes(column)
		if !column.notNull {
			nullable++
		}
		if inPrimary[column.name] {
			primary += mysqlKeyBytes(column)
		}
		if (column.unique || column.name == t.parent && t.parent != "") && mysqlKeyBytes(column) > mysqlKey {
			return "the column " + column.name + " may take " + strconv.Itoa(mysqlKeyBytes(column)) +
				" bytes of an index in MySQL, which holds at most " + strconv.Itoa(mysqlKey) +
				", 4 bytes for each character", shorter
		}
	}
	if primary > mysqlKey {
		return "the primary key may take " + strconv.Itoa(primary) + " bytes in MySQL, which indexes at most " +
			strconv.Itoa(mysqlKey) + ", 4 bytes for each character of a text column", shorter
	}
	// One byte for each eight columns that take NULL.
	if row += (nullable + 7) / 8; row > mysqlRow {
		return "a row may take " + strconv.Itoa(row) + " bytes in MySQL, which keeps at most " +
			strconv.Itoa(mysqlRow) + " in a row, 4 bytes for each character of a text column up to " +
			strconv.Itoa(mysqlVarchar) + " characters long", shorter
	}
	if longest := mysqlGeneratedName(t); len(longest) > mysqlName {
		return "MySQL names a constraint of this table " + longest + ", which is longer than " +
				strconv.Itoa(mysqlName) + " bytes, and refuses the table",
			"shorten the name of the entity, or leave create_tables out and create the table yourself"
	}
	return "", ""
}

// mysqlGeneratedName is the longest name MySQL gives a constraint of the table
// itself: the table and _ibfk_1 for the link to the parent, the table and
// _chk_ with a number for each check (measured, MariaDB names them otherwise).
func mysqlGeneratedName(t sqlTableShape) string {
	longest := ""
	if t.parent != "" {
		longest = t.entity + "_ibfk_1"
	}
	checks := 0
	for _, column := range t.columns {
		if column.checked() {
			checks++
		}
	}
	if checks > 0 {
		if named := t.entity + "_chk_" + strconv.Itoa(checks); len(named) > len(longest) {
			longest = named
		}
	}
	return longest
}
