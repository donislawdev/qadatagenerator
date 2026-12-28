package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// shopAPI describes two operations that take data: one a recipe can describe
// whole, and one with a required list it cannot.
const shopAPI = `openapi: 3.0.3
info: { title: Shop, version: "1" }
servers: [ { url: "https://api.shop.example/v1" } ]
security: [ { token: [] } ]
paths:
  /customers:
    post:
      operationId: createCustomer
      requestBody:
        content:
          application/json:
            schema:
              type: object
              required: [email]
              properties:
                email: { type: string, format: email, maxLength: 80 }
                city: { type: string }
                plan: { type: string, enum: [free, pro] }
  /pets/{petId}:
    put:
      operationId: updatePet
      requestBody:
        content:
          application/json:
            schema:
              type: object
              required: [name, photoUrls]
              properties:
                name: { type: string }
                photoUrls: { type: array, items: { type: string } }
components:
  securitySchemes: { token: { type: http, scheme: bearer } }
`

// TestARecipeMadeFromAnAPIGoesStraightIntoGenerate walks the path the help
// shows: the recipe is all there is on the data channel, and generate takes it
// as it is, with the command the log gives.
func TestARecipeMadeFromAnAPIGoesStraightIntoGenerate(t *testing.T) {
	dir := t.TempDir()
	path := documentIn(t, dir, "openapi.yaml", []byte(shopAPI))
	made := run(commandRecipe, path, "--operation", "createCustomer", "--locale", "pl-PL")
	if made.code != int(codeOK) {
		t.Fatalf("it ended with %d: %s", made.code, made.log)
	}
	if strings.Contains(made.data, dir) || !strings.Contains(made.data, "openapi.yaml") {
		t.Errorf("the recipe names the folder of the description, or not its file\n%s", made.data)
	}
	if !strings.Contains(made.data, "locale: pl-PL\n") {
		t.Errorf("the recipe is for another locale\n%s", made.data)
	}
	for _, said := range []string{"3 fields in 1 table", "qadg generate recipe.yaml --out data --requests curl " +
		"--url https://api.shop.example/v1/customers --auth bearer"} {
		if !strings.Contains(made.log, said) {
			t.Errorf("the log does not say %q: %s", said, made.log)
		}
	}
	if strings.Contains(made.log, prefixWarning) {
		t.Errorf("it warns about a recipe nothing is wrong with: %s", made.log)
	}

	recipe, out := documentIn(t, dir, "recipe.yaml", []byte(made.data)), filepath.Join(dir, "data")
	got := run(commandGenerate, recipe, "--out", out, "--requests", "curl", "--url", "https://api.shop.example/v1/customers",
		"--auth", "bearer")
	if got.code != int(codeOK) {
		t.Fatalf("generate ended with %d: %s", got.code, got.log)
	}
	if _, err := os.Stat(filepath.Join(out, "requests.curl")); err != nil {
		t.Error(err)
	}
}

// TestThePolicyOfferedInARecipeWorksOnceUncommented holds the four lines at the
// end to what the sentence above them says.
func TestThePolicyOfferedInARecipeWorksOnceUncommented(t *testing.T) {
	dir := t.TempDir()
	made := run(commandRecipe, documentIn(t, dir, "openapi.yaml", []byte(shopAPI)), "--operation", "createCustomer")
	before, after, found := strings.Cut(made.data, "#policy:\n")
	if !found || strings.Count(after, "#") != 3 {
		t.Fatalf("the recipe does not end with a policy of four lines\n%s", made.data)
	}
	whole := before + "policy:\n" + strings.ReplaceAll(after, "#", "")
	got := run(commandGenerate, documentIn(t, dir, "recipe.yaml", []byte(whole)), "--out", filepath.Join(dir, "data"))
	if got.code != int(codeOK) || !strings.Contains(got.log, "damage") {
		t.Errorf("it ended with %d: %s\n%s", got.code, got.log, whole)
	}
}

// TestTheRecipeOfAnAPIWarnsWhatTheAPIWouldRefuse covers what a person has to
// know before sending: a required list with no field, and an address with a
// part made up.
func TestTheRecipeOfAnAPIWarnsWhatTheAPIWouldRefuse(t *testing.T) {
	got := invoke(Environment{Stdin: strings.NewReader(shopAPI)}, commandRecipe, "-", "--operation", "put /pets/{petId}")
	if got.code != int(codeOK) {
		t.Fatalf("it ended with %d: %s", got.code, got.log)
	}
	for _, said := range []string{prefixWarning + "the API requires photoUrls", "stands for petId",
		"--url https://api.shop.example/v1/pets/1 --method PUT"} {
		if !strings.Contains(got.log, said) {
			t.Errorf("the log does not say %q: %s", said, got.log)
		}
	}
	if !strings.Contains(got.data, "made from standard input.") {
		t.Errorf("the recipe does not say where it came from\n%s", got.data)
	}
}

func TestRecipeRefusesWhatItCannotRead(t *testing.T) {
	dir := t.TempDir()
	path := documentIn(t, dir, "openapi.yaml", []byte(shopAPI))
	for _, one := range []struct {
		name string
		args []string
		code exitCode
		says []string
	}{
		{"no file", nil, codeUsage, []string{"exactly one description", "or -"}},
		{"two files", []string{path, path}, codeUsage, []string{"exactly one description"}},
		{"an address", []string{"HTTPS://api.shop.example/openapi.json"}, codeUsage, []string{"makes no connections", "save the description"}},
		{"a folder", []string{dir}, codeIO, []string{"is a folder"}},
		{"a file that is not there", []string{filepath.Join(dir, "none.yaml")}, codeIO, []string{"cannot read"}},
		{"no operation named", []string{path}, codeUsage, []string{"more than one operation", "createCustomer, updatePet"}},
		{"an operation it does not have", []string{path, "--operation", "create"}, codeUsage, []string{`"create"`, "createCustomer, updatePet"}},
		{"a locale without data", []string{path, "--operation", "updatePet", "--locale", "de-DE"}, codeUsage, []string{`"de-DE"`, "pl-PL"}},
		{"a recipe", []string{documentIn(t, dir, "recipe.yaml", []byte("version: \"0.1\"\n"))}, codeConfig, []string{"openapi"}},
		{"the format before", []string{documentIn(t, dir, "swagger.json", []byte(`{"swagger":"2.0"}`))}, codeConfig, []string{"Swagger 2.0", "swagger2openapi"}},
		{"a machine readable form", []string{path, "--json"}, codeUsage, []string{"--json"}},
	} {
		got := run(append([]string{commandRecipe}, one.args...)...)
		if got.code != int(one.code) {
			t.Errorf("%s ended with %d, want %d: %s", one.name, got.code, one.code, got.log)
		}
		for _, said := range one.says {
			if !strings.Contains(got.log, said) {
				t.Errorf("%s does not say %q: %s", one.name, said, got.log)
			}
		}
		if got.data != "" {
			t.Errorf("%s wrote %q for data", one.name, got.data)
		}
	}
}
