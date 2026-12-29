package mcp

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/mcp/protocol"
)

// What a tool takes is one Go struct. The schema an assistant reads and the
// check of what it sent are both made from the struct, so neither can promise
// what the other refuses. The tags are:
//
//	json   the name of the field
//	says   what it is, for the model
//	need   present when the field has to be given
//	one    the values it takes, separated by commas
//	most   the largest whole number it takes, or the most items of a list

// loose is a value an assistant writes as text, as a number or as true, and
// means the same by: "10", 10 and 10.0. It is kept as text and judged by the
// command it goes to, so this package has no rules of its own about settings.
type loose string

type schema = map[string]any

// schemaOf is the JSON schema of a struct a tool takes.
func schemaOf(t reflect.Type) schema {
	properties, required := schema{}, []string{}
	for _, f := range fieldsOf(t) {
		s := schemaOfValue(f.typ)
		s["description"] = f.says
		if len(f.one) > 0 {
			s["enum"] = f.one
		}
		switch {
		case f.most == 0:
		case f.typ.Kind() == reflect.Slice:
			s["maxItems"] = f.most
		default:
			s["minimum"], s["maximum"] = 1, f.most
		}
		properties[f.name] = s
		if f.need {
			required = append(required, f.name)
		}
	}
	out := schema{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		out["required"] = required
	}
	return out
}

func schemaOfValue(t reflect.Type) schema {
	switch t.Kind() {
	case reflect.Bool:
		return schema{"type": "boolean"}
	case reflect.Int:
		return schema{"type": "integer"}
	case reflect.Slice:
		return schema{"type": "array", "items": schemaOfValue(t.Elem())}
	case reflect.Map:
		return schema{"type": "object", "additionalProperties": schema{"type": "string"}}
	default: // text, and loose, which is kept as text
		return schema{"type": "string"}
	}
}

// field is one field of an input, read from its tags.
type field struct {
	name, says string
	need       bool
	one        []string
	most       int
	typ        reflect.Type
	index      []int
}

// fieldsOf is every field of an input, those of the structs built into it
// included.
func fieldsOf(t reflect.Type) []field {
	var out []field
	for _, f := range reflect.VisibleFields(t) {
		if f.Anonymous {
			continue
		}
		_, need := f.Tag.Lookup("need")
		most, _ := strconv.Atoi(f.Tag.Get("most"))
		var one []string
		if list := f.Tag.Get("one"); list != "" {
			one = strings.Split(list, ",")
		}
		out = append(out, field{name: f.Tag.Get("json"), says: f.Tag.Get("says"), need: need, one: one, most: most, typ: f.Type, index: f.Index})
	}
	return out
}

// read checks what an assistant sent against the struct a tool takes and fills
// it in. The error is a sentence the model can put its next call right with.
func read(raw jsontext.Value, into any) error {
	return fillStruct(reflect.ValueOf(into).Elem(), raw)
}

func fill(to reflect.Value, raw jsontext.Value, at string) error {
	if _, ok := to.Interface().(loose); ok {
		text, ok := looseText(raw)
		if !ok {
			return notA(at, "text or a number")
		}
		to.SetString(text)
		return nil
	}
	switch to.Kind() {
	case reflect.Slice:
		return fillList(to, raw, at)
	case reflect.Map:
		return fillMap(to, raw, at)
	default:
		return fillOne(to, raw, at)
	}
}

// fillOne fills in a value that holds no others.
func fillOne(to reflect.Value, raw jsontext.Value, at string) error {
	text, _ := looseText(raw)
	switch to.Kind() {
	case reflect.String:
		if raw.Kind() != '"' {
			return notA(at, "text")
		}
		to.SetString(text)
	case reflect.Bool:
		if text != "true" && text != "false" {
			return notA(at, "true or false")
		}
		to.SetBool(text == "true")
	case reflect.Int:
		n, err := strconv.Atoi(text)
		if err != nil {
			return notA(at, "a whole number")
		}
		to.SetInt(int64(n))
	default:
		// A field of a new kind has to be read here. Passed over, it would be
		// left empty and the call would do something else than it was asked.
		return refuse("%s is a field this server cannot read.", at)
	}
	return nil
}

// fillList takes a list, and one text as the list of it. Models write an address
// that way now and then, and it can only mean one thing.
func fillList(to reflect.Value, raw jsontext.Value, at string) error {
	var items []jsontext.Value
	if raw.Kind() == '"' {
		items = []jsontext.Value{raw}
	} else if raw.Kind() != '[' || json.Unmarshal(raw, &items) != nil {
		return notA(at, "a list")
	}
	to.Set(reflect.MakeSlice(to.Type(), len(items), len(items)))
	for i, item := range items {
		if err := fill(to.Index(i), item, fmt.Sprintf("%s[%d]", at, i)); err != nil {
			return err
		}
	}
	return nil
}

