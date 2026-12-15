package words

import (
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// TestEveryRoleAndEveryAnswerHasWordsOfItsOwn closes both registers against
// what the domain and the mode declare, in both directions: a role a scheme
// can name with no words here would be drawn as a code, and words for a role
// nobody has are a sentence translated for nothing.
func TestEveryRoleAndEveryAnswerHasWordsOfItsOwn(t *testing.T) {
	declared := map[provider.PartRole]bool{}
	for _, role := range provider.PartRoles() {
		declared[role] = true
		if _, found := parts[role]; !found {
			t.Errorf("the role %q has no words, so a part of it is drawn as its code", role)
		}
	}
	for role := range parts {
		if !declared[role] {
			t.Errorf("words for the role %q, which the domain does not declare", role)
		}
	}
	for answer := quick.HarbourNone; answer <= quick.HarbourPublic; answer++ {
		if _, found := harbours[answer]; !found {
			t.Errorf("the answer %v has no sentence", answer)
		}
	}
	if len(harbours) != int(quick.HarbourPublic)+1 {
		t.Errorf("%d sentences for %d answers", len(harbours), int(quick.HarbourPublic)+1)
	}
	said := map[string]provider.PartRole{}
	for role, key := range parts {
		word := i18n.English.T(key)
		if word == string(key) {
			t.Errorf("the role %q is worded by %q, which the catalogue does not carry", role, key)
		}
		if other, taken := said[word]; taken {
			t.Errorf("the roles %q and %q are both called %q", role, other, word)
		}
		said[word] = role
	}
}

func TestACheckDigitPartOfTwoIsCalledByThePlural(t *testing.T) {
	one := Part(i18n.English, provider.Part{Role: provider.PartCheckDigit, Start: 10, End: 11})
	two := Part(i18n.English, provider.Part{Role: provider.PartCheckDigit, Start: 2, End: 4})
	if one == two || one != i18n.English.T(i18n.InspectPartCheckDigit) || two != i18n.English.T(i18n.InspectPartCheckDigits) {
		t.Errorf("one check digit is %q and two are %q", one, two)
	}
}
