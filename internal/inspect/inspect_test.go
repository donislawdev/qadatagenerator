package inspect_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/inspect"
	"github.com/donislawdev/qadatagenerator/internal/quick"
)

// The values below are written out rather than generated, because each is a
// case somebody will paste: a correct number, the same number with its last
// digit changed, the forms people write by hand. The test further down covers
// what this build generates.
const (
	// peselValid is a PESEL of 14 May 1944, the tenth digit odd, so a man.
	peselValid = "44051401458"
	// peselBroken is the same number with the check digit 9 instead of 8.
	peselBroken = "44051401459"
	// peselOther is the number the Ministry of Finance works out digit by
	// digit, which the test beside the PESEL provider reproduces.
	peselOther = "02070803628"
	nipValid   = "1234563218"
	// nipDashedBroken is a tax number in the form with dashes, its check
	// digit 9 where it should be 8. No mask of the scheme has dashes.
	nipDashedBroken = "123-456-32-19"
	// nineDigits is a correct social security number and, with a wrong check
	// digit, a statistical number and a routing number.
	nineDigits = "123456789"
	// regonValid is nineDigits with the check digit the statistical number
	// calls for.
	regonValid = "123456785"
	ssnDashed  = "123-45-6789"
	ibanValid  = "PL61 1090 1014 0000 0712 1981 2874"
	ibanBroken = "PL61 1090 1014 0000 0712 1981 2875"
	// isbnValid is a book number, which is an article number as well.
	isbnValid = "9780306406157"
)

func inspectOne(t *testing.T, value string) inspect.Answer {
	t.Helper()
	result, refused := inspect.Inspect(inspect.Request{Values: []string{value}})
	if refused.Refused() {
		t.Fatalf("%q was refused: %+v", value, refused)
	}
	return result.Answers[0]
}

func kindsOf(answer inspect.Answer) []string {
	var kinds []string
	for _, reading := range answer.Readings {
		kinds = append(kinds, reading.Kind)
	}
	return kinds
}

func TestEachValueIsReadAsTheSchemeItsEvidencePointsTo(t *testing.T) {
	for _, each := range []struct {
		why     string
		value   string
		outcome inspect.Outcome
		basis   inspect.Basis
		kinds   []string
		digit   bool
	}{
		{"a correct PESEL", peselValid, inspect.Valid, inspect.ByValue, []string{"pesel"}, false},
		{"a PESEL with only its check digit wrong", peselBroken, inspect.Invalid, inspect.ByReadings,
			[]string{"pesel"}, true},
		{"a PESEL with a letter O for a nought is still a PESEL", "44O51401458", inspect.Invalid,
			inspect.ByReadings, []string{"pesel"}, false},
		{"a tax number with dashes and a wrong check digit fits no mask and is still a tax number",
			nipDashedBroken, inspect.Invalid, inspect.ByReadings, []string{"nip"}, true},
		{"an account number in groups of four with a wrong check digit", ibanBroken, inspect.Invalid,
			inspect.ByReadings, []string{"iban"}, true},
		{"an account number in groups of four", ibanValid, inspect.Valid, inspect.ByValue, []string{"iban"}, false},
		{"a social security number with dashes settles itself, no scheme with a check digit has dashes there",
			ssnDashed, inspect.Valid, inspect.ByValue, []string{"ssn"}, false},
		{"nine digits a social security number takes and two schemes with a check digit refuse",
			nineDigits, inspect.Ambiguous, inspect.ByReadings, []string{"aba", "regon", "ssn"}, false},
		{"nine digits a statistical number takes settle as one, the social security number is no evidence",
			regonValid, inspect.Valid, inspect.ByValue, []string{"regon"}, false},
		{"a book number is the narrower of the two schemes taking it", isbnValid, inspect.Valid,
			inspect.ByValue, []string{"isbn"}, false},
		{"a currency code", "EUR", inspect.Valid, inspect.ByValue, []string{"currency"}, false},
		{"a country in two letters", "PL", inspect.Valid, inspect.ByValue, []string{"country_code"}, false},
		{"a country in three letters is no currency", "POL", inspect.Valid, inspect.ByValue,
			[]string{"country_code"}, false},
		{"a country in three digits", "616", inspect.Valid, inspect.ByValue, []string{"country_code"}, false},
		{"three letters that are a currency and a country are correct either way", "MKD", inspect.Valid,
			inspect.ByReadings, []string{"country_code", "currency"}, false},
		{"three digits no country has on the list are passed over", "123", inspect.Unchecked,
			inspect.ByReadings, []string{"country_code"}, false},
		{"a KRS number settles itself, because no tax number opens with a nought", "0001286592", inspect.Valid,
			inspect.ByValue, []string{"krs"}, false},
		{"a tax number with a wrong check digit is not read as a KRS number as well", "1234563219",
			inspect.Invalid, inspect.ByReadings, []string{"nip"}, true},
		{"a word is nothing this build checks", "hello", inspect.Unrecognised, inspect.ByReadings, nil, false},
	} {
		got := inspectOne(t, each.value)
		if got.Outcome != each.outcome || got.Basis != each.basis || !slices.Equal(kindsOf(got), each.kinds) ||
			got.CheckDigitOnly() != each.digit {
			t.Errorf("%s: %q read as %v by %v with %v (check digit only %v), want %v by %v with %v (%v)",
				each.why, each.value, got.Outcome, got.Basis, kindsOf(got), got.CheckDigitOnly(),
				each.outcome, each.basis, each.kinds, each.digit)
		}
	}
}

