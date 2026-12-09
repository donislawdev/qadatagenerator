package quickview

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// What the list of kinds offers, apart from the screen that shows it.
//
// The kinds are grouped under headings and each carries the written form of a
// value beside it, so that a person choosing among dozens has something to
// recognise besides a name (DEC-244). Every fact here is read off the mode:
// the group from quick.Describe, the written form from the mask a scheme
// declares. This file turns the facts into words and an order, which is the
// half that belongs to a surface.

// choices are the kinds of this locale, grouped and ordered for the panel.
func (v *View) choices() []parts.Choice {
	described := make([]quick.Description, 0, len(v.generators))
	for _, generator := range v.generators {
		described = append(described, quick.Describe(generator, v.locale))
	}
	home := quick.CountryOf(v.locale)
	sort.SliceStable(described, func(i, j int) bool {
		left, right := groupRank(described[i].Group, home), groupRank(described[j].Group, home)
		if left != right {
			return left < right
		}
		if described[i].Group.Country != described[j].Group.Country {
			return v.groupName(described[i].Group) < v.groupName(described[j].Group)
		}
		return described[i].Generator < described[j].Generator
	})
	choices := make([]parts.Choice, 0, len(described))
	for _, about := range described {
		choices = append(choices, parts.Choice{
			Value:  about.Generator,
			Detail: v.text.T(kindKey(about.Generator)),
			Note:   v.length(about.Masks),
			Group:  v.groupName(about.Group),
		})
	}
	return choices
}

// groupRank is the order of the headings: the country of the locale first,
// then the other countries, then what belongs to no country, then people,
// places and accounts.
//
// # Why the locale's country comes first
//
// Because the locale is the one thing on this screen that was chosen before
// the kind, and a person who set it to Polish is more likely after a PESEL than
// after an SSN. It is an order, not a filter: the other countries stay a
// scroll away.
func groupRank(group quick.Group, home string) int {
	switch group.Kind {
	case quick.GroupCountry:
		if group.Country == home {
			return rankHome
		}
		return rankOtherCountry
	case quick.GroupInternational:
		return rankInternational
	case quick.GroupPeople:
		return rankPeople
	case quick.GroupPlaces:
		return rankPlaces
	case quick.GroupAccounts:
		return rankAccounts
	case quick.GroupCommerce:
		return rankCommerce
	}
	return rankUnknown
}

// The order of the headings, first to last.
const (
	rankHome = iota
	rankOtherCountry
	rankInternational
	rankPeople
	rankPlaces
	rankAccounts
	rankCommerce
	rankUnknown
)

// groupName is the heading a group is read under.
//
// A country is looked up by its code, and the guard beside this file holds
// that every country a scheme carries has a name in the catalogue, so the code
// itself never reaches the screen.
func (v *View) groupName(group quick.Group) string {
	switch group.Kind {
	case quick.GroupCountry:
		return v.text.T(countryKey(group.Country))
	case quick.GroupInternational:
		return v.text.T(i18n.QuickGroupInternational)
	case quick.GroupPeople:
		return v.text.T(i18n.QuickGroupPeople)
	case quick.GroupPlaces:
		return v.text.T(i18n.QuickGroupPlaces)
	case quick.GroupAccounts:
		return v.text.T(i18n.QuickGroupAccounts)
	case quick.GroupCommerce:
		return v.text.T(i18n.QuickGroupCommerce)
	}
	return ""
}

// countryKey is the catalogue key naming a country, from its alpha-2 code.
func countryKey(code string) i18n.Key {
	return i18n.Key("country." + code)
}

// kindKey is the key of the catalogue naming a kind the way a person says it,
// built the way countryKey is, with the same guard beside it.
func kindKey(generator string) i18n.Key {
	return i18n.Key("kind." + generator)
}

