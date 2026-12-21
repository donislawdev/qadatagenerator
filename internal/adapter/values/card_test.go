package values

import (
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/intl"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// The payment card is the one scheme the registry draws as a list, and the
// provider draws on its own as well. Both are reached: a recipe through the
// registry, the corruption engine and its tests through the provider. So the
// two have to give the same number for the same row, or a dataset and the
// tests about it would be about different numbers.
func TestTheRegistryAndTheCardDrawTheSameNumber(t *testing.T) {
	const from = "card-registry-2026-11"
	source := New("en-US", from)
	for row := int64(0); row < 500; row++ {
		at := seed.Coordinate{Entity: "payment", Row: row, Field: "card", Purpose: "value"}
		registry, err := source.Produce(generate.Request{Generator: Card, At: at})
		if err != nil {
			t.Fatalf("row %d: the registry refused: %v", row, err)
		}
		own, err := (intl.Card{}).Generate(provider.Request{Source: seed.New(from), At: at})
		if err != nil {
			t.Fatalf("row %d: the provider refused: %v", row, err)
		}
		if registry != own {
			t.Fatalf("row %d: the registry drew %s and the provider %s", row, registry, own)
		}
	}
}

// A unique column of cards can hold eight rows and no more, and the plan says
// so before a row exists rather than running out of luck on the ninth.
func TestACardColumnKnowsHowManyNumbersItHas(t *testing.T) {
	domain, known := New("pl-PL", "x").DomainOf(generate.Request{Generator: Card})
	if !known {
		t.Fatal("the numbers of the payment card are a list this build holds, and their domain is unknown")
	}
	if want := int64(len((intl.Card{}).Published())); domain.Size != want {
		t.Errorf("the domain holds %d numbers where the list holds %d", domain.Size, want)
	}
}

// A field limited to fifteen characters takes the American Express numbers
// alone, by choosing among the list rather than cutting a number short, and a
// field too short for any of them is refused with a reason.
func TestALimitOnLengthChoosesAmongTheCards(t *testing.T) {
	source := New("en-US", "card-limit")
	for row := int64(0); row < 200; row++ {
		value, err := source.Produce(generate.Request{
			Generator: Card, MaxLength: 15, HasMaxLength: true, Unit: string(recipe.Characters),
			At: seed.Coordinate{Entity: "payment", Row: row, Field: "card", Purpose: "value"},
		})
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		if len(value) != 15 {
			t.Fatalf("row %d drew %s into a field of fifteen", row, value)
		}
	}
	_, err := source.Produce(generate.Request{
		Generator: Card, MaxLength: 14, HasMaxLength: true, Unit: string(recipe.Characters),
		At: seed.Coordinate{Entity: "payment", Row: 0, Field: "card", Purpose: "value"},
	})
	if err == nil {
		t.Error("a field of fourteen characters was given a card number, and none of them is that short")
	}
}

// cardRequest asks for the card of one row with the settings given.
func cardRequest(row int64, settings ...string) generate.Request {
	req := generate.Request{Generator: Card,
		At: seed.Coordinate{Entity: "payment", Row: row, Field: "card", Purpose: "value"}}
	for i := 0; i+1 < len(settings); i += 2 {
		req.Settings = append(req.Settings, recipe.Parameter{Name: settings[i], Value: settings[i+1]})
	}
	return req
}

// A brand draws that brand's numbers alone and a grouping writes them in the
// groups a card prints them in, so every value is still a published number
// once its separators are taken out. A unique column counts the numbers of the
// brand it was given, under a key of its own, so a limit on length remembered
// for one list is never handed to another (fitted.go).
func TestABrandAndAGroupingChooseAmongTheCards(t *testing.T) {
	source := New("en-US", "card-brand")
	amex := (intl.Card{}).PublishedOf("amex")
	drawn := map[string]bool{}
	for row := int64(0); row < 100; row++ {
		value, err := source.Produce(cardRequest(row, SettingBrand, "amex", SettingGrouping, groupingHyphens))
		if err != nil {
			t.Fatalf("row %d: %v", row, err)
		}
		if !slices.Contains(amex, strings.ReplaceAll(value, "-", "")) || len(value) != 17 ||
			strings.Count(value, "-") != 2 {
			t.Fatalf("row %d drew %s for American Express grouped with hyphens", row, value)
		}
		drawn[value] = true
	}
	if len(drawn) != len(amex) {
		t.Errorf("a hundred rows drew %d of the %d American Express numbers", len(drawn), len(amex))
	}
	for brand, want := range map[string]int{anyBrand: 8, "visa": 2, "jcb": 1} {
		domain, known := source.DomainOf(cardRequest(0, SettingBrand, brand))
		if !known || domain.Size != int64(want) {
			t.Errorf("a unique column of %s counts %d numbers (known %v), and the list holds %d",
				brand, domain.Size, known, want)
		}
	}
	whole, _ := source.DomainOf(cardRequest(0))
	grouped, _ := source.DomainOf(cardRequest(0, SettingGrouping, groupingSpaces))
	if whole.Key == grouped.Key || whole.Key != Card {
		t.Errorf("the lists are kept under %q and %q", whole.Key, grouped.Key)
	}
}

// A grouped number is longer than a number written together, so a field of
// sixteen characters takes none of them and the refusal says which list it
// looked in. A brand the list does not hold is refused naming the setting.
func TestACardSettingThatCannotBeMetIsRefused(t *testing.T) {
	source := New("en-US", "card-refused")
	limited := cardRequest(0, SettingGrouping, groupingSpaces)
	limited.MaxLength, limited.HasMaxLength, limited.Unit = 16, true, string(recipe.Characters)
	_, err := source.Produce(limited)
	if err == nil || !strings.Contains(err.Error(), "grouped with spaces") {
		t.Errorf("a field of sixteen was given a grouped number, or refused without saying why: %v", err)
	}
	_, err = source.Produce(cardRequest(0, SettingBrand, "diners"))
	if err == nil || !strings.Contains(err.Error(), `brand is "diners"`) {
		t.Errorf("a brand nobody listed was taken, or refused without naming it: %v", err)
	}
}
