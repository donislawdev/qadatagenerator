// Package provider is the contract a source of country bound values has to
// meet.
//
// It is the contract and not the implementations. The interface lives in the
// domain because the corruption engine calls it, and the implementations live
// under the adapters because they carry reference data and locale knowledge.
// That is the dependency rule applied to the one place the project promises
// to accept contributions.
//
// # Three duties, and a fourth that is easy to miss
//
// A provider produces a value, says whether a value is correct, and declares
// what it brings. The fourth duty is the reason the third exists: a mutator
// asks for capabilities, and a provider that claims one has to be able to
// answer the questions that capability implies. Claiming to encode a date and
// being unable to say where the date sits would make a mutator that cannot
// work but reports that it can.
//
// So a declared capability is checked against an implemented interface, in
// both directions, by a test. Declaring identifier.check-digit without
// implementing CheckDigited fails the build, and so does the reverse. This is
// the same closing of a loop that the catalog does between its entries and
// their implementations.
//
// # Ethics is a property of the provider, not of the caller
//
// Reserved and never assigned ranges are the default inside the provider,
// which is what makes skipping them a deliberate act rather than a forgotten
// flag. A value that could belong to a real person is not something a caller
// should have to remember to avoid.
package provider

import (
	"sort"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// Gender is what an identifier encodes, where it encodes one.
//
// It is deliberately a small closed set rather than free text. The values an
// identifier can carry are decided by the numbering scheme, not by the vocabulary
// of the recipe, and a provider has to be able to answer for all of them.
type Gender string

const (
	// Female and Male are the two values numbering schemes actually encode.
	Female Gender = "female"
	Male   Gender = "male"
	// Unknown is what a value decodes to when the scheme carries no gender
	// or the value is malformed. It is never a thing to generate.
	Unknown Gender = "unknown"
)

// genderSpellings is every way a recipe may write a gender.
//
// # Why a recipe is allowed more than two words
//
// A recipe is written by a person, and a column of test data is often copied
// out of a system that already had one. The digits are the codes of ISO 5218,
// which is how a great many databases store this: a tester exporting a column
// from one gets 1 and 2 rather than words, and refusing those would be refusing
// the most machine like input there is. The standard's 0 and 9, meaning not
// known and not applicable, are deliberately absent, because they say the value
// is unknown, which is not something a number encoding a sex can be made to
// agree with.
//
// Everything is compared after trimming and lowercasing, so Kobieta, KOBIETA
// and " k " are the same entry.
//
// 🔴 # Why this lives in the domain rather than beside the scheme that reads it
//
// It lived beside the PESEL until 2026-09-06, and being there is what made it
// half a rule. The scheme accepted eleven spellings while the generator of
// first names compared the bound value against the word female itself, so a
// recipe binding f produced a PESEL of a woman beside a name of nobody in
// particular AND SAID NOTHING. One row, one declared rule, two answers.
//
// A vocabulary two things have to agree on cannot live inside one of them.
// This is the domain because that is what the domain is for: the words a
// recipe may use are a fact about the product rather than about any one
// scheme, and every reader of a gender now asks the same question here.
var genderSpellings = map[string]Gender{
	"female":    Female,
	"f":         Female,
	"woman":     Female,
	"k":         Female,
	"kobieta":   Female,
	"2":         Female,
	"male":      Male,
	"m":         Male,
	"man":       Male,
	"mężczyzna": Male,
	"mezczyzna": Male,
	"1":         Male,
}

// ParseGender reads a gender the way a recipe may have written it.
//
// The second result is false for a value this product has no meaning for, which
// is a refusal rather than a default: defaulting would make every unreadable
// value one sex and hide the mistake in data that looks fine.
func ParseGender(written string) (Gender, bool) {
	gender, known := genderSpellings[strings.ToLower(strings.TrimSpace(written))]
	return gender, known
}

// GenderSpellings is every accepted spelling, sorted, for a refusal that has to
// name what it would have taken.
//
// Sorted because Go randomises map iteration on purpose, and a message worded
// differently on two runs is a message somebody cannot search their logs for.
func GenderSpellings() []string {
	spellings := make([]string, 0, len(genderSpellings))
	for spelling := range genderSpellings {
		spellings = append(spellings, spelling)
	}
	sort.Strings(spellings)
	return spellings
}

// Place is a settlement a postal code belongs to.
//
// The region is here rather than left out because a place name alone does not
// identify a place. The United States registry carries more than two hundred
// codes reading New York and a hundred reading Springfield across different
// states, so a pair built from the name alone would be true of some code and
// false of the one in hand. Naming the region is what lets the reverse direction
// mean anything.
//
// Region is the word the corpus already uses for the tier below a country, and
// it is deliberately not called state: it is a voivodeship in Poland and a state
// in the United States, and a provider contract that took sides would need a
// second name the day a third country arrived.
type Place struct {
	Name   string
	Region string
}

// Date is a calendar date without a clock, a zone or a format.
//
// The domain is not allowed to read the clock, and a date type carrying one
// is an invitation to do it. Formatting is the business of whoever writes the
// value out, because a date rendered by the settings of whichever machine ran
// the tool would break byte stability across platforms.
type Date struct {
	Year  int
	Month int
	Day   int
}

// Request is everything a provider needs to produce one value.
type Request struct {
	// Source and At are the address of the value. Randomness is derived from
	// them rather than drawn from a stream, so a provider must not hold a
	// counter and must not care in what order it is called.
	Source seed.Source
	At     seed.Coordinate
	// Agrees carries the values this one has to be consistent with, such as
	// the birth date and gender a national identifier encodes. It is empty
	// when the recipe declared no rule binding this field to another.
	Agrees Agreement
}

// The roles a bound value can play.
//
// An agreement is keyed by role and not by the name the user gave a column. A
// provider has to know that it was handed a date of birth. It has no business
// knowing whether the recipe called it birth_date, dob or data_urodzenia, and
// resolving one to the other is the work of the use case that reads the
// consistency rules.
const (
	RoleBirthDate = "birth_date"
	RoleGender    = "gender"
	// RoleCity is the place a row is in, which a region takes account of
	// where this build knows which region a place lies in (DEC-278).
	RoleCity = "city"
	// RoleRegion is the region a row is in, written the way the region
	// generator of the locale writes it, which a postal code takes account of
	// together with the city (DEC-282).
	RoleRegion = "region"
	// RoleGivenName is the given name of the person a row describes, which an
	// email address is made of (DEC-340).
	RoleGivenName = "given_name"
	// RoleSurname is the family name of that person, which an email address is
	// made of together with the given name (DEC-340).
	RoleSurname = "surname"
	// RolePassword is the password of the account a row describes, which a
	// bcrypt hash is made from, so that the hash in a row verifies against the
	// password beside it (DEC-368).
	RolePassword = "password"
	// RoleCardNumber is the number of the payment card a row describes, which
	// the security code beside it takes its length from (DEC-380).
	RoleCardNumber = "card_number"
)

// Agreement is the values a generated value has to be consistent with, keyed
// by the role each one plays.
//
// It is a type rather than a bare map so that reading it cannot depend on map
// iteration order by accident, and so that a missing binding is answered
// rather than returned as an empty string that looks like a value.
type Agreement struct {
	values map[string]string
}

// NewAgreement records what a value has to agree with.
func NewAgreement(values map[string]string) Agreement {
	copied := make(map[string]string, len(values))
	for field, value := range values {
		copied[field] = value
	}
	return Agreement{values: copied}
}

// Value returns what another field holds, and whether it was bound at all.
func (a Agreement) Value(field string) (string, bool) {
	value, ok := a.values[field]
	return value, ok
}

// Fields returns the bound field names, sorted.
func (a Agreement) Fields() []string {
	fields := make([]string, 0, len(a.values))
	for field := range a.values {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return fields
}

// Verdict is the answer to whether a value is correct for this provider.
//
// A bare boolean would be cheaper and worse. The reason is what lets a report
// say why a value was rejected, and a validator that only says no is one
// nobody can act on.
//
// # Three answers, because two of them were being spelled the same way
//
// There is a third thing a validator can mean, and until 2026-08-03 it had
// nowhere to live. A scheme can have a form this build recognises and does not
// check: the statistical number has a fourteen digit form for a local unit, and
// only the nine digit form is implemented. Answering that with Valid false put
// a correct value and a broken value in the same bucket, and the difference was
// carried only by prose in Reason, which nothing reads programmatically.
//
// That matters most in the mode where the column arrives from somebody else's
// file. Reporting a defect in a value that has none is the failure this project
// avoided carefully when it taught the tax number three ways of being written,
// and then reintroduced one file away.
//
// Valid stays false for the third answer, so nothing that already branches on
// it changes behaviour. What it gains is the ability to ask the other question.
type Verdict struct {
	// Valid says the value satisfies every rule this provider checks.
	Valid bool
	// Unsupported says the value is a form of this scheme that this build
	// recognises and does not check, so it is neither approved nor faulted.
	//
	// A caller deciding whether to report a defect has to ask this before
	// trusting Valid. A caller deciding whether it may corrupt the value has
	// to treat it as a refusal, because corrupting what we cannot check would
	// produce a manifest claiming something nobody verified.
	Unsupported bool
	// Reason is why the value is not valid, empty when it is. It names the
	// rule that failed, such as a wrong check digit or a length the scheme
	// does not allow.
	Reason string
}

// Valid is the verdict for a correct value.
func Valid() Verdict { return Verdict{Valid: true} }

// Invalid is the verdict for a value that breaks a rule of the scheme.
func Invalid(reason string) Verdict { return Verdict{Reason: reason} }

// Unsupported is the verdict for a value this build recognises as a form of
// the scheme and does not check. The reason has to name the form, so that a
// report can tell a user their data was passed over rather than approved.
func Unsupported(reason string) Verdict { return Verdict{Unsupported: true, Reason: reason} }

// Provider produces and checks the values of one identifier or one kind of
// locale bound value.
type Provider interface {
	// ID is the identifier of this provider, such as PL.pesel. Country bound
	// providers carry an ISO 3166-1 alpha-2 prefix and international
	// standards carry none, because a provider belongs to a country and not
	// to a language.
	ID() string
	// Capabilities are what this provider brings into a run. Every name
	// returned here must be supplied by a provider according to the
	// registry, and every capability that implies an interface must be
	// backed by one.
	Capabilities() []capability.Name
	// Generate produces one value for the place described by the request.
	// The same request must always produce the same value.
	Generate(req Request) (string, error)
	// Validate says whether a value is correct for this scheme. It is
	// written from the rules of the scheme and never from what Generate
	// happens to produce, because otherwise one mistake would be made twice
	// and agree with itself.
	Validate(value string) Verdict
}

// Lacks returns the capabilities of a numbering scheme that a damage requires
// and this scheme does not declare. A nil scheme, which is a column that follows
// none or one this build does not carry, declares nothing.
//
// Only the scheme scoped ones are asked (capability.SchemeScoped), because the
// rest belong to the run or to the column and are answered there. This is the
// one place the question is answered, for the engine, for the choice of the
// column and for the tests of each mutator, so the three cannot disagree about
// which schemes a damage covers (DEC-374).
func Lacks(scheme Provider, required []capability.Name) []capability.Name {
	wanted := capability.SchemeScoped(required)
	if len(wanted) == 0 {
		return nil
	}
	var declared []capability.Name
	if scheme != nil {
		declared = scheme.Capabilities()
	}
	return capability.NewSet(declared...).Missing(wanted)
}

// Shaped is required of every provider in this build, and says what one of its
// values looks like written down.
//
// # Why a surface needs this at all
//
// Because a person meeting a scheme for the first time cannot tell from three
// sample values whether the next one will be the same length, whether the
// punctuation is part of it, or whether letters can appear. The window beside
// the values had four facts about a kind and none of them was the shape of one,
// which is what the owner meant by there being too little there.
//
// # 🔴 Why a mask and not a sentence
//
// A sentence about a scheme is prose, and prose is the one thing in this
// project that nothing checks - it would sit in eleven files and go stale
// silently. A mask is checkable against the thing it describes, and the guard
// beside this contract does exactly that: it generates values and refuses a
// mask that does not fit them. So this cannot drift from the truth without
// something going red.
//
// It also keeps the contract out of the business of language. A mask carries no
// words, so it needs no translation and no source of its own beyond the values
// it matches. What a mask MEANS in words - how many digits, in how many groups
// - a surface works out from the mask itself rather than being told.
//
// # What a mask says, and it is deliberately little
//
// One character of the mask per character of the value:
//
//   - MaskDigit stands for a character that is always a digit.
//   - MaskLetter stands for one that is always a letter.
//   - MaskAlnum stands for one that may be a digit or a letter.
//   - anything else stands for itself, and is written in every value.
//
// It describes what THIS BUILD PRODUCES rather than everything the scheme
// permits, and that is the honest scope: the panel carrying it stands beside
// ten values a person is looking at. Where a scheme has forms this build does
// not generate, the mask says nothing about them, and the provider's own
// comment is where that is written down.
//
// # Why a list, when almost every scheme has one form
//
// Because the payment card does not, and a single mask would have had to lie
// about one of its two. A card number is sixteen digits, or fifteen for
// American Express, and the test numbers this build writes are both (DEC-268).
// A mask that fits the value one character at a time cannot describe two
// lengths, and the guard beside the registry would refuse a mask that fits only
// some of the values a scheme produces. So the contract carries every form
// rather than a widest one, and a scheme with one form returns a list of one.
type Shaped interface {
	// Masks are the written forms of the values this provider produces, one
	// per form, shortest first, never empty.
	Masks() []string
}

// CountryScoped is a scheme that belongs to no one country and produces values
// for some countries only, such as an account number this build writes for
// Poland alone.
//
// # Why the scheme says it rather than a sentence beside it
//
// For the reason a mask exists: a sentence about which countries a scheme
// covers would sit in a translation file and go stale the day a second country
// was taught, while a list the provider returns is held against the values it
// produces by the test beside the provider. The surfaces read the list to
// shelve the kind and to say where its values come from (DEC-281).
//
// A scheme whose identifier carries a country (DEC-47) does not implement this,
// because the identifier already says it. Neither does one produced the same
// way for every country, since a list of all of them would say nothing.
type CountryScoped interface {
	// Countries are the ISO 3166-1 alpha-2 codes of the countries whose values
	// this provider produces, sorted, never empty.
	Countries() []string
}

// The three characters a mask uses for a place that varies. Everything else in
// a mask stands for itself.
//
// They are single characters rather than words so that a mask is the same
// LENGTH as the value it describes, which is what makes it checkable one
// character at a time and readable as a shape rather than as a formula.
const (
	// MaskDigit is a place holding one digit, nought to nine.
	//
	// 🔴 A nought rather than a hash, and it was settled by looking rather
	// than by argument. Rendered side by side on 2026-09-09, "###-##-####"
	// reads as a thicket of strokes at the size this panel uses, while
	// "000-00-0000" reads instantly as three groups of digits - it has the
	// shape of the thing it describes, which is the entire job.
	//
	// The cost is named rather than discovered: a nought can no longer be a
	// LITERAL in a mask. No scheme this build carries writes a fixed digit
	// into its form, so nothing is lost today, and the first one that does
	// will have to move this character rather than work around it.
	MaskDigit = '0'
	// MaskLetter is a place holding one letter, as the series of a Polish
	// identity card does.
	//
	// An A because the panel shows the mask as it is, and "AAA000000" reads
	// as three letters and six digits before anybody reads the sentence under
	// it. It is what the vehicle identifier used for a letter OR a digit until
	// 2026-12-09, when the identity card became the first scheme whose letters
	// are always letters and "9 letters or digits" was true but said less than
	// the card does.
	//
	// The cost is the one MaskDigit names: an A can no longer be a LITERAL in
	// a mask. A fixed letter elsewhere is fine, which matters because the
	// account number writes its country, "PL", into every value. That is also
	// why this is not an L.
	MaskLetter = 'A'
	// MaskAlnum is a place holding a digit or a letter, which is what the
	// vehicle identifier and the UUID need.
	//
	// An X because that is how a place taking any character is usually
	// written, as in "XXXX-XXXX", and because it is not an A: a mask in which
	// one character meant both "a letter" and "a letter or a digit" could not
	// say the difference this one exists to say. No scheme here writes a fixed
	// X into its form, so a mask is never ambiguous about whether a place
	// varies.
	MaskAlnum = 'X'
)

// FitsMask says whether a value is written the way a mask says.
//
// It lives here rather than in a test so that the one reading of a mask is the
// one everything uses: the guard that proves a provider's mask, and any surface
// that ever wants to check a value somebody typed. Two readings of a mask would
// be two masks.
func FitsMask(mask, value string) bool {
	if len(mask) != len(value) {
		return false
	}
	for i := 0; i < len(mask); i++ {
		got := value[i]
		switch mask[i] {
		case MaskDigit:
			if !isDigit(got) {
				return false
			}
		case MaskLetter:
			if !isLetter(got) {
				return false
			}
		case MaskAlnum:
			if !isDigit(got) && !isLetter(got) {
				return false
			}
		default:
			// A literal, and it has to be exactly itself. This is the half
			// that catches a mask which forgot a hyphen, and the half a
			// length check alone would miss.
			if got != mask[i] {
				return false
			}
		}
	}
	return true
}

// ShapedLike says whether a value has the form a mask describes, allowing one
// slip: the same length, every character the mask writes literally where the
// mask writes it, a letter or a digit in every varying place, and at most
// ShapeSlips of those holding a letter where the mask says a digit or the
// other way round.
//
// # Why a second question beside FitsMask
//
// Because a value somebody brings is often wrong in exactly one place. A PESEL
// typed with the letter O for a nought fits no mask, and a person asking what
// it is wants to hear that it is a PESEL with a letter in it rather than that
// it is nothing. This is what lets the answer name the scheme the value was
// meant to be. Whether it is one is still the validator's question.
//
// # Why one slip and not any number
//
// Because a form taking any letter or digit in any varying place is the form of
// every word of its length: hello would be a postal code and 123456789 an
// identity card, three digits standing where its letters go. One wrong
// character is the mistake a check digit exists to catch, so one is what a
// value may carry and still be read as its scheme.
//
// # Why punctuation is not a varying character
//
// Because then every mask without literals would take any string of its length.
// An American social security number written 123-45-6789 is eleven characters,
// as long as a PESEL, and would read as a PESEL with dashes in it. Punctuation
// belongs to the form, so a form that writes none is not the form of a value
// that has some.
func ShapedLike(mask, value string) bool {
	if len(mask) != len(value) {
		return false
	}
	slips := 0
	for i := 0; i < len(mask); i++ {
		switch mask[i] {
		case MaskDigit, MaskLetter, MaskAlnum:
			if !isDigit(value[i]) && !isLetter(value[i]) {
				return false
			}
			if (mask[i] == MaskDigit && !isDigit(value[i])) || (mask[i] == MaskLetter && !isLetter(value[i])) {
				slips++
			}
		default:
			if value[i] != mask[i] {
				return false
			}
		}
	}
	return slips <= ShapeSlips
}

// ShapeSlips is how many varying places of a value may hold a letter where the
// mask says a digit, or a digit where it says a letter, for ShapedLike.
const ShapeSlips = 1

// isDigit and isLetter are the two halves of a varying place. Either case of
// letter fits, because a mask says where letters go and not how they are
// written: the identity card writes capitals and the UUID small ones.
func isDigit(b byte) bool  { return b >= '0' && b <= '9' }
func isLetter(b byte) bool { return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') }

// CheckDigited is required of a provider declaring identifier.check-digit.
//
// Being able to compute the correct check digit is what makes it possible to
// break one deliberately, which is the whole of layer L3 for identifiers.
type CheckDigited interface {
	// CheckDigits returns the positions carrying the check digits, as byte
	// offsets into the value, and whether the value is long enough to have
	// them.
	CheckDigits(value string) ([]int, bool)
	// WithCheckDigits returns the value with its check digits recomputed, so
	// that a mutator can change a digit and ask for a value that is
	// consistent again, or leave it inconsistent on purpose.
	WithCheckDigits(value string) (string, error)
}

// Narrower is a scheme whose every valid value is, by the definition of the
// scheme, a valid value of another one as well. An ISBN-13 is a GTIN-13
// carrying the prefix 978 or 979, so every book number is an article number.
//
// # Why this is declared rather than worked out
//
// Two validators accepting the same column prove something about the column
// and nothing about the two sets. A column of American Express test numbers is
// accepted by the payment card and by the equipment identity alike, because
// both are fifteen digits under the same formula, and neither scheme lies
// inside the other. Only the definition of a scheme says that one does, so the
// scheme that knows its definition says it here.
//
// # Who reads it, and the two answers have to agree
//
// The inference in corrupt chooses the narrower of two schemes accepting a
// whole column instead of refusing to choose (DEC-269). The damage that swaps
// two digits then keeps a value only when every scheme named here refuses it
// as well, because an application reading the column as the wider scheme is
// the reader that choice did not ask. Without the second half, a swap that
// broke a book number's prefix and left its arithmetic intact would be
// promised as a rejection that an article number system never makes.
type Narrower interface {
	// Within are the schemes every valid value of this one also satisfies,
	// never this scheme itself and never empty.
	Within() []Provider
}

// Narrowest returns the one scheme among those given that declares itself
// inside every other one, if exactly one does.
//
// # Why a declaration and never a comparison of the validators
//
// Several validators accepting the same values is the reason this is asked at
// all, so it cannot also be the evidence that one set holds the other. A column
// of American Express test numbers is accepted by the payment card and by the
// equipment identity, and neither is inside the other. The scheme says what its
// definition puts it inside, and only that is read (DEC-269).
//
// Every other scheme has to be named, not just one of them. A third scheme
// named by nobody is a disagreement this cannot settle, so the answer is no.
// The one place this is answered, for the inference reading somebody's file and
// for the mode inspecting a value, so the two cannot pick differently.
func Narrowest(accepted []Provider) (Provider, bool) {
	var found []Provider
	for _, candidate := range accepted {
		if insideAllOthers(candidate, accepted) {
			found = append(found, candidate)
		}
	}
	if len(found) != 1 {
		return nil, false
	}
	return found[0], true
}

// insideAllOthers reports whether a scheme declares every other one given as a
// scheme it lies inside.
func insideAllOthers(candidate Provider, accepted []Provider) bool {
	narrower, ok := candidate.(Narrower)
	if !ok {
		return false
	}
	declared := map[string]bool{}
	for _, wider := range narrower.Within() {
		declared[wider.ID()] = true
	}
	for _, other := range accepted {
		if other.ID() != candidate.ID() && !declared[other.ID()] {
			return false
		}
	}
	return true
}

// DateEncoder is required of a provider declaring identifier.encodes-date.
type DateEncoder interface {
	// EncodedDate reads the date out of the value.
	EncodedDate(value string) (Date, bool)
	// WithDate returns the value carrying a different date, check digits
	// included. This is what lets a mutator produce an identifier that is
	// well formed and disagrees with the rest of the record.
	WithDate(value string, date Date) (string, error)
}

// GenderEncoder is required of a provider declaring identifier.encodes-gender.
type GenderEncoder interface {
	EncodedGender(value string) (Gender, bool)
	WithGender(value string, gender Gender) (string, error)
}

// PartRole is what one stretch of a value is, in the terms of its scheme.
//
// A closed set of words rather than a sentence from each scheme, so that a
// surface can word every role in its own language and a scheme cannot name a
// part nobody has a word for. A scheme with a part none of these fits adds a
// role here, and the guard beside the register of roles asks every surface for
// its word.
type PartRole string

const (
	// PartBirthDate is the stretch carrying a date of birth.
	PartBirthDate PartRole = "birth-date"
	// PartSerial is a number told apart from others issued on the same terms,
	// such as the serial of people born on one day.
	PartSerial PartRole = "serial"
	// PartGender is the stretch whose value says the gender.
	PartGender PartRole = "gender"
	// PartCheckDigit is a digit computed from the rest of the value.
	PartCheckDigit PartRole = "check-digit"
	// PartCountry is the code of a country.
	PartCountry PartRole = "country"
	// PartBank is the number of a bank or of one of its branches.
	PartBank PartRole = "bank"
	// PartAccount is the number of an account within its bank or country.
	PartAccount PartRole = "account"
)

// PartRoles are every role, in the order above, for a surface that has to word
// each one and a guard that has to ask it to.
func PartRoles() []PartRole {
	return []PartRole{PartBirthDate, PartSerial, PartGender, PartCheckDigit,
		PartCountry, PartBank, PartAccount}
}

// Part is one stretch of a value and what it is.
type Part struct {
	Role PartRole
	// Start and End are byte offsets into the value as it was written, End
	// excluded. As it was written, because a value with spaces in it carries
	// its parts further along than the bare number does, and offsets into
	// something else would underline the wrong characters.
	Start, End int
}

// Parted is a scheme that can say what the parts of one of its values are.
//
// Optional, like Shaped. It exists for the person who brought a value and wants
// to see what it is made of, and the parts are read from the definition of the
// scheme rather than from what Generate happens to write. The guard beside the
// register of generators holds every part to the bounds of the value, keeps the
// parts in order and apart, and holds a check digit part to CheckDigits.
type Parted interface {
	// Parts names the parts of a value, in order, and whether the value has
	// the form they are read from. A value of another form answers false
	// rather than parts that describe something it is not.
	Parts(value string) ([]Part, bool)
}

// RangeAware is required of a provider declaring identifier.reserved-range.
//
// # Two questions, and running them together makes the mutator useless
//
// A numbering scheme with unassigned blocks usually has more than one, and
// they are not interchangeable. Where the scheme has a block that is never
// issued, generating inside it is the ethical default, so every value this
// tool produces for that scheme already sits in an unassigned block. A mutator
// aimed at unassigned ranges therefore cannot ask whether a value is in a
// reserved range and stop when the answer is yes: for such a scheme the answer
// is always yes and the mutator would never apply to anything.
//
// That is why the write side is here rather than in the engine. The applicable
// question is not whether the value is reserved but whether it already sits in
// the particular block the corruption is aimed at, and only the provider knows
// how many blocks the scheme has or how to write one. Putting that in the
// engine would make the second country with reserved ranges an edit to the
// engine instead of a new file.
//
// # Why this is two interfaces and not one
//
// The read and the write side answer questions that different schemes answer
// differently, and bundling them made one of them a lie.
//
// A harbour is a block a registrar says nothing will ever be issued from.
// Where a scheme has one, generating inside it is the ethical default, and the
// tool can say its own output could not belong to anybody. Some schemes have
// no harbour at all: their registrar names blocks it has merely not issued yet
// and says out loud it may issue them later. Generating there would be the
// mistake of picking a range because it looks free.
//
// Moving a value into an unassigned block is a different question with a
// different answer. It is safe for both kinds, because a value there cannot
// belong to anybody today, which is all a corruption needs.
//
// So a scheme without a harbour still supports the corruption, and a provider
// has to be able to say that. One interface would have forced it to claim a
// harbour it does not have, and a manifest reader would have believed it.
type RangeAware interface {
	// InReservedRange reports whether the value sits in a range that is not
	// assigned to a real subject. It is the claim this tool makes about its
	// own output, not a test of whether a corruption applies.
	InReservedRange(value string) bool
	// ReservedRanges describes the ranges in words, for the report that has
	// to tell a user why their safe data is rejected by an application that
	// checks ranges.
	ReservedRanges() []string
}

// Unissued is a scheme whose values nobody hands out. Whoever needs one draws
// it at random, from so many possible values that two drawn apart are not
// expected to meet. A version 4 UUID is one: 122 random bits (RFC 9562,
// section 5.4).
//
// # Why this is an answer of its own and not a missing harbour
//
// A scheme with a registrar either has a block it never issues from or it
// does not, and a value outside such a block may match one that was issued.
// Neither answer is true of a scheme with no registrar. It has no block set
// aside, and it needs none, because there is no issued value to match. A
// surface asking only about a harbour would tell a person to treat a UUID as
// real data, which is advice about a risk that does not exist.
//
// Optional, like Shaped. A scheme that does not implement it has an issuer.
type Unissued interface {
	// Unissued reports that no issuer hands out values of this scheme.
	Unissued() bool
}

// Public is a scheme whose values are the codes a public standard gives to
// things rather than to anybody: a currency, a country, a language. Every one
// of them is really issued and in use, and none of them says anything about a
// person, a company or an account. The code of a currency is one (DEC-375).
//
// # Why this is a fourth answer and not a missing harbour
//
// The question a harbour answers is whether a value could belong to somebody,
// and rule nine of the handbook is about that question. A scheme with a
// registrar of personal or company numbers either keeps a block it never
// issues from or it does not, and a value outside such a block may be somebody's.
// The code of a currency belongs to nobody, so a surface asking only about a
// harbour would tell a person to treat EUR as real data, which is advice about
// a risk that does not exist.
//
// Optional, like Shaped. A scheme that does not implement it may identify
// somebody.
type Public interface {
	// Public reports that every value of this scheme names a thing and never a
	// person, a company or an account.
	Public() bool
}

// TestForm is a scheme that generates test values only: values set aside for
// testing, by the issuer of the scheme or by the systems that take it. Two
// schemes are. A BIC with a zero in its eighth place is an address of the
// SWIFT test and training service and nothing else, and a card number from
// the list payment providers publish is one their test systems take.
//
// # Why this is an answer of its own and not a harbour
//
// A harbour is a block nothing is ever issued from, so a value inside it
// cannot belong to anybody. A test value is a claim about what the value is
// for, not about whose it is. A test address is issued, to the bank that
// tests with it, so a generated BIC may well be the test address of a real
// bank, and none of the payment providers says that no bank has given one of
// their test numbers to a real card. Declaring a harbour would claim more
// than any of them says. Saying nothing would leave the warning for schemes
// with no harbour, which tells a person to treat a published test value as
// real data.
//
// What a person may take from it is that an application accepting only live
// values may refuse the value. SWIFT goes further for the BIC and says a test
// address is never a live one, and that stronger claim belongs to the BIC and
// is written where the BIC is.
//
// Optional, like Shaped. A scheme implementing it is still checked by its
// validator against every form the scheme has, live ones included, because a
// file a person brings is not limited to what this tool writes.
type TestForm interface {
	// InTestForm reports whether a value is a test value of this scheme. It
	// is the claim this tool makes about its own output, and the guard beside
	// the register of generators holds every value to it.
	InTestForm(value string) bool
}

// PartlyChecked is a scheme with forms this build recognises and does not
// check, which can still say of some values that no form of the scheme has them.
//
// # Why this is not a verdict
//
// Validate answers for one value read on its own, and for a form it does not
// check the honest answer is Unsupported. Damage asks something narrower: a
// value was correct, one thing in it was changed, and the manifest is about to
// promise that an application refuses the result. A payment card number one
// digit short has a length some other brand uses, so Validate passes it over,
// and what settles the promise is whether the digits still satisfy the formula
// every checked form uses.
//
// Optional, like Shaped. A scheme without it is taken at its verdict, and a
// value it passed over is then never promised as rejected.
type PartlyChecked interface {
	// RulesOut reports whether a value cannot be a correct one in any form of
	// the scheme, the forms this build does not check included.
	RulesOut(value string) bool
}

// SecurityCoded is a scheme whose value stands beside a short code of its own,
// the way a payment card number stands beside the code called CVC or CVV.
//
// Optional, like Shaped. It is how damage to a code learns what the number
// beside it needs without knowing anything about cards.
type SecurityCoded interface {
	// SecurityCodeDigits is how many digits the code beside that value has.
	SecurityCodeDigits(value string) int
}

// PrintedInGroups is required of a provider declaring
// identifier.printed-groups.
//
// The provider does the writing, because the groups belong to the scheme and
// sometimes to the value: a number of American Express is printed in groups of
// four, six and five, and other card numbers in fours.
type PrintedInGroups interface {
	// Grouped returns a correct value in the groups it is printed in, with the
	// separator between them.
	Grouped(value, separator string) string
}

// UnassignedWritable is required of a provider declaring
// identifier.unassigned-target.
//
// # Why the write side is here rather than in the engine
//
// The applicable question is not whether a value is reserved but whether it
// already sits in the particular block the corruption is aimed at, and only
// the provider knows how many blocks the scheme has or how to write one.
// Putting that in the engine would make the second country with unassigned
// ranges an edit to the engine instead of a new file.
//
// Asking the other question instead would break the mutator outright. Where a
// scheme has a harbour, every value this tool generates already sits in an
// unassigned block, so a mutator that stopped when the value was reserved
// would never apply to anything.
type UnassignedWritable interface {
	// UnassignedTargets names the blocks a value can be moved into, sorted.
	// These are the names a catalog entry passes as its target parameter.
	UnassignedTargets() []string
	// WithUnassigned returns the value moved into the named block.
	//
	// It refuses when the value already sits there, and that refusal is the
	// applicability answer: it is the one case the manifest has to record as
	// applied false with a reason, rather than as a corruption that changed
	// nothing and said so to nobody.
	WithUnassigned(value, target string) (string, error)
}

// PostalLinked is required of a provider declaring reference.postal-to-place.
//
// # Both directions, because the capability promises both
//
// The registry answers which place a code belongs to and which codes a place
// holds. Pillar one needs the first to put a coherent pair in a record. A report
// explaining why a value was rejected needs the second, and so does anybody
// generating a record from the place inwards.
//
// # Why there is a write side
//
// The corruption aimed at this capability puts a real code next to a place it
// does not belong to, so it has to build a value rather than merely ask about
// one. Leaving that to the engine would put the registry of one country inside
// the engine, which is the mistake the unassigned range interface already made
// once and had corrected.
//
// The applicable question is therefore not whether the code has a place. It is
// whether a different real code exists whose place differs, which is the block
// the corruption aims at. Asking the first would be true of every value this
// tool generates and would never refuse anything.
type PostalLinked interface {
	// PlaceFor returns the place a code belongs to, and whether the registry
	// carries the code at all. A code it does not carry is answered rather
	// than guessed, because a guessed pair is the defect this tool sells.
	PlaceFor(code string) (Place, bool)
	// CodesFor returns the codes belonging to a place, sorted. It is empty for
	// a place the registry does not carry.
	CodesFor(place Place) []string
	// WithDifferentPlace returns a real code belonging to some other place.
	//
	// It refuses when the code is not in the registry, and that refusal is the
	// applicability answer the manifest has to record as applied false with a
	// reason. The same input always gives the same output: a corruption that
	// varied between two runs of one seed would break the promise the whole
	// project rests on.
	WithDifferentPlace(code string) (string, error)
}

// implied maps a capability to the interface a provider claiming it must
// implement.
//
// Only capabilities that imply extra questions appear here. Declaring one
// that is not listed is a claim about what the provider knows rather than
// about what it can be asked, and needs no second interface.
var implied = map[capability.Name]func(Provider) bool{
	capability.IdentifierCheckDigit: func(p Provider) bool {
		_, ok := p.(CheckDigited)
		return ok
	},
	capability.IdentifierEncodesDate: func(p Provider) bool {
		_, ok := p.(DateEncoder)
		return ok
	},
	capability.IdentifierEncodesGender: func(p Provider) bool {
		_, ok := p.(GenderEncoder)
		return ok
	},
	capability.IdentifierUnassignedTarget: func(p Provider) bool {
		_, ok := p.(UnassignedWritable)
		return ok
	},
	capability.IdentifierReservedRange: func(p Provider) bool {
		_, ok := p.(RangeAware)
		return ok
	},
	capability.IdentifierPrintedGroups: func(p Provider) bool {
		_, ok := p.(PrintedInGroups)
		return ok
	},
	capability.ReferencePostalToPlace: func(p Provider) bool {
		_, ok := p.(PostalLinked)
		return ok
	},
}

// ImpliedInterfaces returns the capabilities that require an interface,
// sorted.
func ImpliedInterfaces() []capability.Name {
	names := make([]capability.Name, 0, len(implied))
	for name := range implied {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
	return names
}

// Check reports every way a provider fails the contract, sorted.
//
// It returns findings rather than a boolean so that a contributor adding a
// provider for their country sees all of them at once instead of fixing them
// one build at a time. That is the same rule the recipe validator follows.
func Check(p Provider) []string {
	var findings []string

	if p.ID() == "" {
		findings = append(findings, "provider has no identifier")
	}

	seen := make(map[capability.Name]bool)
	for _, name := range p.Capabilities() {
		if seen[name] {
			findings = append(findings, string(name)+": declared twice")
			continue
		}
		seen[name] = true

		supplier, known := capability.SupplierOf(name)
		if !known {
			findings = append(findings, string(name)+": not a capability in the registry")
			continue
		}
		if supplier != capability.Provider {
			findings = append(findings, string(name)+": supplied by "+string(supplier)+", not by a provider")
			continue
		}
		if implements, ok := implied[name]; ok && !implements(p) {
			findings = append(findings, string(name)+": declared but the interface it implies is not implemented")
		}
	}

	// The other direction. An interface implemented without the matching
	// declaration is the quieter defect of the two, because everything works
	// except that no mutator ever asks.
	for name, implements := range implied {
		if implements(p) && !seen[name] {
			findings = append(findings, string(name)+": implemented but not declared")
		}
	}

	sort.Strings(findings)
	return findings
}
