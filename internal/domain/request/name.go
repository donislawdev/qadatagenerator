package request

import (
	"strconv"
	"strings"
	"unicode"
)

// The name of a request, which is what a report of a run shows, and for one of
// the tools the only thing it shows.
//
// # Why the name can be read back
//
// JMeter keeps its own table of results, with columns of its own. The name of
// the request is the one of them this program decides, so the records it stands
// for are read out of it. It starts with them for that reason:
//
//	customer row 43: pesel L3.checksum.off_by_one
//	order row 3, line rows 7-9: line row 8 quantity L2.type.string_in_numeric
//	customer row 43 (original)
//
// A name of an entity that could be taken for anything else in there stands in
// quotation marks.

const (
	oneRow      = " row "
	severalRows = " rows "
	between     = ", "
	beforeWhy   = ": "
	asBefore    = " (original)"
)

// damageNamed is how many damages a name says before it counts the rest. A
// report gives a name one line.
const damageNamed = 3

// Name is the request in one line: its records, and what is wrong with them.
func (r Request) Name() string {
	var b strings.Builder
	for at, rows := range r.Records {
		if at > 0 {
			b.WriteString(between)
		}
		b.WriteString(rows.String())
	}
	if r.Original {
		b.WriteString(asBefore)
		return b.String()
	}
	// The record a damage is in goes without saying when there is only one.
	several := len(r.Records) > 1 || len(r.Records) == 1 && r.Records[0].Count() > 1
	for at, damage := range r.Damage {
		switch at {
		case damageNamed:
			b.WriteString(" and " + strconv.Itoa(len(r.Damage)-at) + " more")
			return b.String()
		case 0:
			b.WriteString(beforeWhy)
		default:
			b.WriteString(between)
		}
		b.WriteString(damage.said(several))
	}
	return b.String()
}

func (d Damage) said(several bool) string {
	said := ""
	if several {
		said = Rows{Entity: d.Entity, From: d.Row, To: d.Row}.String() + " "
	}
	if d.At != "" {
		said += columnNamed(d.At) + " "
	}
	return said + string(d.Mutator)
}

// columnNamed is the column as it is, or in quotation marks with the marks
// written out when it holds a line end or anything else that cannot be seen. A
// name takes one line of a list, so a column with a line end in it would make two
// requests of one.
func columnNamed(column string) string {
	if strings.IndexFunc(column, func(r rune) bool { return !unicode.IsPrint(r) }) < 0 {
		return column
	}
	return strconv.Quote(column)
}

// String is the rows as a name says them.
func (r Rows) String() string {
	if r.From == r.To {
		return entityNamed(r.Entity) + oneRow + strconv.Itoa(r.From)
	}
	return entityNamed(r.Entity) + severalRows + strconv.Itoa(r.From) + "-" + strconv.Itoa(r.To)
}

// entityNamed is the entity as it is, or in quotation marks when it holds
// anything beside letters, digits and the marks names are put together with.
func entityNamed(entity string) string {
	if plain(entity) {
		return entity
	}
	return strconv.Quote(entity)
}

func plain(entity string) bool {
	return entity != "" && strings.IndexFunc(entity, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r) && !strings.ContainsRune("_-.", r)
	}) < 0
}

// Read is the records a name stands for and whether it is of a record sent as it
// was before its damage. It answers false for a name this package did not write.
//
// What follows the records is not read. It is there for a person.
func Read(name string) (records []Rows, original, ok bool) {
	rest := name
	for {
		rows, after, read := readRows(rest)
		if !read {
			return nil, false, false
		}
		records = append(records, rows)
		next, more := strings.CutPrefix(after, between)
		if !more {
			rest = after
			break
		}
		rest = next
	}
	rest, original = strings.CutPrefix(rest, asBefore)
	if rest != "" && !strings.HasPrefix(rest, beforeWhy) {
		return nil, false, false
	}
	return records, original, true
}

// readRows takes one entity with its rows off the front of a name.
func readRows(name string) (Rows, string, bool) {
	entity, rest, ok := readEntity(name)
	if !ok {
		return Rows{}, "", false
	}
	if one, single := strings.CutPrefix(rest, oneRow); single {
		row, after, read := readNumber(one)
		return Rows{Entity: entity, From: row, To: row}, after, read
	}
	several, ok := strings.CutPrefix(rest, severalRows)
	if !ok {
		return Rows{}, "", false
	}
	from, after, ok := readNumber(several)
	if !ok {
		return Rows{}, "", false
	}
	last, ok := strings.CutPrefix(after, "-")
	if !ok {
		return Rows{}, "", false
	}
	to, after, ok := readNumber(last)
	return Rows{Entity: entity, From: from, To: to}, after, ok && to > from
}

func readEntity(name string) (entity, rest string, ok bool) {
	if quoted, err := strconv.QuotedPrefix(name); err == nil {
		entity, err = strconv.Unquote(quoted)
		return entity, name[len(quoted):], err == nil && quoted[0] == '"'
	}
	entity, _, ok = strings.Cut(name, " ")
	return entity, name[len(entity):], ok && plain(entity)
}

// readNumber takes a row number off the front. No dataset has a row with more
// digits than it reads, and a longer one is somebody else's name.
func readNumber(text string) (number int, rest string, ok bool) {
	const most = 9
	end := 0
	for end < len(text) && end <= most && text[end] >= '0' && text[end] <= '9' {
		end++
	}
	number, err := strconv.Atoi(text[:end])
	return number, text[end:], err == nil && end <= most && number > 0
}
