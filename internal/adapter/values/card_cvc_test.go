package values

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// cardCVCRequest asks for the code of one row, beside the card given, or beside
// none when it is empty, for the brand given, or for the default when that is
// empty.
func cardCVCRequest(row int64, card, brand string) generate.Request {
	req := generate.Request{Generator: CardCVC,
		At: seed.Coordinate{Entity: "payment", Row: row, Field: "cvc", Purpose: "value"}}
	if card != "" {
		req.Agrees = provider.NewAgreement(map[string]string{provider.RoleCardNumber: card})
	}
	if brand != "" {
		req.Settings = []recipe.Parameter{{Name: SettingBrand, Value: brand}}
	}
	return req
}

// limited is that request for a field of so many characters.
func limited(req generate.Request, length int) generate.Request {
	req.MaxLength, req.HasMaxLength = length, true
	return req
}

// The promise of the kind: the code has the length the card beside it asks for,
// however the number is written, whatever the setting says, and the setting
// answers only for a row with no card.
func TestASecurityCodeHasTheLengthOfTheCardOfItsRow(t *testing.T) {
	source := New("en-US", "for-the-test")
	for _, test := range []struct {
		name, card, brand string
		digits            int
	}{
		{"nothing beside it", "", "", 3},
		{"any brand asked for", "", "any", 3},
		{"visa asked for", "", "visa", 3},
		{"amex asked for", "", "amex", 4},
		{"a visa beside it", "4242424242424242", "", 3},
		{"an amex beside it", "378282246310005", "", 4},
		{"an amex in groups with spaces", "3782 822463 10005", "", 4},
		{"an amex in groups with hyphens", "3782-822463-10005", "", 4},
		{"a visa in groups", "4242 4242 4242 4242", "", 3},
		{"the card wins over the setting", "4242424242424242", "amex", 3},
		{"and the other way round", "378282246310005", "visa", 4},
		{"fifteen digits of nobody known", "123456789012345", "", 3},
	} {
		for row := range int64(20) {
			code, err := source.Produce(cardCVCRequest(row, test.card, test.brand))
			if err != nil {
				t.Fatalf("%s, row %d: %v", test.name, row, err)
			}
			if len(code) != test.digits || !wholeDigits(code) {
				t.Errorf("%s, row %d: got %q, want %d digits", test.name, row, code, test.digits)
				break
			}
		}
	}
}

// Every brand the setting offers has a code of the length its own numbers ask
// for, so the two ways of saying which card it is cannot disagree.
func TestABrandAndItsNumbersAskForTheSameSecurityCode(t *testing.T) {
	card := intl.Card{}
	for _, brand := range card.Brands() {
		asked, err := cardCVCDigits(cardCVCRequest(0, "", brand.Key))
		if err != nil {
			t.Fatalf("%s: %v", brand.Key, err)
		}
		for _, number := range card.PublishedOf(brand.Key) {
			if beside := card.SecurityCodeDigits(number); beside != asked {
				t.Errorf("a %s number ending %s asks for %d digits and the setting for %d",
					brand.Name, number[len(number)-4:], beside, asked)
			}
		}
	}
}

// A code keeps the noughts it begins with. Two hundred rows hold a code below a
// hundred for certain with this seed, and a code written as a number would come
// out shorter there.
func TestASecurityCodeKeepsTheNoughtsItBeginsWith(t *testing.T) {
	source := New("en-US", "for-the-test")
	padded := 0
	for row := range int64(200) {
		code, err := source.Produce(cardCVCRequest(row, "", ""))
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(code, "0") {
			padded++
		}
	}
	if padded == 0 {
		t.Error("two hundred codes and not one begins with a nought, so nothing here shows they are kept")
	}
}

// The same seed gives the same codes. Written out, because a dataset somebody
// keeps in a repository is these values and no others.
func TestTheSecurityCodesOfASeedStay(t *testing.T) {
	source := New("en-US", "stays")
	var three, four []string
	for row := range int64(4) {
		code, err := source.Produce(cardCVCRequest(row, "", ""))
		if err != nil {
			t.Fatal(err)
		}
		three = append(three, code)
		if code, err = source.Produce(cardCVCRequest(row, "", "amex")); err != nil {
			t.Fatal(err)
		}
		four = append(four, code)
	}
	if want := []string{"741", "072", "925", "362"}; !slices.Equal(three, want) {
		t.Errorf("the codes of three digits moved: got %q, want %q", three, want)
	}
	if want := []string{"3741", "7072", "5925", "5362"}; !slices.Equal(four, want) {
		t.Errorf("the codes of four digits moved: got %q, want %q", four, want)
	}
}

// A field shorter than the code is refused with the length it needs, and the
// plan hears it from the domain before a row is written. A code cut to fit
// would be the very value a form is supposed to refuse.
func TestAFieldShorterThanTheSecurityCodeIsRefused(t *testing.T) {
	source := New("en-US", "for-the-test")
	for _, test := range []struct {
		name     string
		req      generate.Request
		sentence string
	}{
		{"three digits in two", limited(cardCVCRequest(0, "", ""), 2), "has 3 digits, and cvc accepts 2"},
		{"an amex in three", limited(cardCVCRequest(0, "378282246310005", ""), 3),
			"American Express card has 4 digits, and cvc accepts 3"},
	} {
		if _, err := source.Produce(test.req); err == nil || !strings.Contains(err.Error(), test.sentence) {
			t.Errorf("%s: got %v, want a refusal saying %q", test.name, err, test.sentence)
		}
		if domain, known := source.DomainOf(test.req); !known || domain.Size != 0 {
			t.Errorf("%s: the domain is %d values, %v, so the plan would not refuse it first",
				test.name, domain.Size, known)
		}
	}
	if _, err := source.Produce(limited(cardCVCRequest(0, "", ""), 3)); err != nil {
		t.Errorf("a field of exactly three was refused: %v", err)
	}
	if _, err := source.Produce(cardCVCRequest(0, "", "diners")); err == nil ||
		!strings.Contains(err.Error(), `brand is "diners"`) {
		t.Errorf("a brand off the list was answered with %v", err)
	}
}

// A unique column can count its codes: every code of the length, once, written
// as the draw writes it, under a name of its own for each length.
func TestTheDomainOfASecurityCodeIsEveryCodeOfItsLength(t *testing.T) {
	source := New("en-US", "for-the-test")
	keys := map[string]bool{}
	for card, size := range map[string]int64{"4242424242424242": 1000, "378282246310005": 10000} {
		domain, known := source.DomainOf(cardCVCRequest(0, card, ""))
		if !known || domain.Size != size {
			t.Fatalf("beside the card ending %s the domain is %d, %v, want %d",
				card[len(card)-4:], domain.Size, known, size)
		}
		keys[domain.Key] = true
		digits := len(strconv.FormatInt(size, 10)) - 1
		if first, last := domain.At(0), domain.At(size-1); first != strings.Repeat("0", digits) ||
			last != strings.Repeat("9", digits) {
			t.Errorf("the codes run from %q to %q", first, last)
		}
	}
	if len(keys) != 2 {
		t.Errorf("the codes of three and four digits share a name, so a walk would mix them: %v", keys)
	}
}
