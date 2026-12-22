package pl

import (
	"fmt"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// KRS is the number an entry has in the Polish National Court Register, which
// holds companies, associations and foundations.
//
// # Where the shape comes from
//
// The regulation of the Minister of Justice on keeping the register (Journal
// of Laws of 2026, item 649) gives the number ten characters in annex 2, point
// 21, and the schema the Ministry of Finance publishes for tax forms writes the
// same as ten digits. Both were read on 2026-12-22.
//
// # Why there is no check digit
//
// The same point of the annex names a check number for the number of a court
// case and none for this one. It was measured as well: on 2026-12-22 the
// register had an entry under every number from 0001215010 to 0001215019, so
// the last digit takes all ten values after the same nine and is worked out
// from nothing.
//
// # Which numbers are written, and what is not claimed about them
//
// The register gives its numbers in order. The highest one in its bulletin of
// 2026-12-18 was 0001286592, about three hundred further than the day before.
// This provider draws from 0005000000 to 0009999999, which at that pace the
// register reaches in decades, so a number written here is not the number of a
// company today.
//
// 🔴 That is not a reserved range, and none is declared. No source sets those
// numbers aside, and the register will give them out one day. Drawing them is a
// choice this project made, which is why a surface goes on saying that nothing
// marks the value as one never issued.
type KRS struct{}

// Contract checks. There is deliberately no CheckDigited and no RangeAware, for
// the reasons given above.
var (
	_ provider.Provider = KRS{}
	_ provider.Shaped   = KRS{}
)

const (
	// krsLength is how many digits every number has, noughts in front included.
	krsLength = 10
	// krsFirstDrawn is the lowest number this provider writes and krsDrawn is
	// how many it chooses from, up to 0009999999.
	krsFirstDrawn = 5_000_000
	krsDrawn      = 5_000_000
	// krsReached is the opening every number has until the register passes
	// 0009999999.
	krsReached = "000"
	// krsHighest is the highest number in the bulletin of the day krsReadOn
	// names. Both are what a refusal tells a person, so that they can judge how
	// old the answer is.
	krsHighest = "0001286592"
	krsReadOn  = "2026-12-18"
)

// ID names this provider. The country prefix is ISO 3166-1 alpha-2, because a
// provider belongs to a country rather than to a language.
func (KRS) ID() string { return "PL.krs" }

// Capabilities are none. The number carries no check digit, no date and no
// gender, and no block of it is set aside.
func (KRS) Capabilities() []capability.Name { return nil }

// Masks is the one form, ten digits.
func (KRS) Masks() []string { return []string{strings.Repeat(string(provider.MaskDigit), krsLength)} }

// Generate draws one number the register has not reached.
//
// The agreement is not read, because the number says nothing about the entity
// that a neighbouring column could agree with.
func (KRS) Generate(req provider.Request) (string, error) {
	at := req.At
	at.Purpose += ":krs"
	return fmt.Sprintf("%0*d", krsLength, krsFirstDrawn+req.Source.IntN(at, krsDrawn)), nil
}

// Validate answers whether a value can be a number of the register.
//
// Three answers. A value that is not ten digits is wrong, and so are ten
// noughts, which the register itself refuses as a question rather than answering
// that no such entry exists. A number opening with three noughts is right.
// Anything higher has the shape and is far past every number given out, so it is
// passed over: calling it right would approve a tax number typed into the wrong
// field, and calling it wrong would claim a rule nobody wrote.
func (KRS) Validate(value string) provider.Verdict {
	switch {
	case value == "":
		return provider.Invalid("an empty value is not a KRS number")
	case len(value) != krsLength || strings.Trim(value, "0123456789") != "":
		return provider.Invalid(fmt.Sprintf(
			"%s is not ten digits, and a KRS number is, with noughts in front, such as 0000123456",
			provider.Show(value)))
	case strings.Trim(value, "0") == "":
		return provider.Invalid("ten noughts are not a KRS number, because the register numbers its entries from one")
	case !strings.HasPrefix(value, krsReached):
		return provider.Unsupported(fmt.Sprintf(
			"%s is ten digits, and the register gives its numbers in order and had reached %s on %s. "+
				"A number this high belongs to no entry yet, so it is passed over rather than called right or wrong",
			provider.Show(value), krsHighest, krsReadOn))
	}
	return provider.Valid()
}
