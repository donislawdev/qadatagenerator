package pl

import (
	"fmt"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// IDCard is the number of the Polish identity card, the dowód osobisty.
//
// # Where the rules came from, and what no official text says
//
// The act on identity cards and the two regulations beneath it, on the pattern
// of the card and on its electronic layer, name a series and a number and say
// nothing about how either is built. They were read on 2026-12-08 for exactly
// that. The shape and the arithmetic here come from secondary descriptions,
// which agree with each other: three letters of the series, then six digits,
// the first of which is a check digit over the other eight characters. A letter
// counts as ten for A up to thirty five for Z, the weights are 7 3 1 on the
// letters and 7 3 1 7 3 on the five digits after the check digit, and the check
// digit is the weighted sum modulo ten.
//
// What makes that safe to build on is three specimen cards the state published
// itself, one on gov.pl and two in the register of identity documents kept by
// the Council of the European Union. Each number closes under these weights,
// which a random digit in that place does one time in ten, so three of them do
// it by chance one time in a thousand. The guard register says where each one
// is and why only the gov.pl number is kept in this repository.
//
// # What the scheme does not carry
//
// No date, no gender, nothing about the holder, so the check digit is the only
// capability claimed. No reserved range either: no text read sets a series
// aside, not even ZZC, which all three specimens use. Every well formed number could therefore be printed on a real card, which is
// the same position as the tax number and is answered the same way: a dataset
// carrying these has to be marked synthetic in its own metadata.
type IDCard struct{}

// Contract checks, so that a mismatch between what this provider claims and
// what it implements fails to compile rather than at run time.
var (
	_ provider.Provider     = IDCard{}
	_ provider.CheckDigited = IDCard{}
	_ provider.Shaped       = IDCard{}
)

const (
	// idCardSeriesLength is the three letters of the series, idCardLength the
	// whole number without a separator and idCardCheckPosition the index of
	// the check digit, which is the first digit rather than the last.
	idCardSeriesLength  = 3
	idCardLength        = 9
	idCardCheckPosition = idCardSeriesLength

	// idCardLetters is how many letters a place of the series is drawn from,
	// and idCardSeriesCodes how many series that makes.
	idCardLetters     = 26
	idCardSeriesCodes = idCardLetters * idCardLetters * idCardLetters
	// idCardSerialLength is the five digits after the check digit, drawn as
	// one number below idCardSerialCodes.
	idCardSerialLength = 5
	idCardSerialCodes  = 100000

	// idCardLetterValue is what the letter A counts as. Every later letter
	// counts one more, so Z counts thirty five.
	idCardLetterValue = 10
	// idCardModulus is the ten the weighted sum is divided by. Ten residues
	// fit ten digits, so unlike the tax number no body lacks a check digit.
	idCardModulus = 10

	// idCardSeparator is the one character the card itself prints between
	// the series and the number. All three specimens print it there.
	idCardSeparator = ' '
)

// idCardWeights are applied to the nine characters in order.
//
// The fourth weight is nought, which keeps the check digit out of its own sum
// the way the vehicle number does, so nothing has to remember to skip it.
var idCardWeights = [idCardLength]int{7, 3, 1, 0, 7, 3, 1, 7, 3}

// ID names this provider. The country prefix is ISO 3166-1 alpha-2, because a
// provider belongs to a country rather than to a language.
func (IDCard) ID() string { return "PL.id_card" }

// Masks are three letters for the series and six digits after it, written with
// no separator, which is the form this build produces. The form with a space
// after the series is read but never written, so it is not a mask.
func (IDCard) Masks() []string {
	return []string{strings.Repeat(string(provider.MaskLetter), idCardSeriesLength) +
		strings.Repeat(string(provider.MaskDigit), idCardLength-idCardSeriesLength)}
}

// Capabilities are what this provider brings. One, for the reasons the type
// comment gives for the absence of the others.
func (IDCard) Capabilities() []capability.Name {
	return []capability.Name{capability.IdentifierCheckDigit}
}

// Generate produces one identity card number for the place described by the
// request.
//
// The agreement is not read. The number says nothing about its holder, so there
// is nothing in it that could be made to agree with another column of the row.
//
// Two draws, the series and the five digits after the check digit, and the
// check digit is computed last. Every series of three letters is drawn, because
// no source says which ones are issued and narrowing on a guess would be a rule
// nobody can check.
func (IDCard) Generate(req provider.Request) (string, error) {
	draw := func(purpose string, bound int64) int64 {
		return req.Source.IntN(seed.Coordinate{
			Entity:  req.At.Entity,
			Row:     req.At.Row,
			Field:   req.At.Field,
			Purpose: req.At.Purpose + purpose,
		}, bound)
	}

	var characters [idCardLength]byte
	series := draw(":id-card-series", idCardSeriesCodes)
	for at := idCardSeriesLength - 1; at >= 0; at-- {
		characters[at] = byte('A' + series%idCardLetters)
		series /= idCardLetters
	}
	serial := draw(":id-card-serial", idCardSerialCodes)
	for place := 0; place < idCardSerialLength; place++ {
		characters[idCardLength-1-place] = byte('0' + serial%10)
		serial /= 10
	}
	characters[idCardCheckPosition] = byte('0' + idCardCheckDigit(characters))
	return string(characters[:]), nil
}

// Validate answers whether a value is a correct identity card number.
//
// It is written from the rules of the scheme rather than from what Generate
// happens to produce. Checking a generator with its own arithmetic would make
// one mistake twice and let the two agree with each other.
func (IDCard) Validate(value string) provider.Verdict {
	parsed, ok := parseIDCard(value)
	if !ok {
		return provider.Invalid("a Polish identity card number is three capital letters and six digits, written ABC123456 or ABC 123456")
	}
	want := idCardCheckDigit(parsed.characters)
	if got := int(parsed.characters[idCardCheckPosition] - '0'); got != want {
		return provider.Invalid(fmt.Sprintf("the check digit is the first of the six digits, and it is %d where it should be %d", got, want))
	}
	return provider.Valid()
}

// CheckDigits says where the check digit sits, which is the fourth character, or
// the fifth when a space follows the series.
func (IDCard) CheckDigits(value string) ([]int, bool) {
	parsed, ok := parseIDCard(value)
	if !ok {
		return nil, false
	}
	if parsed.spaced {
		return []int{idCardCheckPosition + 1}, true
	}
	return []int{idCardCheckPosition}, true
}

// WithCheckDigits returns the value with its check digit recomputed, in the
// shape it arrived in.
//
// It refuses only a value that is not an identity card number at all. Every
// residue of ten is a digit, so every well formed body has a completion and a
// mutator that moved a character always gets a consistent value back.
func (IDCard) WithCheckDigits(value string) (string, error) {
	parsed, ok := parseIDCard(value)
	if !ok {
		return "", fmt.Errorf("id card: %s is not three capital letters and six digits", provider.Show(value))
	}
	parsed.characters[idCardCheckPosition] = byte('0' + idCardCheckDigit(parsed.characters))
	return parsed.String(), nil
}

// --- the arithmetic, kept in one place ---------------------------------------

// idCardCheckDigit computes the check digit over the other eight characters.
//
// The character standing at the check position is read and weighed by nought,
// so it may hold anything while a value is being built.
func idCardCheckDigit(characters [idCardLength]byte) int {
	sum := 0
	for at, weight := range idCardWeights {
		sum += idCardValueOf(characters[at]) * weight
	}
	return sum % idCardModulus
}

// idCardValueOf is what one character counts as. It is only ever handed a
// capital letter or a digit, because parsing and generation produce nothing
// else.
func idCardValueOf(symbol byte) int {
	if symbol >= 'A' && symbol <= 'Z' {
		return int(symbol-'A') + idCardLetterValue
	}
	return int(symbol - '0')
}

// --- the number, kept together with the shape it arrived in --------------------

// idCardValue is a parsed identity card number.
//
// It keeps whether a space stood after the series, so that a corruption hands
// back the shape it was given rather than a second change nobody asked for.
type idCardValue struct {
	characters [idCardLength]byte
	spaced     bool
}

// String writes the number out in the shape it arrived in.
func (v idCardValue) String() string {
	if !v.spaced {
		return string(v.characters[:])
	}
	return string(v.characters[:idCardSeriesLength]) + string(idCardSeparator) +
		string(v.characters[idCardSeriesLength:])
}

// parseIDCard reads the two accepted ways of writing the number and refuses
// everything else.
//
// Lower case letters are refused rather than folded. The card prints capitals,
// and a value that has been lower cased on its way into a file is a different
// value from the one on the card, which is worth reporting rather than hiding.
func parseIDCard(value string) (idCardValue, bool) {
	var parsed idCardValue
	switch len(value) {
	case idCardLength:
	case idCardLength + 1:
		if value[idCardSeriesLength] != idCardSeparator {
			return idCardValue{}, false
		}
		parsed.spaced = true
		value = value[:idCardSeriesLength] + value[idCardSeriesLength+1:]
	default:
		return idCardValue{}, false
	}
	for at := 0; at < idCardLength; at++ {
		symbol := value[at]
		letter := symbol >= 'A' && symbol <= 'Z'
		digit := symbol >= '0' && symbol <= '9'
		if (at < idCardSeriesLength && !letter) || (at >= idCardSeriesLength && !digit) {
			return idCardValue{}, false
		}
		parsed.characters[at] = symbol
	}
	return parsed, true
}
