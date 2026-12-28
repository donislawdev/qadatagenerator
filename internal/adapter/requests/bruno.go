package requests

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/domain/yamltext"
)

// brunoFolder is one collection of Bruno in its YAML format, which is a folder
// with a file for every request.
const brunoFolder = "requests-bruno"

// brunoCollection is the file that makes a folder a collection.
const brunoCollection = "opencollection.yml"

// The variables of the collection that hold which statuses pass. They stand in
// one place, so a person whose application answers otherwise changes them there.
const (
	acceptedVariable = "qadg_accepted"
	rejectedVariable = "qadg_rejected"
	eitherVariable   = "qadg_either"
	originalVariable = "qadg_original"
)

// brunoNames is every name this writer gives a file, and so every file it may
// replace. A number has five digits or as many as it needs (fileNamed).
var brunoNames = regexp.MustCompile(`^(opencollection\.yml|[0-9]{5,} .*\.(yml|body))$`)

type bruno struct {
	kit
	folder *store.Folder
}

func openBruno(of kit) (writer, error) {
	folder, err := of.files.Folder(brunoFolder, brunoNames.MatchString)
	if err != nil {
		return nil, err
	}
	made := &bruno{kit: of, folder: folder}
	return made, made.write(brunoCollection, made.collection())
}

func (b *bruno) collection() string {
	var built strings.Builder
	built.WriteString("# " + madeBy + " Run it with bru run in this folder.\n")
	built.WriteString("opencollection: 1.0.0\n\n")
	built.WriteString("info:\n  name: " + yamltext.Quote(b.title) + "\n  version: \"1\"\n\n")
	built.WriteString("request:\n")
	if b.Bearer {
		built.WriteString("  auth:\n    type: bearer\n    token: \"{{process.env." + TokenVariable + "}}\"\n")
	}
	built.WriteString("  variables:\n")
	for _, address := range b.To {
		built.WriteString(brunoVariable(b.variables[address.Entity], address.URL))
	}
	built.WriteString(brunoVariable(acceptedVariable, pattern(b.Statuses.Accept)))
	built.WriteString(brunoVariable(rejectedVariable, pattern(b.Statuses.Reject)))
	built.WriteString(brunoVariable(eitherVariable, pattern(b.Statuses.Accept, b.Statuses.Reject)))
	if b.Originals {
		built.WriteString(brunoVariable(originalVariable, orThere(pattern(b.Statuses.Accept))))
	}
	built.WriteString("\nbundled: false\n")
	return built.String()
}

// orThere adds 409 to the statuses a record sent again as it was passes with.
//
// These checks do not know the answer to the request before them. When the
// application accepted the damaged record, that check has failed, and the same
// record sent again is one it already has.
func orThere(statuses string) string { return strings.TrimSuffix(statuses, ")$") + "|409)$" }

func brunoVariable(name, value string) string {
	return "    - name: " + name + "\n      value: " + yamltext.Quote(value) + "\n"
}

func (b *bruno) add(made request.Request) error {
	name := fileNamed(made)
	body := "    type: text\n    data: " + yamltext.Quote(unbraced(made.Body)) + "\n"
	if !asText(made) {
		beside := name + ".body"
		if err := b.write(beside, string(made.Body)); err != nil {
			return err
		}
		body = "    type: file\n    data:\n      - filePath: " + yamltext.Quote(beside) + "\n        contentType: " +
			yamltext.Quote(made.Type) + "\n        selected: true\n"
	}
	auth := "none"
	if b.Bearer {
		auth = "inherit"
	}
	return b.write(name+".yml", "info:\n  name: "+yamltext.Quote(made.Name())+"\n  type: http\n  seq: "+
		strconv.Itoa(made.Number)+"\n\nhttp:\n  method: "+b.Method+"\n  url: \"{{"+
		b.variables[made.Records[0].Entity]+"}}\"\n  headers:\n    - name: Content-Type\n      value: "+
		yamltext.Quote(made.Type)+"\n  body:\n"+body+"  auth: "+auth+"\n\nruntime:\n  assertions:\n"+
		"    - expression: res.status\n      operator: matches\n      value: \"{{"+passesWith(made)+"}}\"\n\n"+
		"settings:\n  encodeUrl: false\n  timeout: 0\n  followRedirects: false\n  maxRedirects: 0\n\n"+
		"docs: "+yamltext.Quote(said(made))+"\n")
}

// passesWith is the variable with the statuses a request passes with.
func passesWith(made request.Request) string {
	if made.Original {
		return originalVariable
	}
	return map[request.Want]string{request.Taken: acceptedVariable, request.Refused: rejectedVariable,
		request.Either: eitherVariable}[made.Want()]
}

// asText reports whether Bruno sends the body as it stands in the request.
//
// It does not for a body called JSON that is not whole JSON. It takes such a text
// for a value and writes it in quotes, so an object without its last brace went
// out as a text and nothing at all went out as two quotation marks (2026-12-24,
// Bruno CLI 4.4.0). The same body from a file beside the request goes out as it
// is.
func asText(made request.Request) bool {
	return made.Type != request.TypeJSON || json.Valid(made.Body)
}

// longestName is how much of the name of a request the name of its file holds,
// so that a path in it fits on Windows. heaviestName is the same in bytes,
// because Linux counts those and stops at 255 with everything around the name.
const (
	longestName  = 80
	heaviestName = 200
)

// fileNamed is the file of a request without its extension. The report of a run
// calls each request by it, so it says what the request is about.
func fileNamed(made request.Request) string {
	kept := []rune(strings.Map(func(symbol rune) rune {
		switch {
		case symbol == ':':
			return -1
		case unicode.IsLetter(symbol), unicode.IsDigit(symbol), strings.ContainsRune(" ,.-_()", symbol):
			return symbol
		}
		return '_'
	}, made.Name()))
	if len(kept) > longestName {
		kept = kept[:longestName]
	}
	for len(string(kept)) > heaviestName {
		kept = kept[:len(kept)-1]
	}
	return fmt.Sprintf("%05d %s", made.Number, strings.TrimRight(string(kept), " ."))
}

func (b *bruno) write(name, text string) error {
	page, err := create(b.folder, name)
	if err != nil {
		return err
	}
	if err := page.put(text); err != nil {
		return err
	}
	return page.close()
}

// end has nothing left to close.
func (b *bruno) end() error { return nil }