func TestAValueNothingSettledIsReadAsTheKindOfTheList(t *testing.T) {
	result, _ := inspect.Inspect(inspect.Request{Values: []string{peselValid, peselOther, peselBroken, nipValid}})
	if result.ListKind != "pesel" {
		t.Fatalf("two PESELs of four make the list a list of %q, want pesel", result.ListKind)
	}
	broken := result.Answers[2]
	if broken.Basis != inspect.ByList || broken.Outcome != inspect.Invalid || !broken.CheckDigitOnly() {
		t.Errorf("the broken PESEL was read %v as %v (check digit only %v), want by the list, invalid, "+
			"check digit only", broken.Basis, broken.Outcome, broken.CheckDigitOnly())
	}
	apart := result.Answers[3]
	if apart.Outcome != inspect.Valid || !slices.Equal(kindsOf(apart), []string{"nip"}) || apart.ApartFromList != "pesel" {
		t.Errorf("the tax number in a list of PESELs was read as %v %v apart from %q, want a valid nip "+
			"apart from pesel", apart.Outcome, kindsOf(apart), apart.ApartFromList)
	}
	sum := result.Summary()
	want := inspect.Summary{Total: 4, Valid: 3, Invalid: 1, CheckDigitOnly: 1}
	if sum != want {
		t.Errorf("summary %+v, want %+v", sum, want)
	}
	if !result.Fails() {
		t.Error("a list with an invalid value has to fail")
	}
}

func TestAListOfBrokenNumbersIsNeverReadAsTheSchemeWithoutACheckDigit(t *testing.T) {
	// The case the corrected rules exist for: a social security number takes
	// almost any nine digits, so counting it as evidence made a list of broken
	// statistical numbers a list of correct social security numbers.
	result, _ := inspect.Inspect(inspect.Request{Values: []string{nineDigits, nineDigits}})
	if result.ListKind != "" {
		t.Errorf("a list nothing with a check digit accepts was given the kind %q", result.ListKind)
	}
	for _, answer := range result.Answers {
		if answer.Outcome == inspect.Valid {
			t.Errorf("%q was answered valid as %v", answer.Value, kindsOf(answer))
		}
	}
}

func TestANamedKindReadsEveryValueAsThatKind(t *testing.T) {
	result, refused := inspect.Inspect(inspect.Request{Values: []string{nineDigits, regonValid}, Kind: "regon"})
	if refused.Refused() {
		t.Fatalf("refused: %+v", refused)
	}
	first, second := result.Answers[0], result.Answers[1]
	if first.Basis != inspect.ByName || first.Outcome != inspect.Invalid || !first.CheckDigitOnly() {
		t.Errorf("%q under --kind regon: %v by %v, check digit only %v", first.Value, first.Outcome,
			first.Basis, first.CheckDigitOnly())
	}
	if second.Outcome != inspect.Valid || result.ListKind != "" {
		t.Errorf("%q under --kind regon: %v, list kind %q", second.Value, second.Outcome, result.ListKind)
	}
}

