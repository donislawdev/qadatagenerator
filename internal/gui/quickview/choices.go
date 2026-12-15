package quickview

import (
	"slices"
	"sort"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/quick"
	"github.com/donislawdev/qadatagenerator/internal/quick/words"
)

// What the list of kinds offers, apart from the screen that shows it.
//
// The kinds are grouped under headings and each carries the written form of a
// value beside it, so that a person choosing among dozens has something to
// recognise besides a name (DEC-244). Every fact here is read off the mode:
// the group from quick.Describe, the written form from the mask a scheme
// declares. The words come from quick/words, which the command line and the
// website read too, and this file adds the order, which is the half that
// belongs to a surface.

// choices are the kinds of this locale, grouped and ordered for the panel.
func (v *View) choices() []parts.Choice {
	described := make([]quick.Description, 0, len(v.generators))
	for _, generator := range v.generators {
		described = append(described, quick.Describe(generator, v.locale))
	}
	home, topics := quick.CountryOf(v.locale), quick.Topics()
	sort.SliceStable(described, func(i, j int) bool {
		left, right := groupRank(described[i].Group, home, topics), groupRank(described[j].Group, home, topics)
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
			Detail: v.text.T(i18n.KindKey(about.Generator)),
			Note:   words.Length(v.text, about.Masks),
			Group:  v.groupName(about.Group),
		})
	}
	return choices
}

// groupRank is the order of the headings: the country of the locale first,
// then the other countries, then what belongs to no country, then the shelves
// in the order the register lists them (quick.Topics).
//
// # Why the locale's country comes first
//
// Because the locale is the one thing on this screen that was chosen before
// the kind, and a person who set it to Polish is more likely after a PESEL than
// after an SSN. It is an order, not a filter: the other countries stay a
// scroll away.
//
// # Why the shelves are not listed here
//
// Because a new shelf would then be a new case in two switches of this file
// and a new constant beside them, and it was until 2026-12-15 (DEC-372). The
// register orders its shelves once, and this reads the order.
func groupRank(group quick.Group, home string, topics []string) int {
	switch group.Kind {
	case quick.GroupCountry:
		if group.Country == home {
			return rankHome
		}
		return rankOtherCountry
	case quick.GroupInternational:
		return rankInternational
	case quick.GroupTopic:
		if at := slices.Index(topics, group.Topic); at >= 0 {
			return rankTopics + at
		}
	}
	return rankTopics + len(topics)
}

// The order of the headings before the shelves, first to last. The shelves
// follow from rankTopics, and a group this build does not know comes last.
const (
	rankHome = iota
	rankOtherCountry
	rankInternational
	rankTopics
)

// groupName is the heading a group is read under, in the language of this
// screen (words.Group).
func (v *View) groupName(group quick.Group) string { return words.Group(v.text, group) }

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