// length is how long a value written in these masks is, in words: 11 digits,
// 17 letters or digits, 3 letters and 6 digits, or 15 or 16 digits. Nothing
// for a kind with no mask, such as a name, whose length is not a fact about
// the kind.
//
// The counts come from quick.Places, so the mode reads the mask and this file
// only chooses words for what it read. The panel and the card beside the
// values say it with this one function, so the two cannot disagree.
//
// # Why forms that differ in one count share one phrase
//
// Because "15 digits or 16 digits" says digits twice for no reason, and a BIC
// said form by form would read "6 letters and 2 letters or digits or 6 letters
// and 5 letters or digits", where the reader cannot tell which or joins what.
// Forms that hold the same things in the same order and differ in the count of
// one of them are one phrase with the counts joined there: 15 or 16 digits,
// 6 letters and 2 or 5 letters or digits. Forms differing in two counts stay
// apart, each said in full, because "2 or 3 letters and 6 or 7 digits" would
// promise combinations no form has.
//
// 🔴 Every noun is plural, and no mask of this build has a single place of
// one kind. The first that does, such as a scheme ending in one check letter,
// would read "1 letters", so it has to bring singular nouns with it. The test
// over every kind's length goes red on that mask rather than letting it
// through.
func (v *View) length(masks []string) string {
	var forms [][]quick.Count
	for _, mask := range masks {
		if counts := quick.Places(mask); len(counts) > 0 {
			forms = append(forms, counts)
		}
	}
	if len(forms) == 0 {
		return ""
	}
	or := " " + v.text.T(i18n.QuickAboutOr) + " "
	and := " " + v.text.T(i18n.QuickAboutAnd) + " "
	var phrases []string
	for _, group := range sayable(forms) {
		held := make([]string, 0, len(group[0]))
		for place, count := range group[0] {
			var lengths []string
			for _, form := range group {
				lengths = appendNew(lengths, strconv.Itoa(form[place].Places))
			}
			held = append(held, strings.Join(lengths, or)+" "+v.text.T(heldIn(count.Holds)))
		}
		phrases = appendNew(phrases, strings.Join(held, and))
	}
	return strings.Join(phrases, or)
}

// sayable gathers the forms that can share one phrase, in the order the first
// of each group comes in.
func sayable(forms [][]quick.Count) [][][]quick.Count {
	var groups [][][]quick.Count
	for _, form := range forms {
		joined := false
		for at, group := range groups {
			if sharePhrase(group[0], form) && sharePhraseWithAll(group, form) {
				groups[at] = append(group, form)
				joined = true
				break
			}
		}
		if !joined {
			groups = append(groups, [][]quick.Count{form})
		}
	}
	return groups
}

// sharePhraseWithAll says whether a form can join a group without the group
// differing in a second count. Asked of the whole group, because two forms that
// each differ from the first in one place may differ from it in two different
// places.
func sharePhraseWithAll(group [][]quick.Count, form []quick.Count) bool {
	differing := make(map[int]bool)
	for _, member := range append(group[1:len(group):len(group)], form) {
		for place := range group[0] {
			if member[place].Places != group[0][place].Places {
				differing[place] = true
			}
		}
	}
	return len(differing) <= 1
}

// sharePhrase says whether two forms hold the same things in the same order,
// which is the first condition for saying them as one.
func sharePhrase(first, other []quick.Count) bool {
	if len(first) != len(other) {
		return false
	}
	for place := range first {
		if first[place].Holds != other[place].Holds {
			return false
		}
	}
	return true
}

// appendNew adds a phrase the list does not have yet. Two forms of one length,
// such as one with separators and one without, are one count rather than
// "11 or 11".
func appendNew(said []string, phrase string) []string {
	if slices.Contains(said, phrase) {
		return said
	}
	return append(said, phrase)
}

// heldIn is the noun for what the places of a mask may hold.
func heldIn(holds quick.Holds) i18n.Key {
	switch holds {
	case quick.HoldsLetter:
		return i18n.QuickAboutLetters
	case quick.HoldsEither:
		return i18n.QuickAboutLettersOrDigits
	default:
		return i18n.QuickAboutDigits
	}
}

// panelWords are what the panel says, in the language of this screen.
func (v *View) panelWords() parts.PanelWords {
	return parts.PanelWords{
		Prompt:  v.text.T(i18n.QuickPickPrompt),
		Counted: v.text.T(i18n.QuickPickKinds),
		Matches: v.text.T(i18n.QuickPickMatches),
		Enter:   v.text.T(i18n.QuickPickEnter),
		Nothing: v.text.T(i18n.QuickPickNothing),
	}
}
