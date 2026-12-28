// Package openapi reads the description of an API and says what the body of one
// of its requests holds.
//
// # What it knows and what it does not
//
// It knows OpenAPI 3.0, 3.1 and 3.2 as far as a body in JSON needs: the
// operations, their addresses, and the schema of one body with everything it
// points at put in its place. It knows nothing of recipes and generators, which
// is what internal/draft makes of the answer.
//
// # Why written here rather than taken from a library
//
// The two libraries for Go that read this format can fetch the files a
// description points at, so they carry a client of HTTP. This tool promises to
// connect to nothing, and internal/guard holds that promise by refusing the
// import. What is needed here is a small part of the format, over the reader of
// YAML this build already has.
//
// # The file is not trusted
//
// It is often somebody else's and often large. It is measured before the parser
// sees it, and a schema that points at itself or unfolds without end is stopped
// by a count. Nothing it points at outside itself is opened.
package openapi

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/goccy/go-yaml/lexer"
	"github.com/goccy/go-yaml/parser"

	"github.com/donislawdev/qadatagenerator/internal/adapter/textmark"
	"github.com/donislawdev/qadatagenerator/internal/adapter/yamlbounds"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The most of each thing a file may hold.
//
// # Where the numbers come from
//
// Measured on 2026-12-25, one run each. A generated description of 6.7 MB of
// YAML took 0.6 s and 376 MB. A file written to be expensive takes about 1.2 GB
// and 5 s at these limits, which is the worst this build lets a file ask for.
// The largest public descriptions are around ten megabytes, a third of the
// size taken here.
const (
	// MaxSize is the largest file read, in bytes.
	MaxSize = 32 << 20
	// maxValues is how many values a file holds at most. For YAML it is the
	// number of characters that could begin or end one.
	maxValues = 1_500_000
	// maxNesting is how deep the values of a file nest at most.
	maxNesting = 128
	// maxKeys is how many keys one mapping of YAML has at most.
	maxKeys = 5000
	// maxOperations is how many operations a file describes at most. Many paths
	// may point at one that answers to many methods, so without a limit a short
	// file describes millions. The largest services have some thousands.
	maxOperations = 20_000
)

// Document is a description of an API that has been read.
type Document struct {
	name string
	root *node
	// old reports version 3.0, where a reference stands alone, a limit is made
	// exclusive by a second keyword and a value is made optional by a third.
	old bool
	// operations are found once, while the file is read.
	operations []Operation
}

// Name is the name the file was read under.
func (d *Document) Name() string { return d.name }

// ReadFrom reads a description from an open source, no further than one byte
// past the largest file taken.
func ReadFrom(name string, from io.Reader) (*Document, error) {
	data, err := io.ReadAll(io.LimitReader(from, MaxSize+1))
	if err != nil {
		return nil, fault.Wrap(fault.IO, err, "cannot read "+name)
	}
	return Read(name, data)
}

// Read reads a description. The name is what the refusals call the file.
func Read(name string, data []byte) (*Document, error) {
	data = textmark.Strip(data)
	if err := readable(name, data); err != nil {
		return nil, err
	}
	root, err := treeOf(name, data)
	if err != nil {
		return nil, err
	}
	document, err := versioned(name, root)
	if err != nil {
		return nil, err
	}
	if !document.findOperations() {
		return nil, tooMuch(name, fmt.Sprintf("describes more than the %d operations this build reads at most", maxOperations))
	}
	return document, nil
}

// readable refuses a file that is too large or not text in UTF-8.
func readable(name string, data []byte) error {
	if len(data) > MaxSize {
		return tooLarge(name)
	}
	if encoding, wrong := textmark.Foreign(data); wrong {
		return fault.New(fault.Config, textmark.SavedAs(name, encoding)).DoInstead(textmark.Fix)
	}
	if line, broken := textmark.Broken(data); broken {
		return fault.New(fault.Config, textmark.NotUTF8(name, line)).DoInstead(textmark.FixUnnamed)
	}
	return nil
}

// tooMuch is the refusal of a file past one of the limits.
func tooMuch(name, what string) error {
	return fault.New(fault.Config, name+" "+what).
		DoInstead("cut the description down to the part of the API you test, and read that file")
}

// treeOf reads the text as JSON when it begins like JSON, and as YAML otherwise.
//
// JSON is YAML as well, but the reader of JSON takes a tenth of the time and
// says where the text breaks.
func treeOf(name string, data []byte) (*node, error) {
	if trimmed := bytes.TrimLeft(data, " \t\r\n"); len(trimmed) > 0 && trimmed[0] == '{' {
		root, err := fromJSON(data)
		switch {
		case errors.Is(err, errDeep):
			return nil, tooDeep(name)
		case errors.Is(err, errMany):
			return nil, tooManyValues(name)
		case err != nil:
			return nil, fault.New(fault.Config, name+" is not complete JSON: "+fault.Shorten(err.Error())).
				DoInstead("check that the whole file was saved")
		}
		return root, nil
	}
	return yamlTree(name, data)
}