func TestARequestThatCannotBeAnsweredIsRefusedWithWhatWouldBeTaken(t *testing.T) {
	for _, each := range []struct {
		why  string
		req  inspect.Request
		kind inspect.RefusalKind
	}{
		{"no values", inspect.Request{}, inspect.NoValues},
		{"a kind this build does not have", inspect.Request{Values: []string{"1"}, Kind: "pesell"}, inspect.UnknownKind},
		{"a kind with no rule to break", inspect.Request{Values: []string{"1"}, Kind: "first_name"},
			inspect.KindWithoutScheme},
		{"more values than one request answers", inspect.Request{Values: make([]string, inspect.MaxValues+1)},
			inspect.TooMany},
	} {
		got := inspect.Check(each.req)
		if got.Kind != each.kind {
			t.Errorf("%s: refused as %v, want %v", each.why, got.Kind, each.kind)
		}
		if (each.kind == inspect.UnknownKind || each.kind == inspect.KindWithoutScheme) &&
			!slices.Equal(got.Allowed, inspect.Checkable()) {
			t.Errorf("%s: the refusal names %v as the kinds it would take", each.why, got.Allowed)
		}
		if _, refused := inspect.Inspect(each.req); refused.Kind != each.kind {
			t.Errorf("%s: Inspect refused as %v where Check said %v", each.why, refused.Kind, each.kind)
		}
	}
	if !slices.Contains(inspect.Checkable(), "pesel") || slices.Contains(inspect.Checkable(), "first_name") {
		t.Errorf("the checkable kinds are %v", inspect.Checkable())
	}
}

