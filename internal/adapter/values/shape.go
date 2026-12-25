package values

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
)

// ShapeOf says what the values of a field are, for a table made to hold them
// (DEC-341).
//
// # Where each answer comes from
//
// The kind is the one the values are made as: the type a generator gives, or
// the type the recipe wrote, with a UUID told apart from the other identifiers
// because a database has a type of its own for it. A number is as wide as the
// longest one the field can hold: for a list, the longest on the list, and
// otherwise the longer end of the range the run draws from, which is the span
// the draw itself uses, so the table and the values cannot disagree about it.
//
// A field the plan refuses never reaches a table, and the answer for it is the
// widest number this build draws rather than a failure, so that this question
// never has to be asked in a particular order with the others.
func (s Source) ShapeOf(req generate.Request) generate.Shape {
	kind := req.Type
	if req.Generator != "" {
		kind = producers[req.Generator].fieldType
	}
	if format := s.DateFormatOf(req); counted(format) {
		return generate.Shape{Kind: generate.ShapeInteger, Digits: momentKinds[filling(req)].digitsIn(s, req)}
	} else if shape, stored := storedAs[format]; stored {
		return shape
	}
	switch {
	case req.Generator == UUID || req.Type == TypeUUID:
		return generate.Shape{Kind: generate.ShapeUUID}
	case kind == TypeInteger, kind == TypeDecimal:
		return numberShape(req, kind)
	case kind == TypeBoolean:
		return generate.Shape{Kind: generate.ShapeBoolean}
	}
	return generate.Shape{Kind: generate.ShapeText}
}

// storedAs are the formats a database reads as the date or the time they are,
// whatever its settings, by the format.
//
// Every other one is text, so the value in the table is the value in the file
// and in the manifest. A database that takes 12/31/2026 only under American
// settings, or reads 14 as fourteen seconds, would change it or refuse it
// (measured on 2026-12-23 against the databases this build writes for).
var storedAs = map[string]generate.Shape{
	"YYYY-MM-DD":               {Kind: generate.ShapeDate},
	"HH:mm":                    {Kind: generate.ShapeTime},
	"HH:mm:ss":                 {Kind: generate.ShapeTime},
	"HH:mm:ss.SSS":             {Kind: generate.ShapeTime, Places: millis},
	"YYYY-MM-DD HH:mm:ss":      {Kind: generate.ShapeDateTime},
	"YYYY-MM-DD HH:mm:ss.SSS":  {Kind: generate.ShapeDateTime, Places: millis},
	"YYYY-MM-DDTHH:mm:ss":      {Kind: generate.ShapeDateTime, Lettered: true},
	"YYYY-MM-DDTHH:mm:ss.SSS":  {Kind: generate.ShapeDateTime, Lettered: true, Places: millis},
	"YYYY-MM-DDTHH:mm:ssZ":     {Kind: generate.ShapeInstant},
	"YYYY-MM-DDTHH:mm:ss.SSSZ": {Kind: generate.ShapeInstant, Places: millis},
}

// millis is how many digits of a second a format with SSS writes.
const millis = 3

// numberShape is the shape of a field of whole numbers or decimals.
func numberShape(req generate.Request, kind string) generate.Shape {
	shape := generate.Shape{Kind: generate.ShapeInteger}
	if kind == TypeDecimal {
		shape.Kind, shape.Places = generate.ShapeDecimal, decimalPlaces
	}
	if req.Type != kind {
		// No generator gives numbers today, and a range belongs to a field
		// described by type alone, so a generator that does is answered with
		// the widest number rather than with the range of a field it is not.
		shape.Digits = widestDrawn - shape.Places
		return shape
	}
	if len(req.Values) > 0 {
		shape.Places = 0
		// A list is checked against its type before a run (Accepts), so every
		// entry is digits with at most one point.
		for _, value := range req.Values {
			whole, fraction, _ := strings.Cut(strings.TrimPrefix(value, "-"), ".")
			shape.Digits = max(shape.Digits, len(whole))
			if shape.Kind == generate.ShapeDecimal {
				shape.Places = max(shape.Places, len(fraction))
			}
		}
		return shape
	}
	drawn, err := spanOf(req)
	if err != nil {
		shape.Digits = widestDrawn - shape.Places
		return shape
	}
	for _, end := range []int64{drawn.low, drawn.high} {
		whole, _, _ := strings.Cut(strings.TrimPrefix(drawn.text(end), "-"), ".")
		shape.Digits = max(shape.Digits, len(whole))
	}
	return shape
}
