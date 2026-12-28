package values

import (
	"fmt"
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// A stock keeping unit: the code a shop or a warehouse gives one product
// (DEC-363, point 12 of the owner's plan).
//
// # Why its shape is a setting
//
// No standard says what one looks like. Each system that keeps stock chooses
// its own, from three letters and five digits to eight letters and digits in a
// row, so the owner asked for a default and a way to write your own. The
// default gives ABC-12345, and the pattern setting takes any other shape in the
// language of pattern.go.
//
// # What it is not
//
// Anybody's. The values are drawn, so one may match a code a real shop uses,
// and there is nothing to check that against. A SKU names a product rather
// than a person, so there is nobody to protect from it.

// skuPattern is the setting a SKU takes, with the shape of a SKU nobody
// described.
var skuPattern = setting{name: SettingPattern, kind: SettingText, fallback: "???-#####",
	check: checkPattern, longest: LongestPattern, takes: patternTakes}

// sku draws one SKU in the pattern the request gave, or the default one.
func (s Source) sku(req generate.Request) (string, error) {
	text, err := skuPattern.valueIn(req)
	if err != nil {
		return "", err
	}
	if err := patternFits(text, req); err != nil {
		return "", err
	}
	return drawPattern(s, req, text), nil
}

// patternFits refuses a pattern longer than the field holds. Every value of a
// pattern is as long as the pattern, so there is no shorter one to choose.
func patternFits(text string, req generate.Request) error {
	if !req.HasMaxLength || len(text) <= req.MaxLength {
		return nil
	}
	return fault.New(fault.Config, fmt.Sprintf(
		"every value of the pattern %s is %d characters long, and %s accepts %d",
		strconv.Quote(text), len(text), req.At.Field, req.MaxLength)).
		DoInstead("raise max_length to " + strconv.Itoa(len(text)) + " or more, or write a shorter pattern")
}

// skuDomain is every SKU of the pattern the request gave, so a unique column
// knows how many there are before a row is written. A pattern that is refused,
// or one longer than the field, has none, and the plan then refuses the column
// with the sentence the draw would refuse it with.
func skuDomain(req generate.Request) (generate.Domain, bool) {
	text, err := skuPattern.valueIn(req)
	if err != nil || patternFits(text, req) != nil {
		return generate.Domain{Key: SKU}, true
	}
	return patternDomain(SKU+":"+text, text)
}
