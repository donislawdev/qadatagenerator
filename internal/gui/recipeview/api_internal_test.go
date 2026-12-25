package recipeview

import (
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/storage"

	"github.com/donislawdev/qadatagenerator/internal/adapter/openapi"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
)

// storeAPI is an API with two operations that take data, one that takes none,
// a token, a part of an address to fill in and a list a recipe cannot describe.
const storeAPI = `openapi: 3.1.0
servers: [ { url: "https://api.store.example/v1" } ]
security: [ { token: [] } ]
paths:
  /customers:
    get: { operationId: listCustomers }
    post:
      operationId: createCustomer
      requestBody: { content: { application/json: { schema: { $ref: "#/components/schemas/Customer" } } } }
  /customers/{customerId}:
    put:
      operationId: replaceCustomer
      requestBody: { content: { application/json: { schema: { $ref: "#/components/schemas/Tagged" } } } }
components:
  securitySchemes: { token: { type: http, scheme: bearer } }
  schemas:
    Customer: { type: object, required: [email], properties: { email: { type: string, format: email }, city: { type: string } } }
    Tagged: { type: object, required: [tags], properties: { email: { type: string }, tags: { type: array, items: { type: string } } } }
`

// The answers of the question about an operation.
const answerMake = 1

func storeFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "store.yaml")
	put(t, path, storeAPI)
	return path
}

// 🔴 The description of an API opened here becomes a recipe for the operation
// and the locale that were chosen, one that is in no file, and what the
// description says about sending is filled in.
func TestARecipeIsMadeFromTheDescriptionOfAnAPI(t *testing.T) {
	view, _ := filed(t)
	path := storeFile(t)

	view.file.openAPI(path)
	if view.file.asked() == nil || !strings.Contains(view.file.asked().Says(), "store.yaml") {
		t.Fatalf("the screen does not ask which operation of the file: %v", view.file.asked())
	}
	if got := strings.Join(view.file.choosing.operation.Options, ", "); got != "createCustomer, replaceCustomer" {
		t.Fatalf("the operations to choose from are %s", got)
	}
	view.file.choosing.operation.SetSelected("replaceCustomer")
	view.file.choosing.locale.SetSelected("pl-PL")
	answer(t, view, answerMake)

	for _, want := range []string{"replaceCustomer", "locale: pl-PL", "generator: email"} {
		if !strings.Contains(view.editor.Text, want) {
			t.Errorf("the recipe does not carry %q\n%s", want, view.editor.Text)
		}
	}
	if view.file.kept.Path != "" || !view.file.unsaved() {
		t.Errorf("the recipe is said to be in the file %q, and unsaved is %v", view.file.kept.Path, view.file.unsaved())
	}
	if said := view.file.asked(); said == nil || !strings.Contains(said.Says(), "The API requires tags") ||
		!strings.Contains(said.Says(), "stands for customerId") {
		t.Errorf("the screen does not say what the API would refuse: %v", said)
	}
	if view.verdict.answer.Refused != nil || len(view.verdict.answer.Report.Problems) != 0 {
		t.Errorf("the recipe is not one this build runs: %v %v", view.verdict.answer.Refused, view.verdict.answer.Report.Problems)
	}

	if view.goes.sends.Asked() {
		t.Error("a tool to send with was chosen, and nobody asked for one")
	}
	view.goes.sends.ChooseTool(requests.Curl)
	wanted := view.goes.sends.Wanted()
	if strings.Join(wanted.Addresses, " ") != "https://api.store.example/v1/customers/1" || wanted.Method != "PUT" ||
		wanted.Auth != requests.Bearer {
		t.Errorf("the requests would go to %v by %s with %q", wanted.Addresses, wanted.Method, wanted.Auth)
	}
}

