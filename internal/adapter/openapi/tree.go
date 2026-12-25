package openapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"

	"github.com/goccy/go-yaml/ast"
)

// kind is what a value of the file is.
type kind uint8

const (
	nothing kind = iota
	text
	number
	boolean
	object
	list
)

// node is one value of the file, the same whether it was written as YAML or as
// JSON.
//
// # Why not the values the two readers hand out
//
// The order of the properties is the order of the columns, and a Go map loses
// it. A number is kept as it was written, because 1.10 in a list of allowed
// values is not 1.1. And an alias of YAML points at the value it repeats
// rather than copying it, so a small file cannot unfold into a large one.
//
// Every method takes a nil node, which is what a missing key gives, so a chain
// of keys needs no question between them.
type node struct {
	kind  kind
	text  string
	keys  []string
	held  map[string]*node
	items []*node
}

// at is the value under a key, or nil.
func (n *node) at(key string) *node {
	if n == nil {
		return nil
	}
	return n.held[key]
}

// said is the text of a value, and empty for anything that is not text or a
// number, such as a version written without quotes.
func (n *node) said() string {
	if n == nil || n.kind != text && n.kind != number {
		return ""
	}
	return n.text
}

// yes reports whether a value is true.
func (n *node) yes() bool { return n != nil && n.kind == boolean && n.text == "true" }

// is reports whether a value is there and of that kind.
func (n *node) is(wanted kind) bool { return n != nil && n.kind == wanted }

// each is the values of a list, and nothing for any other value.
func (n *node) each() []*node {
	if n == nil {
		return nil
	}
	return n.items
}

// put holds a value under a key. A key written twice keeps its first place and
// its last value, which is how readers of JSON take one.
func (n *node) put(key string, value *node) {
	if _, twice := n.held[key]; !twice {
		n.keys = append(n.keys, key)
	}
	n.held[key] = value
}

func newObject() *node { return &node{kind: object, held: map[string]*node{}} }

// The refusals of the two readers below. They are told apart by the caller,
// which says each of them in words about the file.
var (
	errDeep     = errors.New("nests too deep")
	errMany     = errors.New("holds too many values")
	errTrailing = errors.New("something follows the end of the document")
)

// jsonReader reads JSON into nodes.
//
// Token by token, because the order of the keys is lost in every other form
// the standard library gives.
type jsonReader struct {
	from   *json.Decoder
	values int
}

func fromJSON(data []byte) (*node, error) {
	reader := jsonReader{from: json.NewDecoder(bytes.NewReader(data))}
	reader.from.UseNumber()
	root, err := reader.value(0)
	if err != nil {
		return nil, err
	}
	if _, err := reader.from.Token(); !errors.Is(err, io.EOF) {
		return nil, errTrailing
	}
	return root, nil
}

func (r *jsonReader) value(depth int) (*node, error) {
	read, err := r.from.Token()
	if err != nil {
		return nil, err
	}
	r.values++
	if r.values > maxValues {
		return nil, errMany
	}
	switch value := read.(type) {
	case json.Delim:
		if depth == maxNesting {
			return nil, errDeep
		}
		if value == '{' {
			return r.object(depth + 1)
		}
		return r.list(depth + 1)
	case string:
		return &node{kind: text, text: value}, nil
	case json.Number:
		return &node{kind: number, text: value.String()}, nil
	case bool:
		return &node{kind: boolean, text: strconv.FormatBool(value)}, nil
	}
	return &node{}, nil
}

func (r *jsonReader) object(depth int) (*node, error) {
	made := newObject()
	for r.from.More() {
		read, err := r.from.Token()
		if err != nil {
			return nil, err
		}
		key, _ := read.(string)
		value, err := r.value(depth)
		if err != nil {
			return nil, err
		}
		made.put(key, value)
	}
	_, err := r.from.Token()
	return made, err
}

func (r *jsonReader) list(depth int) (*node, error) {
	made := &node{kind: list}
	for r.from.More() {
		value, err := r.value(depth)
		if err != nil {
			return nil, err
		}
		made.items = append(made.items, value)
	}
	_, err := r.from.Token()
	return made, err
}

// yamlReader turns the tree of the parser into nodes.
type yamlReader struct {
	anchors map[string]*node
	// merged is how many keys were looked at to merge them. A merge is the one
	// thing in YAML that copies: a line of a few characters takes every key of
	// the mapping it names.
	merged int
}

// value is one value of the tree. An alias of an anchor that is not complete
// yet, which is how a file would hold itself, reads as nothing.
func (r *yamlReader) value(from ast.Node) *node {
	switch written := from.(type) {
	case *ast.MappingNode:
		made := newObject()
		for _, pair := range written.Values {
			r.pair(made, pair)
		}
		return made
	case *ast.MappingValueNode:
		made := newObject()
		r.pair(made, written)
		return made
	case *ast.SequenceNode:
		made := &node{kind: list}
		for _, item := range written.Values {
			made.items = append(made.items, r.value(item))
		}
		return made
	case *ast.AnchorNode:
		made := r.value(written.Value)
		r.anchors[written.Name.String()] = made
		return made
	case *ast.AliasNode:
		if known, found := r.anchors[written.Value.String()]; found {
			return known
		}
		return &node{}
	case *ast.TagNode:
		made := r.value(written.Value)
		if written.Start.Value == "!!str" && made.kind != object && made.kind != list {
			return &node{kind: text, text: written.Value.GetToken().Value}
		}
		return made
	}
	return single(from)
}

// single is a value that holds no other.
func single(from ast.Node) *node {
	switch written := from.(type) {
	case *ast.StringNode:
		return &node{kind: text, text: written.Value}
	case *ast.LiteralNode:
		return &node{kind: text, text: written.Value.Value}
	case *ast.BoolNode:
		return &node{kind: boolean, text: strconv.FormatBool(written.Value)}
	case *ast.IntegerNode:
		switch whole := written.Value.(type) {
		case int64:
			return &node{kind: number, text: strconv.FormatInt(whole, 10)}
		case uint64:
			return &node{kind: number, text: strconv.FormatUint(whole, 10)}
		}
	case *ast.FloatNode:
		if as := written.Token.Value; json.Valid([]byte(as)) {
			return &node{kind: number, text: as}
		}
		return &node{kind: number, text: strconv.FormatFloat(written.Value, 'f', -1, 64)}
	}
	return &node{}
}

// pair holds one key of a mapping, or every key of the mappings a merge names.
// A key the mapping writes itself wins over one merged into it, whichever of
// the two comes first.
func (r *yamlReader) pair(into *node, pair *ast.MappingValueNode) {
	value := r.value(pair.Value)
	if !pair.Key.IsMergeKey() {
		into.put(keyOf(pair.Key), value)
		return
	}
	merged := []*node{value}
	if value.is(list) {
		merged = value.items
	}
	for _, one := range merged {
		r.merged += 1 + len(one.keys)
		if r.merged > maxValues {
			return
		}
		for _, key := range one.keys {
			if into.at(key) == nil {
				into.put(key, one.held[key])
			}
		}
	}
}

// keyOf is a key as it was written: 200 and true are names here, not values.
func keyOf(key ast.MapKeyNode) string {
	if written, plain := key.(*ast.StringNode); plain {
		return written.Value
	}
	if read := key.GetToken(); read != nil {
		return read.Value
	}
	return key.String()
}
