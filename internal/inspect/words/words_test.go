package words

import (
	"slices"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/inspect"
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

// The rows of one value, through the mode the way both surfaces reach them: a
// PESEL with its last digit wrong has a row a part, the date and the gender
// said beside their digits, and the check digit the rest calls for.
//
// The same value with its check digit right is the canary: a Says that came
// out non-empty there would be a rule that says "should be" of every value.
func TestTheRowsOfAValueSayWhatItsPartsMean(t *testing.T) {
	rowsOf := func(value string) []Row {
		t.Helper()
		result, refused := inspect.Inspect(inspect.Request{Values: []string{value}, Kind: "pesel"})
		if refused.Refused() {
			t.Fatalf("refused: %+v", refused)
		}
		broken, ok := inspect.Break(result.Answers[0])
		if !ok {
			t.Fatalf("%s has no breakdown", value)
		}
		return Rows(i18n.English, value, broken)
	}
	want := []Row{
		{Name: "Date of birth", Written: "440514", Says: "1944-05-14"},
		{Name: "Serial number", Written: "014"},
		{Name: "Gender digit", Written: "5", Says: "male"},
		{Name: "Check digit", Written: "9", Says: "should be 8"},
	}
	got := rowsOf("44051401459")
	if !slices.Equal(got, want) {
		t.Errorf("rows\n%+v\nwant\n%+v", got, want)
	}
	if right := rowsOf("44051401458"); len(right) != len(want) || right[3].Says != "" {
		t.Errorf("a right check digit is said to need changing: %+v", right)
	}
	for _, carried := range []provider.Gender{provider.Female, provider.Male} {
		if word := gender(i18n.English, carried); word == "" || word == string(genders[carried]) {
			t.Errorf("the gender %q has no word of the catalogue: %q", carried, word)
		}
	}
	if word := gender(i18n.English, provider.Unknown); word != "" {
		t.Errorf("a value carrying no gender is said to carry %q", word)
	}
}

func TestACheckDigitPartOfTwoIsCalledByThePlural(t *testing.T) {
	one := Part(i18n.English, provider.Part{Role: provider.PartCheckDigit, Start: 10, End: 11})
	two := Part(i18n.English, provider.Part{Role: provider.PartCheckDigit, Start: 2, End: 4})
	if one == two || one != i18n.English.T(i18n.InspectPartCheckDigit) || two != i18n.English.T(i18n.InspectPartCheckDigits) {
		t.Errorf("one check digit is %q and two are %q", one, two)
	}
}
