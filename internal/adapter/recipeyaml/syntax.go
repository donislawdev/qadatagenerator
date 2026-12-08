package recipeyaml

import (
	"regexp"
	"strconv"
	"strings"
)

// reportSyntax records the problem of a file the YAML reader could not read.
//
// # Why our own sentence, and why the reader's words stay after it
//
// The reader's words were the whole problem until 2026-12-07, such as "the file
// is not valid YAML: [1:16] value is not allowed in this context. map key-value
// is pre-defined", with one hint about indentation for every mistake. A person
// who wrote a recipe is told what a parser was doing rather than what is wrong
// with their file, and the line it names stood inside the text, so the editor
// marked nothing (UX-GUI-013).
//
// The mistakes people make most are said in our words now, with what to do
// about each, and the line is the line of the problem, so the editor marks it
// and a click on the problem goes to it. The reader's words stay at the end,
// because a mistake nobody foresaw is still described by them, and a person
// asking somebody else for help can hand the exact words on.
//
// Measured on goccy/go-yaml v1.19.2 on 2026-12-07, by feeding it each of the
// mistakes in syntaxSaid: every refusal begins with the line and column in
// brackets. A reader that stops writing them costs the line, not the problem,
// and syntax_test.go says so the day it happens.
func (r *reader) reportSyntax(err error) {
	// The reader quotes a tab it refused as the character itself, which no
	// screen shows, so it is written out as the two characters a person types.
	line, said := located(strings.ReplaceAll(firstLine(err.Error()), "\t", `\t`))
	if line == 0 {
		r.report("", "the file is not valid YAML: "+said, "", syntaxHintDefault)
		return
	}
	clause, hint := explained(said)
	what := "line " + strconv.Itoa(line) + " is not valid YAML"
	if clause != "" {
		what += ": " + clause
	}
	what += " (the YAML reader says: " + said + ")"
	r.reportOn("", line, what, "", hint)
}

// syntaxHintDefault is what to do about a mistake this file does not name.
const syntaxHintDefault = "check the indentation and that every key ends with a colon"

// syntaxSaid is each mistake named in our words: what the reader says about
// it, what we say, and what to do. The first entry whose words the reader's
// contain is the one taken, so a longer message stands above any shorter one
// it contains.
var syntaxSaid = []struct{ reader, clause, hint string }{
	{"could not find end character of double-quoted text",
		"a quotation mark opened here is never closed",
		"end the value with the same quotation mark it begins with, on the same line"},
	{"could not find end character of single-quoted text",
		"an apostrophe opened here is never closed",
		"end the value with the same apostrophe it begins with, on the same line"},
	{"found character '\\t' that cannot start any token",
		"it is indented with a tab",
		"indent with spaces, two for each level"},
	{"mapping value is not allowed in this context",
		"it has a colon YAML cannot place",
		"a key with a value on its line cannot have keys indented under it, and a value with a colon in it goes in quotation marks"},
	{"map key-value is pre-defined",
		"it adds to a key that already has its value",
		"start each key on a line of its own, and indent lines under a key only when it has no value on its own line"},
	{"value is not allowed in this context",
		"it does not line up with the lines above it",
		"indent it with as many spaces as the keys beside it, and start each key on a line of its own"},
	{"non-map value is specified",
		"it is a list item among keys",
		"write it as a key with a colon, or move it under a key that holds a list"},
	{"unexpected key name",
		"its key has no colon after it",
		"end the key with a colon, as in entities:"},
	{"could not find flow mapping end token",
		"a { opened here is never closed",
		"close it with } before the end of the value"},
	{"sequence end token ']' not found",
		"a [ opened here is never closed",
		"close it with ] before the end of the value"},
}

// repeatedKey reads the one mistake whose words carry names: a key written
// twice in one place, and the line it was first written on.
var repeatedKey = regexp.MustCompile(`^mapping key "(.*)" already defined at \[(\d+):\d+\]`)

// explained is our clause and hint for what the reader said, or no clause and
// the general hint for a mistake this file does not name.
func explained(said string) (clause, hint string) {
	if found := repeatedKey.FindStringSubmatch(said); found != nil {
		return "it repeats the key " + found[1] + " from line " + found[2], "keep one of the two lines"
	}
	for _, known := range syntaxSaid {
		if strings.Contains(said, known.reader) {
			return known.clause, known.hint
		}
	}
	return "", syntaxHintDefault
}

// located splits the reader's message into the line it names and the words
// after it, or no line and the message whole when it names none.
func located(said string) (int, string) {
	rest, found := strings.CutPrefix(said, "[")
	if !found {
		return 0, said
	}
	place, words, found := strings.Cut(rest, "]")
	if !found {
		return 0, said
	}
	lineText, _, found := strings.Cut(place, ":")
	line, err := strconv.Atoi(lineText)
	if !found || err != nil || line < 1 {
		return 0, said
	}
	return line, strings.TrimSpace(words)
}