// TestEveryValueThisBuildProducesReadsBackAsValidAndAsItsOwnKind ties the mode
// to the generators: a value this tool writes that it then calls wrong, or
// calls something else, is the first thing a person trying both would find.
func TestEveryValueThisBuildProducesReadsBackAsValidAndAsItsOwnKind(t *testing.T) {
	checked := 0
	for _, kind := range inspect.Checkable() {
		for _, locale := range quick.Locales() {
			produced, err := quick.Run(quick.Request{Generator: kind, Locale: locale, Seed: "inspect", Count: 25})
			if err != nil {
				continue
			}
			for _, value := range produced {
				checked++
				got := inspectOne(t, value)
				if got.Outcome != inspect.Valid || !slices.Contains(kindsOf(got), kind) {
					t.Errorf("%s in %s wrote %q, which reads back as %v %v", kind, locale, value,
						got.Outcome, kindsOf(got))
				}
				named, _ := inspect.Inspect(inspect.Request{Values: []string{value}, Kind: kind})
				if named.Answers[0].Outcome != inspect.Valid {
					t.Errorf("%s wrote %q, which --kind %s answers %v", kind, value, kind, named.Answers[0].Outcome)
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no kind produced a value, so nothing was read back")
	}
}

func TestHostileValuesAreAnsweredAndNeverCrashTheMode(t *testing.T) {
	hostile := []string{"", " ", "\x00", "\xff\xfe", "ąęśćż", "PL", "PL00", "-", "1-", "  12  ",
		"0000-0000-0000-0000", "PL61 1090 1014 0000 0712 1981 287", strings.Repeat("9", 10000),
		strings.Repeat("A", 4096), "DE89 3704 0044 0532 0130 00", "12345678901234", "1234567", "1"}
	result, refused := inspect.Inspect(inspect.Request{Values: hostile})
	if refused.Refused() {
		t.Fatalf("refused: %+v", refused)
	}
	for _, answer := range result.Answers {
		inspect.Break(answer)
	}
	for _, kind := range inspect.Checkable() {
		named, _ := inspect.Inspect(inspect.Request{Values: hostile, Kind: kind})
		for _, answer := range named.Answers {
			inspect.Break(answer)
		}
	}
	german := result.Answers[slices.Index(hostile, "DE89 3704 0044 0532 0130 00")]
	if german.Outcome != inspect.Unchecked || !slices.Equal(kindsOf(german), []string{"iban"}) {
		t.Errorf("a German account number read as %v %v, want an iban recognised and not checked",
			german.Outcome, kindsOf(german))
	}
}

func TestTheSameRequestGivesTheSameAnswers(t *testing.T) {
	req := inspect.Request{Values: []string{peselValid, nineDigits, ibanBroken, "hello", peselBroken, isbnValid}}
	first, _ := inspect.Inspect(req)
	for range 3 {
		again, _ := inspect.Inspect(req)
		if !reflect.DeepEqual(first, again) {
			t.Fatalf("two inspections of one request differ:\n%+v\n%+v", first, again)
		}
	}
}

func TestOnlyAnAnswerThatFoundSomethingWrongOrNothingAtAllFails(t *testing.T) {
	for outcome, fails := range map[inspect.Outcome]bool{
		inspect.Valid: false, inspect.Unchecked: false,
		inspect.Invalid: true, inspect.Unrecognised: true, inspect.Ambiguous: true,
	} {
		if outcome.Fails() != fails {
			t.Errorf("%v fails %v, want %v", outcome, outcome.Fails(), fails)
		}
	}
	if len(inspect.Outcomes()) != 5 || inspect.Outcomes()[0] != inspect.Unrecognised {
		t.Errorf("the outcomes are %v", inspect.Outcomes())
	}
}

func TestAPESELIsBrokenIntoItsDateItsSerialItsGenderAndItsCheckDigit(t *testing.T) {
	broken, ok := inspect.Break(inspectOne(t, peselValid))
	if !ok {
		t.Fatal("a valid PESEL has no breakdown")
	}
	roles := make([]provider.PartRole, 0, len(broken.Parts))
	for _, part := range broken.Parts {
		roles = append(roles, part.Role)
	}
	wantRoles := []provider.PartRole{provider.PartBirthDate, provider.PartSerial, provider.PartGender, provider.PartCheckDigit}
	if !slices.Equal(roles, wantRoles) {
		t.Errorf("parts %v, want %v", roles, wantRoles)
	}
	if !broken.HasBirthDate || broken.BirthDate != (provider.Date{Year: 1944, Month: 5, Day: 14}) {
		t.Errorf("birth date %+v (read %v), want 1944-05-14", broken.BirthDate, broken.HasBirthDate)
	}
	if broken.Gender != provider.Male {
		t.Errorf("gender %q, want male", broken.Gender)
	}
	if !slices.Equal(broken.CheckDigits.At, []int{10}) || broken.CheckDigits.Written != "8" ||
		broken.CheckDigits.Correct != "8" {
		t.Errorf("check digits %+v", broken.CheckDigits)
	}
	if !broken.HarbourAsked || broken.Harbour != quick.HarbourNone {
		t.Errorf("a PESEL has no block set aside, so it may be somebody's: harbour %v asked %v",
			broken.Harbour, broken.HarbourAsked)
	}

	wrong, _ := inspect.Break(inspectOne(t, peselBroken))
	if wrong.CheckDigits.Written != "9" || wrong.CheckDigits.Correct != "8" || wrong.HarbourAsked {
		t.Errorf("a broken PESEL: check digits %+v, harbour asked %v", wrong.CheckDigits, wrong.HarbourAsked)
	}
	if _, ok := inspect.Break(inspectOne(t, nineDigits)); ok {
		t.Error("a value read three ways was given one breakdown")
	}
}

func TestWhetherAValueCouldBeSomebodysIsReadOffThatValue(t *testing.T) {
	produced, err := quick.Run(quick.Request{Generator: "ssn", Locale: "en-US", Seed: "inspect", Count: 1})
	if err != nil {
		t.Fatal(err)
	}
	reserved, _ := inspect.Break(inspectOne(t, produced[0]))
	if reserved.Harbour != quick.HarbourReserved {
		t.Errorf("an SSN this build wrote, %q, is in the reserved block, harbour %v", produced[0], reserved.Harbour)
	}
	outside, _ := inspect.Break(inspectOne(t, ssnDashed))
	if outside.Harbour != quick.HarbourNone {
		t.Errorf("%q is outside the reserved block and may be somebody's, harbour %v", ssnDashed, outside.Harbour)
	}
	code, _ := inspect.Break(inspectOne(t, "EUR"))
	if code.Harbour != quick.HarbourPublic {
		t.Errorf("a currency code names nobody, harbour %v", code.Harbour)
	}
}
