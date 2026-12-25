package requests

import (
	"bufio"
	"bytes"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// How a text is written in each of the languages the files of the tools are in.
// A value of a damaged record is chosen to be awkward, so nothing goes into a
// file without one of these.

// marshal is JSON with the marks a web page cares about left as they are, so that
// a name in a collection reads the way it does everywhere else. The two line
// separators of JavaScript are escaped either way, so it is JavaScript as well.
func marshal(value any) string {
	var page bytes.Buffer
	encoder := json.NewEncoder(&page)
	encoder.SetEscapeHTML(false)
	// Texts, numbers, lists and structs of them always encode.
	_ = encoder.Encode(value)
	return strings.TrimSuffix(page.String(), "\n")
}

// inYAML is a text as YAML in double quotes. Everything that cannot be seen is
// written as an escape, because YAML takes some of it for the end of a line and
// refuses the rest.
func inYAML(text string) string {
	var built strings.Builder
	built.WriteByte('"')
	for _, symbol := range text {
		switch {
		case symbol == '"' || symbol == '\\':
			built.WriteByte('\\')
			built.WriteRune(symbol)
		case unicode.IsPrint(symbol):
			built.WriteRune(symbol)
		case symbol > 0xffff:
			fmt.Fprintf(&built, `\U%08x`, symbol)
		default:
			// In two pieces, for the reason jsontext gives.
			fmt.Fprintf(&built, `\`+`u%04x`, symbol)
		}
	}
	built.WriteByte('"')
	return built.String()
}

// inXML is a text as the text of an element.
func inXML(text string) string {
	var page bytes.Buffer
	// A buffer in memory refuses nothing.
	_ = xml.EscapeText(&page, []byte(text))
	return page.String()
}

// inCSV is a cell of a table with commas.
func inCSV(text string) string {
	if !strings.ContainsAny(text, "\",\r\n") {
		return text
	}
	return `"` + strings.ReplaceAll(text, `"`, `""`) + `"`
}

// unbraced writes the second of two braces standing together as the escape JSON
// has for it. Postman and Bruno take two of them for the start of a variable and
// put its value there, or nothing. The record says the same with the escape, and
// JSON has no place outside a text where two braces stand together.
func unbraced(body []byte) string {
	if !bytes.Contains(body, []byte("{{")) {
		return string(body)
	}
	var built strings.Builder
	for at, symbol := range body {
		if symbol == '{' && at > 0 && body[at-1] == '{' {
			built.WriteString(`\` + "u007b")
			continue
		}
		built.WriteByte(symbol)
	}
	return built.String()
}

// pattern is a set of statuses as an expression that matches a whole one.
func pattern(sets ...response.Statuses) string {
	var parts []string
	for _, statuses := range sets {
		for _, span := range statuses.Spans() {
			if span.From == span.To {
				parts = append(parts, strconv.Itoa(span.From))
				continue
			}
			parts = append(parts, strconv.Itoa(span.From/100)+`\d\d`)
		}
	}
	return "^(" + strings.Join(parts, "|") + ")$"
}

// spans is a set of statuses as a list of pairs, which JSON and JavaScript write
// the same way.
func spans(statuses response.Statuses) string {
	pairs := [][2]int{}
	for _, span := range statuses.Spans() {
		pairs = append(pairs, [2]int{span.From, span.To})
	}
	return marshal(pairs)
}

// said is what a request is about, in sentences, for a person who opened it in
// the tool.
func said(made request.Request) string {
	if made.Original {
		return "The record of the request before this one, without its damage. The application should accept it. " +
			"When it accepts this one and rejects the other, the damage is what it rejected."
	}
	if len(made.Damage) == 0 {
		return "Nothing in this request is damaged. The application should accept it."
	}
	var built strings.Builder
	for at, damage := range made.Damage {
		if at == damageSaid {
			built.WriteString("There are " + strconv.Itoa(len(made.Damage)-at) + " more, and the manifest lists them. ")
			break
		}
		where := request.Rows{Entity: damage.Entity, From: damage.Row, To: damage.Row}.String()
		if damage.At != "" {
			where += ", " + damage.At
		}
		built.WriteString(where + ": " + string(damage.Mutator) + ". " + sentence(damage.Rationale) + " ")
	}
	built.WriteString(expected[made.Want()])
	return built.String()
}

// damageSaid is how many damages a description explains.
const damageSaid = 5

var expected = map[request.Want]string{
	request.Taken:   "The application should accept the request.",
	request.Refused: "The application should reject the request.",
	request.Either: "Whether the application should accept or reject the request depends on its own rules, so " +
		"either answer is taken for right.",
}

func sentence(text string) string {
	if text == "" || strings.HasSuffix(text, ".") {
		return text
	}
	return text + "."
}

// file is one text file of the requests, whose failure to be written is said once
// and by the last call.
type file struct {
	*bufio.Writer
	under *store.File
}

// creator is the set of the run, or a folder in it.
type creator interface {
	Create(name string) (*store.File, error)
}

func create(in creator, name string) (*file, error) {
	under, err := in.Create(name)
	if err != nil {
		return nil, err
	}
	return &file{Writer: bufio.NewWriterSize(under, 1<<16), under: under}, nil
}

const cannotWrite = "cannot write the requests"

// put writes texts one after another. A failure stays with the buffer and comes
// back from every later call.
func (f *file) put(texts ...string) error {
	for _, text := range texts {
		if _, err := f.WriteString(text); err != nil {
			return fault.Wrap(fault.IO, err, cannotWrite)
		}
	}
	return nil
}

func (f *file) close() error {
	if err := f.Flush(); err != nil {
		return fault.Wrap(fault.IO, err, cannotWrite)
	}
	if err := f.under.Close(); err != nil {
		return fault.Wrap(fault.IO, err, cannotWrite)
	}
	return nil
}

// madeBy is the line every file begins with that has a place for one.
const madeBy = "Written by QA Data Generator."
