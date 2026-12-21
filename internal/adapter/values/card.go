package values

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// The payment card and the two things a person can tell it: which brand the
// numbers are drawn from, and how their digits are written (DEC-380).
//
// # Why the settings choose among the list rather than make numbers
//
// A card number here is only ever one of the numbers payment providers publish
// for testing (intl.Card). A brand narrows the list to that brand's numbers and
// a grouping writes the same numbers with separators, so neither can produce a
// number nobody published. Both are worked out once for the whole build, so a
// draw neither filters nor groups per row, and the draw, the domain of a unique
// column and a limit on length all read the same list (lists.go).

// The ways the setting grouping writes the digits of a card number.
const (
	groupingNone    = "none"
	groupingSpaces  = "spaces"
	groupingHyphens = "hyphens"
)

// anyBrand is the brand that draws from every brand.
const anyBrand = "any"

// cardBrand is the brand a card is drawn for. Any by default, so a recipe that
// says nothing draws from every published number, as it did before the setting.
// A security code takes it as well, and there the card of the row stands over
// it (card_cvc.go).
var cardBrand = setting{name: SettingBrand, kind: SettingChoice, fallback: anyBrand,
	choices: cardBrandChoices(), under: provider.RoleCardNumber}

// cardGrouping is how a card's digits are written. All together by default,
// which is how a number is stored and how it was written before the setting.
var cardGrouping = setting{name: SettingGrouping, kind: SettingChoice, fallback: groupingNone,
	choices: []string{groupingNone, groupingSpaces, groupingHyphens}}

// cardSeparators stand between the groups for each grouping that has groups.
var cardSeparators = map[string]string{groupingSpaces: " ", groupingHyphens: "-"}

// cardBrandChoices are any and then every brand of the published numbers, in
// the order the provider lists them.
func cardBrandChoices() []string {
	choices := []string{anyBrand}
	for _, brand := range (intl.Card{}).Brands() {
		choices = append(choices, brand.Key)
	}
	return choices
}

// cardList names one list: a brand and a grouping.
type cardList struct{ brand, grouping string }

// cardLists are the numbers of every brand in every grouping, made once.
var cardLists = buildCardLists()

// buildCardLists writes the published numbers of each brand in each grouping.
func buildCardLists() map[cardList][]string {
	card := intl.Card{}
	lists := map[cardList][]string{}
	for _, brand := range cardBrand.choices {
		numbers := card.Published()
		if brand != anyBrand {
			numbers = card.PublishedOf(brand)
		}
		for _, grouping := range cardGrouping.choices {
			written := make([]string, len(numbers))
			for i, number := range numbers {
				written[i] = number
				if separator, grouped := cardSeparators[grouping]; grouped {
					written[i] = card.Grouped(number, separator)
				}
			}
			lists[cardList{brand, grouping}] = written
		}
	}
	return lists
}

// cardNumbers names the numbers the payment card draws from, for the brand and
// the grouping the request gives.
//
// The same in every locale, because a test number belongs to a payment
// provider rather than to a country. Drawing them as a word list is drawn is
// what lets a unique column count them and a limit on length choose the
// fifteen digit numbers alone. With neither setting given, the list is the
// provider's own and in its order, so the provider's Generate makes the same
// draw at the same address.
func cardNumbers(_ Source, req generate.Request) (listing, error) {
	brand, err := cardBrand.valueIn(req)
	if err != nil {
		return listing{}, err
	}
	grouping, err := cardGrouping.valueIn(req)
	if err != nil {
		return listing{}, err
	}
	chosen := cardList{brand, grouping}
	return listing{entries: cardLists[chosen], list: chosen.said(), key: chosen.key(),
		everywhere: true}, nil
}

// said is how a message names the list, such as "the published test card
// numbers of American Express, grouped with spaces".
func (l cardList) said() string {
	said := "the published test card numbers"
	for _, brand := range (intl.Card{}).Brands() {
		if brand.Key == l.brand {
			said += " of " + brand.Name
		}
	}
	if l.grouping != groupingNone {
		said += ", grouped with " + l.grouping
	}
	return said
}

// key names the list where entries are remembered under a limit on length and
// where a unique column counts its values. The list of every number written
// together keeps the name it had before the settings, and every other list
// gets one of its own, because two lists under one name would be handed each
// other's entries (fitted.go).
func (l cardList) key() string {
	if l.brand == anyBrand && l.grouping == groupingNone {
		return Card
	}
	return Card + " " + l.brand + " " + l.grouping
}
