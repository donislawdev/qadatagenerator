package words

import (
	"fmt"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// A scheme with more than one form says every length once and the noun once,
// and forms holding different things say each with its own noun.
//
// The masks are built from the constants rather than typed, for the reason the
// guard over the mask reader gives: a case written in an old mask character and
// still passing would be a guard over a language nothing else speaks.
func TestAKindWithSeveralFormsSaysEachLengthOnce(t *testing.T) {
	digits := func(n int) string { return strings.Repeat(string(provider.MaskDigit), n) }
	letters := func(n int) string { return strings.Repeat(string(provider.MaskLetter), n) }
	either := func(n int) string { return strings.Repeat(string(provider.MaskAlnum), n) }
	for _, each := range []struct {
		why   string
		masks []string
		said  string
	}{
		{"one form", []string{digits(11)}, "11 digits"},
		{"two lengths of digits", []string{digits(15), digits(16)}, "15 or 16 digits"},
		{"one length written two ways", []string{digits(4) + "-" + digits(4), digits(8)}, "8 digits"},
		{"one length written two ways, not one after the other",
			[]string{digits(8), digits(9), digits(4) + "-" + digits(4)}, "8 or 9 digits"},
		{"forms holding different things", []string{digits(9), either(17)},
			"9 digits or 17 letters or digits"},
		{"letters that are always letters", []string{letters(3) + digits(6)}, "3 letters and 6 digits"},
		{"kinds in the order the value has them", []string{digits(4) + letters(2)}, "4 digits and 2 letters"},
		{"kinds that take turns, counted once each",
			[]string{letters(1) + digits(1) + letters(1) + " " + digits(1) + letters(1) + digits(1)},
			"3 letters and 3 digits"},
		{"two forms differing in one count", []string{letters(2) + digits(6), letters(3) + digits(6)},
			"2 or 3 letters and 6 digits"},
		{"the BIC, a branch more or not", []string{letters(6) + either(2), letters(6) + either(5)},
			"6 letters and 2 or 5 letters or digits"},
		{"two forms differing in two counts stay apart",
			[]string{letters(2) + digits(6), letters(3) + digits(7)},
			"2 letters and 6 digits or 3 letters and 7 digits"},
		{"each differing from the first in another place stays apart",
			[]string{letters(2) + digits(6), letters(3) + digits(6), letters(2) + digits(7)},
			"2 or 3 letters and 6 digits or 2 letters and 7 digits"},
		{"a form with nothing that varies says nothing", []string{"PL"}, ""},
		{"no form at all", nil, ""},
	} {
		if got := Length(i18n.English, each.masks); got != each.said {
			t.Errorf("%s: %q reads %q, where it has to read %q", each.why, each.masks, got, each.said)
		}
	}
}

// Every mask of every kind has at least two places of each kind it holds,
// because the nouns are plural (Length). Walked over every locale rather than
// the one a screen opens on, since the command line describes every kind.
func TestNoMaskOfThisBuildWouldReadOneLetters(t *testing.T) {
	walked := 0
	for _, locale := range quick.Locales() {
		for _, generator := range quick.Generators(locale) {
			about := quick.Describe(generator, locale)
			for _, mask := range about.Masks {
				walked++
				for _, count := range quick.Places(mask) {
					if count.Places < 2 {
						t.Errorf("%s has the mask %q with a single place of one kind, which reads %q. "+
							"Give words.Length singular nouns before such a mask",
							generator, mask, Length(i18n.English, about.Masks))
					}
				}
			}
		}
	}
	if walked == 0 {
		t.Fatal("no kind of this build has a mask, so this walked nothing")
	}
}

// harbourProblems says what is wrong with a register of words about harbours:
// an answer with no words, and two answers sharing a mark or a sentence, which
// would make two different claims read as one.
func harbourProblems(register map[quick.Harbour]HarbourWords, answers []quick.Harbour) []string {
	var problems []string
	marks, sentences := map[i18n.Key]quick.Harbour{}, map[i18n.Key]quick.Harbour{}
	for _, answer := range answers {
		said, found := register[answer]
		if !found {
			problems = append(problems, fmt.Sprintf("the answer %d has no words", answer))
			continue
		}
		if other, taken := marks[said.Mark]; taken {
			problems = append(problems, fmt.Sprintf("the answers %d and %d share the mark %s", other, answer, said.Mark))
		}
		if other, taken := sentences[said.Said]; taken {
			problems = append(problems, fmt.Sprintf("the answers %d and %d share the sentence %s", other, answer, said.Said))
		}
		marks[said.Mark], sentences[said.Said] = answer, answer
	}
	return problems
}

// Every answer the mode gives has words of its own, and every kind of this
// build gets an answer that has words rather than the fallback.
//
// The answers are walked from the first constant to the last. An answer added
// after HarbourPublic would be missed by that walk, so the second half asks
// every kind for its answer as well: an answer that some kind gives and this
// file has no words for fails there.
func TestEveryAnswerAboutAHarbourHasWordsOfItsOwn(t *testing.T) {
	var answers []quick.Harbour
	for answer := quick.HarbourNone; answer <= quick.HarbourPublic; answer++ {
		answers = append(answers, answer)
	}

	// The canary: the check has to fail on a register missing an answer and on
	// one where two answers share a mark, or it would pass on anything.
	missing := map[quick.Harbour]HarbourWords{}
	shared := map[quick.Harbour]HarbourWords{}
	for answer, said := range harbours {
		if answer != quick.HarbourPublic {
			missing[answer] = said
		}
		shared[answer] = said
	}
	shared[quick.HarbourPublic] = HarbourWords{Mark: harbours[quick.HarbourTestOnly].Mark, Said: i18n.QuickAboutRangePublic}
	if len(harbourProblems(missing, answers)) == 0 || len(harbourProblems(shared, answers)) == 0 {
		t.Fatal("the check passed a register with an answer missing or a mark shared, so it checks nothing")
	}

	for _, problem := range harbourProblems(harbours, answers) {
		t.Error(problem)
	}
	for _, locale := range quick.Locales() {
		for _, generator := range quick.Generators(locale) {
			about := quick.Describe(generator, locale)
			if about.Scheme == "" {
				continue
			}
			if _, found := harbours[about.Harbour()]; !found {
				t.Errorf("%s answers %d, which has no words here", generator, about.Harbour())
			}
		}
	}
}

// A group this build does not know has no heading rather than a key standing
// in for one, and a known one is the words of the catalogue.
func TestAGroupIsReadUnderTheWordsOfTheCatalogue(t *testing.T) {
	if got := Group(i18n.English, quick.Group{}); got != "" {
		t.Errorf("a group this build does not know reads %q", got)
	}
	poland := quick.Group{Kind: quick.GroupCountry, Country: "PL"}
	if got := Group(i18n.English, poland); got == "" || strings.Contains(got, ".") {
		t.Errorf("Poland reads %q, which is not the words of the catalogue", got)
	}
}