func tooDeep(name string) error {
	return tooMuch(name, fmt.Sprintf("nests its values more than %d deep", maxNesting))
}

func tooManyValues(name string) error {
	return tooMuch(name, fmt.Sprintf("holds more than the %d values this build reads at most", maxValues))
}

func yamlTree(name string, data []byte) (*node, error) {
	if yamlbounds.Marks(data) > maxValues {
		return nil, tooManyValues(name)
	}
	if yamlbounds.Brackets(data) > maxNesting || yamlbounds.Dashes(data) > maxNesting {
		return nil, tooDeep(name)
	}
	tokens := lexer.Tokenize(string(data))
	if yamlbounds.Flow(tokens) > maxNesting {
		return nil, tooDeep(name)
	}
	if widest := yamlbounds.Widest(tokens); widest > maxKeys {
		return nil, tooMuch(name, fmt.Sprintf("has %d keys in one place, and this build reads at most %d", widest, maxKeys))
	}
	file, err := parser.Parse(tokens, 0)
	if err != nil {
		first, _, _ := strings.Cut(err.Error(), "\n")
		return nil, fault.New(fault.Config, name+" is not YAML this build can read: "+fault.Shorten(first)).
			DoInstead("check the line named above, or save the description as JSON")
	}
	reader := yamlReader{anchors: map[string]*node{}}
	for _, document := range file.Docs {
		if document.Body == nil {
			continue
		}
		root := reader.value(document.Body)
		if reader.merged > maxValues {
			return nil, tooManyValues(name)
		}
		if root.kind != nothing {
			return root, nil
		}
	}
	return &node{}, nil
}

// versioned takes the description when it says it is one this build knows.
func versioned(name string, root *node) (*Document, error) {
	version := root.at("openapi").said()
	switch {
	case root.at("swagger") != nil:
		return nil, fault.New(fault.Config, name+" is written in Swagger 2.0, the format before OpenAPI 3").
			DoInstead("turn it into OpenAPI 3 first, for example with swagger2openapi, and read the result")
	case version == "":
		return nil, fault.New(fault.Config, name+" is not a description of an API in OpenAPI, "+
			"because it has no line saying openapi").
			DoInstead("give the file your API is described in, which begins with a line such as openapi: 3.1.0")
	}
	for _, known := range []string{"3.0", "3.1", "3.2"} {
		if version == known || strings.HasPrefix(version, known+".") {
			return &Document{name: name, root: root, old: known == "3.0"}, nil
		}
	}
	return nil, fault.New(fault.Config, name+" says it is OpenAPI "+fault.Quoted(version)+
		", and this build reads 3.0, 3.1 and 3.2").
		DoInstead("save the description in one of those versions")
}

// longestReference is the longest reference looked for, in bytes. Real ones are
// a few hundred at most, and one of a megabyte may be read thousands of times.
const longestReference = 8000

// pointed is the value a reference names, and false when it names nothing in
// this file.
//
// A reference is a path of keys after #. A key holding a slash or a tilde is
// written with ~1 and ~0, and any character as % and two digits.
func (d *Document) pointed(reference string) (*node, bool) {
	path, here := strings.CutPrefix(reference, "#/")
	if !here || len(path) > longestReference {
		return nil, false
	}
	at := d.root
	for key := range strings.SplitSeq(path, "/") {
		key = unescaped(key)
		next := at.at(key)
		if next == nil {
			return nil, false
		}
		at = next
	}
	return at, true
}

func unescaped(key string) string {
	if strings.Contains(key, "%") {
		key = percentDecoded(key)
	}
	return strings.ReplaceAll(strings.ReplaceAll(key, "~1", "/"), "~0", "~")
}

// percentDecoded is a key with every % and two digits read as one byte, and
// anything else left as it is.
func percentDecoded(key string) string {
	var read strings.Builder
	for at := 0; at < len(key); at++ {
		if key[at] == '%' && at+2 < len(key) {
			high, low := hexDigit(key[at+1]), hexDigit(key[at+2])
			if high >= 0 && low >= 0 {
				read.WriteByte(byte(high<<4 | low))
				at += 2
				continue
			}
		}
		read.WriteByte(key[at])
	}
	return read.String()
}

// hexDigit is what a digit of a hexadecimal number stands for, or -1.
func hexDigit(symbol byte) int {
	if symbol >= 'A' && symbol <= 'F' {
		symbol += 'a' - 'A'
	}
	return strings.IndexByte("0123456789abcdef", symbol)
}

// follow is a value with the references that stand in its place followed, for
// the parts of a description that are not schemas. Fifty steps are far past
// what anybody writes, and end a reference that leads back to itself.
func (d *Document) follow(n *node) *node {
	for range 50 {
		reference := n.at("$ref").said()
		if reference == "" {
			return n
		}
		next, found := d.pointed(reference)
		if !found {
			return nil
		}
		n = next
	}
	return nil
}
