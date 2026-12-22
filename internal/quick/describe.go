package quick

import (
	"slices"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// Description is what this build knows ABOUT a kind of value, as opposed to how
// to produce one.
//
// # Why this lives in the mode rather than on the screen that shows it
//
// Every field below is a fact about the product, and one of them is a claim
// about whether a generated value could belong to somebody. A window working
// that out for itself would be product logic inside a surface, which the
// dependency rule forbids for a reason this answer makes concrete: the same
// question has one answer, and two surfaces asking it separately would drift
// the first time a scheme changed what it declares.
//
// # Why every field is DERIVED and none of it is written down
//
// A register of sentences about each scheme would be prose, and prose is the
// one thing in this project that nothing checks. Each of these is read from
// what the provider itself declares, so a scheme that stops carrying a check
// digit stops saying it does, in the same commit, without anybody remembering
// to edit a description.
type Description struct {
	// Generator is the name asked about, so a caller holding several of these
	// does not have to remember which is which.
	Generator string
	// Produces is the kind of column this makes, in the vocabulary of the
	// recipe format rather than of any one surface.
	Produces string
	// Scheme is the numbering scheme behind it, empty where there is none.
	// A first name has no scheme. A PESEL is PL.pesel.
	Scheme string
	// Masks are the written forms of a value of this scheme, shortest first,
	// none for a kind that has no scheme behind it. Almost every scheme has
	// one. The payment card has two, sixteen digits and fifteen.
	//
	// # Why a surface is given the mask rather than a sentence about it
	//
	// Because the mask is the fact and the sentence is a rendering of it. A
	// window shows the mask itself - somebody comparing it against the values
	// beside it learns the shape faster than from any wording - and works out
	// what to say about it with Places below. The wording is then a matter for
	// the language of the interface, which is where wording belongs.
	Masks []string
	// CheckDigit says the value carries a digit computed from the rest of it,
	// so that one wrong character can be caught by the number alone.
	CheckDigit bool
	// ReservedRange says this build generates inside a block the issuer never
	// assigns.
	//
	// 🔴 It is false for every scheme that does not DECLARE it, and false is
	// the honest answer rather than a gap. Two schemes here narrow what they
	// generate without claiming a harbour, because the block they narrow to is
	// one codes are still issued from, and reading that narrowing as a promise
	// is exactly the mistake the providers refuse to invite. Whoever renders
	// this must say what false means rather than leaving it out, since a
	// missing line reads as reassurance.
	ReservedRange bool
	// Unissued says nobody hands out values of this scheme, so there is no
	// issued value one from here could match and no block needs setting aside
	// (provider.Unissued). A UUID is one. A surface showing ReservedRange shows
	// this instead of it where it is true, because false there would tell a
	// person to treat the value as real data.
	Unissued bool
	// TestForm says every value is of the kind the issuer keeps for testing
	// and never uses live (provider.TestForm). A BIC is one. It is a third
	// answer beside the two above and true only where both of them are false:
	// a test value is issued, so it is not a harbour, and it is not a value
	// to treat as real data either.
	TestForm bool
	// Public says every value is a code a public standard gives to a thing,
	// never to anybody (provider.Public). A currency code is one. A fourth
	// answer beside the three above: the code is issued and in use, and there
	// is nobody it could belong to (DEC-375).
	Public bool
	// ReadsGender and ReadsBirthDate are the settings this kind takes account
	// of, which is why a surface offers those fields beside it.
	ReadsGender    bool
	ReadsBirthDate bool
	// Unavailable is why this build cannot produce the kind in the locale
	// asked about, and is empty when it can.
	Unavailable string
	// Countries are the ISO 3166-1 alpha-2 codes of the countries a scheme of
	// no one country produces values for, where it covers some only. Empty
	// for a scheme whose identifier carries its country and for a kind with
	// no scheme.
	Countries []string
	// Group is the shelf a surface listing every kind puts this one on.
	Group Group
}

// Harbour is the one answer a surface gives to whether a value of a kind could
// belong to somebody. Only a kind with a scheme is asked (Description.Scheme):
// a first name has no issuer, so the question has no answer worth a line.
type Harbour int

const (
	// HarbourNone says no block of the scheme is set aside, so a value may
	// match one that was really issued. It is the answer when the scheme
	// declares none of the others, and it is said rather than left out,
	// because a missing line reads as reassurance.
	HarbourNone Harbour = iota
	// HarbourReserved says every value comes from a block the issuer never
	// assigns (Description.ReservedRange).
	HarbourReserved
	// HarbourUnissued says nobody issues values of the scheme
	// (Description.Unissued).
	HarbourUnissued
	// HarbourTestOnly says every value is a test value (Description.TestForm).
	HarbourTestOnly
	// HarbourPublic says every value is a public code that names nobody
	// (Description.Public).
	HarbourPublic
)

// Harbour picks the answer for this kind.
//
// # Why one answer and why in this order
//
// A surface shows one sentence about this, never two, and the facts it is
// picked from are not exclusive by type: a scheme could declare more than one.
// Nobody issuing a value is the strongest claim, so it goes first, a block
// never assigned next, and the two answers that are true of issued values
// after them. The order was written in the window until 2026-12-15, and it
// moved here when the command line began to say the same thing (DEC-376): two
// surfaces picking for themselves would part the first time a scheme declared
// two of these.
func (d Description) Harbour() Harbour {
	switch {
	case d.Unissued:
		return HarbourUnissued
	case d.ReservedRange:
		return HarbourReserved
	case d.TestForm:
		return HarbourTestOnly
	case d.Public:
		return HarbourPublic
	}
	return HarbourNone
}

// Group is where a kind of value stands in a list of all of them.
//
// # Why the mode decides this and not the window
//
// Because it is read off facts the mode already holds. A scheme carries a
// country in its identifier or carries none (DEC-47), and a generator with no
// scheme declares a topic in the register (values.TopicOf). A window sorting
// kinds into headings by its own reading of the names would be a second copy
// of that rule, and the two would part the day a scheme arrived whose name did
// not look like the ones before it.
//
// The words for a group are the window's, since a heading is read in the
// language of the interface. The mode hands over a kind and a code, never a
// sentence.
type Group struct {
	// Kind is one of the constants below, or empty for a name this build
	// does not know.
	Kind string
	// Country is the ISO 3166-1 alpha-2 code the scheme carries, for
	// GroupCountry only.
	Country string
	// Topic is the shelf of the register, one of Topics, for GroupTopic only.
	Topic string
}

// Name is the one word a group is known by outside this package: the country
// code, international, or the topic. Empty for a group this build does not
// know. The words of the window and the website are keyed by it, and the test
// beside Topics keeps it from naming two groups at once.
func (g Group) Name() string {
	switch g.Kind {
	case GroupCountry:
		return g.Country
	case GroupInternational:
		return GroupInternational
	case GroupTopic:
		return g.Topic
	}
	return ""
}

// The kinds of group. There are three and there will stay three: a new shelf
// is a new Topic, not a new kind of group, so nothing that sorts or words the
// groups changes when one arrives (DEC-372).
const (
	// GroupCountry is a kind whose values belong to one country: its scheme
	// carries the country, or a scheme of no one country produces values for
	// that one alone (DEC-281).
	GroupCountry = "country"
	// GroupInternational is a kind whose scheme belongs to no country.
	GroupInternational = "international"
	// GroupTopic is a kind with no scheme, standing on the shelf the register
	// puts it on (Group.Topic).
	GroupTopic = "topic"
)

// Topics are the shelves of the kinds with no scheme, in the order a list of
// every kind shows them. The register owns them (values.Topics).
//
// A topic never takes the name of a kind of group above, because the window
// words both under one family of keys (i18n.ShelfKey), and the test beside
// this file holds that.
func Topics() []string { return values.Topics() }

// groupOf reads the shelf off a scheme, or off a declared topic where there is
// no scheme.
//
// # Why a scheme of no country can stand under one
//
// Because a person choosing a kind is choosing values, and the heading is the
// first thing that says where those come from. An account number is a standard
// of no country, and the values this build writes are Polish. Under the
// international heading it would promise accounts of every country, so a kind
// whose values come from one country stands under that country (DEC-281). The
// day a second country is taught, the list grows past one and the kind goes
// back to the international heading without a word changed here.
func groupOf(scheme, topic string, countries []string) Group {
	if scheme != "" {
		if dot := strings.Index(scheme, "."); dot > 0 {
			return Group{Kind: GroupCountry, Country: scheme[:dot]}
		}
		if len(countries) == 1 {
			return Group{Kind: GroupCountry, Country: countries[0]}
		}
		return Group{Kind: GroupInternational}
	}
	if topic != "" {
		return Group{Kind: GroupTopic, Topic: topic}
	}
	return Group{}
}

// Describe answers what this build knows about one kind of value in one locale.
//
// An unknown name answers with a zero description carrying the name, rather
// than with a second return value nobody would check. A surface asking about a
// generator that is not in the register has already gone wrong somewhere the
// list of names came from, and the honest thing on screen is a kind that
// claims nothing at all.
func Describe(generator, locale string) Description {
	source := values.New(locale, "")
	about := Description{
		Generator:      generator,
		ReadsGender:    source.ReadsRole(generator, RoleGender),
		ReadsBirthDate: source.ReadsRole(generator, RoleBirthDate),
	}
	if !source.Known(generator) {
		return about
	}
	about.Produces, _ = source.TypeOf(generator)
	if fine, why := source.CanProduce(generator, locale); !fine {
		about.Unavailable = why
	}

	scheme, behind := source.ProviderOf(generator)
	topic, _ := source.TopicOf(generator)
	about.Countries = source.CountriesOf(generator)
	about.Group = groupOf(scheme, topic, about.Countries)
	if !behind {
		return about
	}
	about.Scheme = scheme
	if numbering, found := source.ProviderNamed(scheme); found {
		about.numbered(numbering)
	}
	return about
}

// numbered adds what the numbering scheme behind a kind says about itself.
func (about *Description) numbered(numbering provider.Provider) {
	if shaped, saysSo := numbering.(provider.Shaped); saysSo {
		about.Masks = shaped.Masks()
	}
	if unissued, saysSo := numbering.(provider.Unissued); saysSo {
		about.Unissued = unissued.Unissued()
	}
	_, about.TestForm = numbering.(provider.TestForm)
	if public, saysSo := numbering.(provider.Public); saysSo {
		about.Public = public.Public()
	}
	for _, declared := range numbering.Capabilities() {
		switch declared {
		case capability.IdentifierCheckDigit:
			about.CheckDigit = true
		case capability.IdentifierReservedRange:
			about.ReservedRange = true
		default:
			// The rest say what a layer of damage may ask for, not a person.
		}
	}
}

// Holds is what one varying place of a mask may hold.
type Holds int

const (
	// HoldsDigit is a place that is always a digit.
	HoldsDigit Holds = iota
	// HoldsLetter is a place that is always a letter.
	HoldsLetter
	// HoldsEither is a place that may be a letter or a digit.
	HoldsEither
)

// Count is how many places of one mask hold one thing.
type Count struct {
	Holds  Holds
	Places int
}

// Places counts what varies in a mask: how many characters a person would have
// to fill in, one count for each thing a place may hold, in the order each
// first appears. "AAA000000" is three letters and then six digits, and a mask
// with no varying place at all has no counts.
//
// # Why a count per kind and not one count with a flag
//
// Because the identity card is three letters and six digits, and a total with
// a flag for "some may be letters" could only call it nine letters or digits.
// That is true and says less than the card does (B-456).
//
// # Why in the order of the mask
//
// So that the words follow the value as a person reads it, series first. A
// mask whose kinds take turns, as a Canadian postal code would, is still one
// count per kind: the sentence says how many of each, and the mask above it
// shows where they go.
//
// # Why the mode counts this and not the window
//
// Because it is a reading of a mask, and a mask has to be read the same way
// wherever it is read. Two surfaces counting characters separately would be two
// readings, and they would part company the first time a mask gained a
// separator - one of them would call it a place to fill in and the other would
// not, and both would look right.
//
// The window turns the counts into words, which is the half that depends on the
// language somebody reads.
func Places(mask string) []Count {
	var counts []Count
	for i := 0; i < len(mask); i++ {
		holds, varies := holdsOf(mask[i])
		if !varies {
			continue
		}
		at := slices.IndexFunc(counts, func(c Count) bool { return c.Holds == holds })
		if at < 0 {
			counts = append(counts, Count{Holds: holds})
			at = len(counts) - 1
		}
		counts[at].Places++
	}
	return counts
}

// holdsOf reads one character of a mask, and says false for a literal.
func holdsOf(place byte) (Holds, bool) {
	switch place {
	case provider.MaskDigit:
		return HoldsDigit, true
	case provider.MaskLetter:
		return HoldsLetter, true
	case provider.MaskAlnum:
		return HoldsEither, true
	}
	return 0, false
}