func fillMap(to reflect.Value, raw jsontext.Value, at string) error {
	var items map[string]jsontext.Value
	if raw.Kind() != '{' || json.Unmarshal(raw, &items) != nil {
		return notA(at, "an object")
	}
	to.Set(reflect.MakeMapWithSize(to.Type(), len(items)))
	for name, item := range items {
		value := reflect.New(to.Type().Elem()).Elem()
		if err := fill(value, item, at+"."+protocol.Clean(name, 64)); err != nil {
			return err
		}
		to.SetMapIndex(reflect.ValueOf(name), value)
	}
	return nil
}

func fillStruct(to reflect.Value, raw jsontext.Value) error {
	var given map[string]jsontext.Value
	// An app may leave the arguments out of a call that needs none.
	if len(raw) > 0 && (raw.Kind() != '{' || json.Unmarshal(raw, &given) != nil) {
		return notA("the call", "an object")
	}
	fields := fieldsOf(to.Type())
	names := make([]string, 0, len(fields))
	for _, f := range fields {
		names = append(names, f.name)
	}
	for _, name := range slices.Sorted(maps.Keys(given)) {
		if !slices.Contains(names, name) {
			return refuse("The call has no field %q. It takes: %s.", protocol.Clean(name, 64), cmp.Or(strings.Join(names, ", "), "nothing"))
		}
	}
	for _, f := range fields {
		if err := fillField(to.FieldByIndex(f.index), f, given[f.name], f.name); err != nil {
			return err
		}
	}
	return nil
}

// fillField fills in one field. A value of null is the same as none.
func fillField(to reflect.Value, f field, value jsontext.Value, at string) error {
	if value == nil || value.Kind() == 'n' {
		if f.need {
			return refuse("%s is missing: %s", at, f.says)
		}
		return nil
	}
	if err := fill(to, value, at); err != nil {
		return err
	}
	switch {
	case len(f.one) > 0 && !slices.Contains(f.one, to.String()):
		return refuse("%s is %q and takes one of: %s.", at, protocol.Clean(to.String(), 64), strings.Join(f.one, ", "))
	case to.Kind() == reflect.Int && (to.Int() < 1 || to.Int() > int64(f.most)):
		return refuse("%s is %d and takes a number from 1 to %d.", at, to.Int(), f.most)
	case to.Kind() == reflect.Slice && f.most > 0 && to.Len() > f.most:
		return refuse("%s holds %d and takes at most %d at a time.", at, to.Len(), f.most)
	}
	return nil
}

// looseText is a text, a number or a switch as the text a person would type. A
// number that is whole loses its fraction of zero.
func looseText(raw jsontext.Value) (string, bool) {
	switch raw.Kind() {
	case '"':
		var s string
		err := json.Unmarshal(raw, &s)
		return s, err == nil
	case 't', 'f':
		return string(raw), true
	case '0':
		return plain(string(raw)), true
	default:
		return "", false
	}
}

// longestWhole is the most digits a number is written out to.
const longestWhole = 18

// plain is a JSON number as its digits when it is a whole one, so 20480.0 and
// 2.048e4 are 20480, and the way it came when it is not.
//
// Worked out on the digits themselves. A float64 in between is the nearest
// number it can hold, which makes 1 of 0.99999999999999999 and 0 of 1e-4000.
func plain(number string) string {
	mantissa, power, _ := strings.Cut(strings.ToLower(number), "e")
	units, fraction, _ := strings.Cut(strings.TrimPrefix(mantissa, "-"), ".")
	digits := strings.TrimLeft(units+fraction, "0")
	if digits == "" {
		return "0"
	}
	exponent := 0
	if power != "" {
		var err error
		// Three digits are enough for any number that is written out, and a
		// longer power would not fit the arithmetic below.
		if exponent, err = strconv.Atoi(power); err != nil || len(power) > 4 {
			return number
		}
	}
	short := strings.TrimRight(digits, "0")
	zeros := exponent - len(fraction) + len(digits) - len(short)
	if zeros < 0 || len(short)+zeros > longestWhole {
		return number
	}
	sign := ""
	if mantissa[0] == '-' {
		sign = "-"
	}
	return sign + short + strings.Repeat("0", zeros)
}

func notA(at, what string) error { return refuse("%s must be %s.", at, what) }