// Open and a drop take a description too, and a recipe nobody saved is asked
// about once there is another to put in its place.
func TestADescriptionDroppedOnARecipeAsksBeforeItTakesTheField(t *testing.T) {
	view, _ := filed(t)
	path := storeFile(t)
	view.file.open(path)
	answer(t, view, answerCancel)
	if view.editor.Text != "" || view.file.asked() != nil {
		t.Fatalf("cancelling left %q in the field", view.editor.Text)
	}

	view.SetRecipe("mine: 1\n")
	for _, one := range []struct {
		says int
		mine bool
	}{{answerCancel, true}, {answerDiscard, false}} {
		view.Dropped([]fyne.URI{storage.NewFileURI(path)})
		answer(t, view, answerMake)
		if view.editor.Text != "mine: 1\n" {
			t.Fatal("the recipe on the screen went before anybody was asked about it")
		}
		answer(t, view, one.says)
		if kept := view.editor.Text == "mine: 1\n"; kept != one.mine {
			t.Errorf("after answer %d the field holds %q", one.says, view.editor.Text)
		}
	}
	if view.file.asked() != nil {
		t.Errorf("nothing is wrong with createCustomer, and the screen says %q", view.file.asked().Says())
	}
}

// What cannot be made into a recipe is said, and the screen stays as it was.
func TestAFileNoRecipeCanBeMadeFromIsRefused(t *testing.T) {
	read := func(view *View, path string) { view.file.openAPI(path) }
	drop := func(view *View, path string) { view.Dropped([]fyne.URI{storage.NewFileURI(path)}) }
	for _, one := range []struct {
		name, text, says string
		take             func(*View, string)
	}{
		{"a recipe through the button for an API", cleanEnough, "openapi", read},
		{"the format before", `{"swagger":"2.0"}`, "Swagger 2.0", drop},
		{"an API that takes no data", "openapi: 3.0.0\npaths: { /a: { get: { operationId: list } } }\n", "no operation", drop},
		{"a description that breaks off", "openapi: 3.0.0\npaths: { /a: [\n", "YAML", drop},
	} {
		view, _ := filed(t)
		path := filepath.Join(t.TempDir(), "file")
		put(t, path, one.text)
		one.take(view, path)
		if view.file.asked() == nil || !strings.Contains(view.file.asked().Says(), one.says) {
			t.Errorf("%s: the screen does not say %q but %v", one.name, one.says, view.file.asked())
		}
		if view.editor.Text != "" || view.file.opening != "" {
			t.Errorf("%s: the field holds %q and %q is still being opened", one.name, view.editor.Text, view.file.opening)
		}
	}
}

// 🔴 Every row of the list is an operation of its own. The list goes by the text
// it shows, so two rows alike would make a recipe for the wrong one.
func TestEveryOperationInTheListIsItsOwn(t *testing.T) {
	body := `{"requestBody":{"content":{"application/json":{"schema":{"type":"object"}}}},"operationId":"save"}`
	long := "/" + strings.Repeat("x", 400)
	document, err := openapi.Read("a.json", []byte(`{"openapi":"3.0.0","paths":{`+
		`"/v1/pets":{"post":`+body+`},"/api/v1/orders/{id}":{"put":`+body+`},"/v2/pets/{id}":{"put":`+body+`},`+
		`"`+long+`a":{"post":`+body+`},"`+long+`b":{"post":`+body+`}}}`))
	if err != nil {
		t.Fatal(err)
	}
	about := Describes(document)
	choices := choicesOf(about.usable)
	seen, groups := map[string]bool{}, []string{}
	for _, choice := range choices {
		if seen[choice.Value] {
			t.Errorf("two rows say %q", choice.Value)
		}
		seen[choice.Value] = true
		if len(groups) == 0 || groups[len(groups)-1] != choice.Group {
			groups = append(groups, choice.Group)
		}
	}
	if len(choices) != 5 || len(groups) != 3 || strings.Join(groups[:2], " ") != "pets orders" {
		t.Errorf("%d rows stand under %q", len(choices), groups)
	}
	if about.usable[1].Path != "/v2/pets/{id}" || choices[1].Value != "PUT /v2/pets/{id}" {
		t.Errorf("the second row says %q for %s", choices[1].Value, about.usable[1].Path)
	}
}
