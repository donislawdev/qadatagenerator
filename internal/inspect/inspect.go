// Package inspect is the mode that takes a value somebody brought, or a list of
// them, and says of each whether it is correct, why not, and what it is made of
// (DEC-379).
//
// # Why a mode of its own and not a corner of the corruption mode
//
// The corruption mode reads a column to damage it and needs one scheme for the
// whole column, refusing to guess. A person holding a list from a chat
// assistant needs an answer for every value, including the one that is not what
// the rest are, and the answer is the product rather than a step towards one.
// Both surfaces run this package, so the command line and the window cannot
// read the same value two ways.
//
// # What this does not do
//
// It checks how a value is written and whether its arithmetic holds. It never
// asks a register whether the number was issued, because nothing in this tool
// reaches outside the machine (rule 8 of the handbook), and each surface says
// so beside every answer.
package inspect

import (
	"slices"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// Outcome is the answer about one value.
type Outcome int

const (
	// Unrecognised is a value no scheme of this build accepts, fits or
	// recognises. It is the zero value on purpose: an answer nobody filled in
	// fails rather than passes.
	Unrecognised Outcome = iota
	// Valid is a value its scheme accepts.
	Valid
	// Invalid is a value that breaks a rule of the scheme it was read as.
	Invalid
	// Unchecked is a form of a scheme this build recognises and does not
	// check (provider.Verdict.Unsupported), neither approved nor faulted.
	Unchecked
	// Ambiguous is a value read as several schemes that disagree about it,
	// such as nine digits that are a correct social security number and a
	// statistical number with a wrong check digit. Naming the kind settles it.
	Ambiguous

	// outcomesEnd is not an outcome. It stands after the last one so that
	// Outcomes counts up to it rather than keeping a second list.
	outcomesEnd
)

// Outcomes is every answer this mode can give, so that each surface can be held
// to having words for all of them.
func Outcomes() []Outcome {
	all := make([]Outcome, 0, int(outcomesEnd))
	for outcome := Unrecognised; outcome < outcomesEnd; outcome++ {
		all = append(all, outcome)
	}
	return all
}

// Fails says whether this answer makes the request fail. A value the scheme
// recognises and does not check does not, for the reason a soft difference in
// verify does not: nothing was found wrong with it, and calling it wrong would
// be a claim nobody checked (DEC-379).
func (o Outcome) Fails() bool {
	return o == Invalid || o == Unrecognised || o == Ambiguous
}

// Basis is how the scheme a value was read as was chosen.
type Basis int

const (
	// ByReadings is a value read as every scheme that accepts it or that it
	// fits, because nothing settled it, or as none.
	ByReadings Basis = iota
	// ByName is a value read as the kind the request named.
	ByName
	// ByValue is a value one scheme with a check digit accepts, or one a
	// scheme without one accepts while it fits no scheme with one.
	ByValue
	// ByList is a value read as the kind most of the list has.
	ByList
)

// Reading is one scheme a value was read as, and what that scheme says of it.
type Reading struct {
	// Kind is the generator behind the scheme, the name --kind takes and the
	// command line and the window call the kind by.
	Kind string
	// Scheme is the identifier of the scheme, such as PL.pesel.
	Scheme string
	// Verdict is what the scheme says of the value.
	Verdict provider.Verdict
	// CheckDigitOnly says the value is wrong in its check digits and nothing
	// else, PROVEN rather than read off the reason: recomputing them gives a
	// value the scheme accepts.
	CheckDigitOnly bool
}

// Outcome is the answer this one reading gives.
func (r Reading) Outcome() Outcome {
	switch {
	case r.Verdict.Valid:
		return Valid
	case r.Verdict.Unsupported:
		return Unchecked
	}
	return Invalid
}

// Answer is everything said about one value.
type Answer struct {
	// Value is the value as it was handed in.
	Value string
	// Outcome is the answer, agreed by every reading or Ambiguous.
	Outcome Outcome
	// Basis is how the readings were chosen.
	Basis Basis
	// Readings are the schemes the value was read as, by kind. Empty for an
	// unrecognised value.
	Readings []Reading
	// ApartFromList is the kind of the list when this value settled itself
	// as another kind, so that a surface can say the value is not what the
	// rest are. Empty otherwise.
	ApartFromList string
}

// CheckDigitOnly says this value is invalid and every reading proved that only
// its check digits are wrong.
func (a Answer) CheckDigitOnly() bool {
	if a.Outcome != Invalid || len(a.Readings) == 0 {
		return false
	}
	for _, reading := range a.Readings {
		if !reading.CheckDigitOnly {
			return false
		}
	}
	return true
}

// Request is what one inspection is asked.
type Request struct {
	// Values are the values, one each. A surface reading pasted text turns
	// it into these with Lines.
	Values []string
	// Kind names the kind every value is read as, one of Checkable. Empty
	// lets each value and the list decide.
	Kind string
}

// Result is the answer to one request.
type Result struct {
	// Answers are one per value, in the order the values came.
	Answers []Answer
	// ListKind is the kind most of the values are, which a value nothing else
	// settled was read as. Empty when the list has none or a kind was named.
	ListKind string
}

// Summary counts the answers of a result.
type Summary struct {
	Total, Valid, Invalid, CheckDigitOnly, Unchecked, Unrecognised, Ambiguous int
}

// Summary counts the answers. CheckDigitOnly is the part of Invalid whose only
// fault was proven to be the check digits.
func (r Result) Summary() Summary {
	sum := Summary{Total: len(r.Answers)}
	for _, answer := range r.Answers {
		switch answer.Outcome {
		case Valid:
			sum.Valid++
		case Invalid:
			sum.Invalid++
			if answer.CheckDigitOnly() {
				sum.CheckDigitOnly++
			}
		case Unchecked:
			sum.Unchecked++
		case Ambiguous:
			sum.Ambiguous++
		default:
			sum.Unrecognised++
		}
	}
	return sum
}

// Fails says whether any answer makes the request fail.
func (r Result) Fails() bool {
	return slices.ContainsFunc(r.Answers, func(a Answer) bool { return a.Outcome.Fails() })
}

// scheme is one numbering scheme as this mode uses it: the provider, the kind
// that names it, and whether it carries a check digit, which is what makes its
// acceptance evidence.
type scheme struct {
	provider.Provider
	kind   string
	strong bool
}

// schemes are every scheme of this build with the kind that names it, sorted by
// kind so that every answer lists its readings in one order.
//
// # Why the kind is the generator
//
// Because that is the name a person already knows from quick and from a
// recipe, and the one --kind takes. Each scheme of this build is behind one
// generator. Were a second generator to share one, the first name in order
// would name it, and --kind would still take both.
func schemes() []scheme {
	source := values.New("", "")
	var all []scheme
	seen := map[string]bool{}
	for _, generator := range source.Names() {
		id, behind := source.ProviderOf(generator)
		if !behind || seen[id] {
			continue
		}
		seen[id] = true
		found, _ := source.ProviderNamed(id)
		all = append(all, scheme{
			Provider: found,
			kind:     generator,
			strong:   slices.Contains(found.Capabilities(), capability.IdentifierCheckDigit),
		})
	}
	return all
}

// Checkable are the kinds a value can be read as, the names --kind takes:
// every generator with a scheme behind it.
func Checkable() []string {
	source := values.New("", "")
	var kinds []string
	for _, generator := range source.Names() {
		if _, behind := source.ProviderOf(generator); behind {
			kinds = append(kinds, generator)
		}
	}
	return kinds
}

// Check says whether a request can be answered at all, before any value is
// read. A surface asks it to disable its action or to refuse, and Inspect asks
// it again.
func Check(req Request) Refusal {
	if req.Kind != "" {
		source := values.New("", "")
		if !source.Known(req.Kind) {
			return Refusal{Kind: UnknownKind, Value: req.Kind, Allowed: Checkable()}
		}
		if _, behind := source.ProviderOf(req.Kind); !behind {
			return Refusal{Kind: KindWithoutScheme, Value: req.Kind, Allowed: Checkable()}
		}
	}
	switch {
	case len(req.Values) == 0:
		return Refusal{Kind: NoValues}
	case len(req.Values) > MaxValues:
		return Refusal{Kind: TooMany, Limit: MaxValues}
	}
	return Refusal{}
}

// Inspect answers every value of the request.
//
// # How a value finds its scheme when none is named
//
// The rules are DEC-379 as corrected while this was written. In short: a scheme
// with a check digit accepting the value settles it (the narrowest, where one
// lies inside the others). A scheme without one settles it only when the value
// fits no scheme with one, because a social security number has no check digit
// and takes almost any nine digits, as a statistical number and a routing
// number also are. A value nothing settled is read as the kind of the list, and
// without one as every scheme it fits, which may disagree.
//
// # Why two passes
//
// Because the kind of the list is a count over every value, and keeping every
// verdict of every scheme for the second pass would hold a hundred thousand
// values times sixteen reasons in memory. The first pass keeps which schemes
// accept each value, a few bits, and the second asks again only what it needs.
func Inspect(req Request) (Result, Refusal) {
	if refused := Check(req); refused.Refused() {
		return Result{}, refused
	}
	all := schemes()
	if req.Kind != "" {
		named := all[slices.IndexFunc(all, func(s scheme) bool { return s.kind == req.Kind })]
		answers := make([]Answer, len(req.Values))
		for i, value := range req.Values {
			answers[i] = settled(value, named, ByName)
		}
		return Result{Answers: answers}, Refusal{}
	}
	accepted := make([][]int, len(req.Values))
	for i, value := range req.Values {
		for at, each := range all {
			if each.Validate(value).Valid {
				accepted[i] = append(accepted[i], at)
			}
		}
	}
	list, hasList := listKind(all, accepted)
	result := Result{Answers: make([]Answer, len(req.Values))}
	if hasList {
		result.ListKind = list.kind
	}
	for i, value := range req.Values {
		result.Answers[i] = answer(value, all, accepted[i], list, hasList)
	}
	return result, Refusal{}
}

// answer reads one value when no kind was named, given which schemes accept it.
func answer(value string, all []scheme, accepted []int, list scheme, hasList bool) Answer {
	if own, found := ownKind(value, all, accepted); found {
		return apart(settled(value, own, ByValue), list, hasList)
	}
	if hasList {
		return settled(value, list, ByList)
	}
	readings := everyReading(value, all, accepted)
	return Answer{Value: value, Outcome: agreed(readings), Basis: ByReadings, Readings: readings}
}

// ownKind is the one scheme a value settles by itself, or none: the one with a
// check digit that accepts it, or the one without, as long as no scheme with one
// accepts it or is a check digit away from accepting it.
//
// Having the shape of a scheme with a check digit is not enough to stand in the
// way. A KRS number is ten digits, and so is a tax number, and a KRS number
// opens with noughts, which no tax number does whatever its last digit is.
func ownKind(value string, all []scheme, accepted []int) (scheme, bool) {
	var strong, weak []scheme
	for _, at := range accepted {
		if all[at].strong {
			strong = append(strong, all[at])
		} else {
			weak = append(weak, all[at])
		}
	}
	if one, found := pick(strong); found {
		return one, true
	}
	if len(strong) > 0 || slices.ContainsFunc(all, func(s scheme) bool { return s.strong && checkDigitOnly(s, value) }) {
		return scheme{}, false
	}
	return pick(weak)
}

// everyReading is what each scheme that accepts a value or has its shape says of
// it, and without any, what those that recognise it unchecked say.
//
// A scheme with no check digit that passes the value over is left out of the
// first round. All it has to go on is the shape, and it would stand beside a tax
// number with a wrong check digit saying that ten digits might be a KRS number
// one day.
func everyReading(value string, all []scheme, accepted []int) []Reading {
	var readings []Reading
	for at, each := range all {
		if slices.Contains(accepted, at) || fits(each, value) {
			if reading := read(value, each); each.strong || !reading.Verdict.Unsupported {
				readings = append(readings, reading)
			}
		}
	}
	if len(readings) > 0 {
		return readings
	}
	for _, each := range all {
		if verdict := each.Validate(value); verdict.Unsupported {
			readings = append(readings, Reading{Kind: each.kind, Scheme: each.ID(), Verdict: verdict})
		}
	}
	return readings
}

// settled is a value read as one scheme.
func settled(value string, one scheme, basis Basis) Answer {
	reading := read(value, one)
	return Answer{Value: value, Outcome: reading.Outcome(), Basis: basis, Readings: []Reading{reading}}
}

// apart marks a value that settled itself as a kind other than the list's.
func apart(settled Answer, list scheme, hasList bool) Answer {
	if hasList && settled.Readings[0].Kind != list.kind {
		settled.ApartFromList = list.kind
	}
	return settled
}

// read is what one scheme says of a value, with the check digits proven or not.
func read(value string, one scheme) Reading {
	verdict := one.Validate(value)
	reading := Reading{Kind: one.kind, Scheme: one.ID(), Verdict: verdict}
	if !verdict.Valid && !verdict.Unsupported {
		reading.CheckDigitOnly = checkDigitOnly(one, value)
	}
	return reading
}

// agreed is the outcome every reading gives, Ambiguous when they differ and
// Unrecognised when there are none.
func agreed(readings []Reading) Outcome {
	if len(readings) == 0 {
		return Unrecognised
	}
	first := readings[0].Outcome()
	for _, reading := range readings[1:] {
		if reading.Outcome() != first {
			return Ambiguous
		}
	}
	return first
}

// pick is the one scheme of those given, or the one that lies inside every
// other (provider.Narrowest), or none.
func pick(given []scheme) (scheme, bool) {
	switch len(given) {
	case 0:
		return scheme{}, false
	case 1:
		return given[0], true
	}
	providers := make([]provider.Provider, len(given))
	for i, each := range given {
		providers[i] = each.Provider
	}
	narrowest, found := provider.Narrowest(providers)
	if !found {
		return scheme{}, false
	}
	return given[slices.IndexFunc(given, func(s scheme) bool { return s.ID() == narrowest.ID() })], true
}

// listKind is the scheme with a check digit that accepts the most values, when
// it accepts at least half of them. A tie at the top goes to the narrowest of
// the tied, and without one the list has no kind.
//
// # Why only schemes with a check digit, and only what they accept
//
// Because acceptance by a scheme without one is no evidence: a list of broken
// statistical numbers is mostly valid social security numbers. And a form a
// scheme recognises without checking is no evidence either, because the
// payment card recognises every string of up to nineteen digits that way, and
// counted as acceptance it would be the kind of every list of digits.
func listKind(all []scheme, accepted [][]int) (scheme, bool) {
	counts := make([]int, len(all))
	for _, value := range accepted {
		for _, at := range value {
			counts[at]++
		}
	}
	best := 0
	for at, count := range counts {
		if all[at].strong {
			best = max(best, count)
		}
	}
	if best == 0 || best*2 < len(accepted) {
		return scheme{}, false
	}
	var top []scheme
	for at, count := range counts {
		if all[at].strong && count == best {
			top = append(top, all[at])
		}
	}
	return pick(top)
}

// fits says whether a value has the form of a scheme, whatever is wrong with
// it: the shape of one of its masks, the same shape once spaces are taken out,
// or wrong only in its check digits.
//
// # Why three ways
//
// A mask describes what this build writes, and people write the same values
// otherwise. An account number comes in groups of four and the identity card
// with a space after its series, so the shape is asked again without spaces. A
// tax number comes with dashes in three patterns, and taking dashes out would
// make 123-45-6789, a social security number, the shape of nine digits. So a
// value of a scheme with a check digit also fits it when recomputing the check
// digits makes it correct, which proves it is that scheme with one wrong digit.
func fits(one scheme, value string) bool {
	if shaped, saysSo := one.Provider.(provider.Shaped); saysSo {
		bare := strings.ReplaceAll(value, " ", "")
		for _, mask := range shaped.Masks() {
			if provider.ShapedLike(mask, value) || provider.ShapedLike(mask, bare) {
				return true
			}
		}
	}
	return checkDigitOnly(one, value)
}

// checkDigitOnly says recomputing the check digits of a value gives one the
// scheme accepts, which proves the check digits were the only thing wrong.
//
// The scheme is asked first where the check digits of the value stand, because
// a value it cannot find them in is not one recomputing could correct, and the
// question costs a parse where recomputing costs a parse, a new value and a
// verdict with its reason. Measured 2026-12-15: recomputing for every scheme
// was a quarter of the time of a hundred thousand values.
func checkDigitOnly(one scheme, value string) bool {
	digited, carries := one.Provider.(provider.CheckDigited)
	if !carries {
		return false
	}
	if at, long := digited.CheckDigits(value); !long || len(at) == 0 {
		return false
	}
	fixed, err := digited.WithCheckDigits(value)
	return err == nil && fixed != value && one.Validate(fixed).Valid
}

// Breakdown is what one value is made of under the one scheme it was read as.
type Breakdown struct {
	// Kind is the kind the value was read as.
	Kind string
	// Parts are its stretches, for a scheme that names them, in order.
	Parts []provider.Part
	// CheckDigits are where its check digits stand and what they are, for a
	// scheme that carries them.
	CheckDigits CheckDigits
	// BirthDate is the date the value carries, for a scheme that encodes one
	// and a value it can be read from.
	BirthDate    provider.Date
	HasBirthDate bool
	// Gender is the gender the value carries, empty for a scheme that encodes
	// none or a value it cannot be read from.
	Gender provider.Gender
	// Harbour is whether this value could belong to somebody. Asked only of a
	// valid value: of a broken one there is nothing to claim (DEC-379).
	Harbour      quick.Harbour
	HarbourAsked bool
}

// CheckDigits are the check digits of one value.
type CheckDigits struct {
	// At are their byte offsets into the value, empty for a scheme without
	// them or a value too short to have them.
	At []int
	// Written are the characters at those offsets, in order.
	Written string
	// Correct are the characters the rest of the value calls for there,
	// empty when they cannot be worked out.
	Correct string
}

// Break says what one value is made of. Only an answer read as exactly one
// scheme has a breakdown, because parts of two schemes at once would be two
// answers drawn over one value.
func Break(answer Answer) (Breakdown, bool) {
	if len(answer.Readings) != 1 {
		return Breakdown{}, false
	}
	reading := answer.Readings[0]
	all := schemes()
	at := slices.IndexFunc(all, func(s scheme) bool { return s.kind == reading.Kind })
	if at < 0 {
		return Breakdown{}, false
	}
	one, value := all[at], answer.Value
	broken := Breakdown{Kind: reading.Kind}
	if parted, saysSo := one.Provider.(provider.Parted); saysSo {
		broken.Parts, _ = parted.Parts(value)
	}
	broken.CheckDigits = checkDigitsOf(one, value)
	if dated, saysSo := one.Provider.(provider.DateEncoder); saysSo {
		broken.BirthDate, broken.HasBirthDate = dated.EncodedDate(value)
	}
	if gendered, saysSo := one.Provider.(provider.GenderEncoder); saysSo {
		if gender, read := gendered.EncodedGender(value); read && gender != provider.Unknown {
			broken.Gender = gender
		}
	}
	if reading.Verdict.Valid {
		broken.Harbour, broken.HarbourAsked = harbourOf(one, value), true
	}
	return broken, true
}

// checkDigitsOf reads the check digits of a value and what they should be.
func checkDigitsOf(one scheme, value string) CheckDigits {
	digited, carries := one.Provider.(provider.CheckDigited)
	if !carries {
		return CheckDigits{}
	}
	at, long := digited.CheckDigits(value)
	if !long || len(at) == 0 || slices.ContainsFunc(at, func(i int) bool { return i < 0 || i >= len(value) }) {
		return CheckDigits{}
	}
	found := CheckDigits{At: at}
	var written, correct strings.Builder
	for _, i := range at {
		written.WriteByte(value[i])
	}
	found.Written = written.String()
	if fixed, err := digited.WithCheckDigits(value); err == nil && len(fixed) == len(value) {
		for _, i := range at {
			correct.WriteByte(fixed[i])
		}
		found.Correct = correct.String()
	}
	return found
}

// harbourOf is whether this value could belong to somebody, read from the value
// where the scheme can say it of one value and from the scheme where the
// answer is true of all of them. The order is quick.Description.Harbour's.
func harbourOf(one scheme, value string) quick.Harbour {
	if unissued, saysSo := one.Provider.(provider.Unissued); saysSo && unissued.Unissued() {
		return quick.HarbourUnissued
	}
	if ranged, saysSo := one.Provider.(provider.RangeAware); saysSo && ranged.InReservedRange(value) {
		return quick.HarbourReserved
	}
	if tested, saysSo := one.Provider.(provider.TestForm); saysSo && tested.InTestForm(value) {
		return quick.HarbourTestOnly
	}
	if public, saysSo := one.Provider.(provider.Public); saysSo && public.Public() {
		return quick.HarbourPublic
	}
	return quick.HarbourNone
}
