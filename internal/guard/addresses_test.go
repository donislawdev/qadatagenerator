package guard

import (
	"strings"
	"testing"
)

// No file of the product names an address of the web without saying why.
func TestEveryAddressInTheProductSaysWhatItIsFor(t *testing.T) {
	root, err := ModuleRoot()
	if err != nil {
		t.Fatalf("cannot find the module root: %v", err)
	}
	findings, err := WebAddresses(root, WebAddressesAllowed, ToolkitNetworkAllowed)
	if err != nil {
		t.Fatalf("cannot read the product: %v", err)
	}
	if len(findings) > 0 {
		t.Errorf("the addresses and guard.WebAddressesAllowed disagree:\n%s", strings.Join(findings, "\n"))
	}
}

func TestTheAddressGuardSeesAnAddressWhereverItStands(t *testing.T) {
	const file = "internal/report/report.go"
	allowed := map[string]Addressed{file: {Under: []string{"https://example.org/project", "ftp://"}, Why: "the case under test"}}
	const head = "package report\n\n// See https://example.net/standard, which is a comment.\n" +
		"const page = \"https://example.org/project/help\"\n\nconst scheme = \"ftp://\"\n"

	cases := []struct {
		name, body, want string
	}{
		{"what the register allows", head, ""},
		{"another page of the same project", head + "const more = \"https://example.org/project#more\"\n", ""},
		{"a file, which is not the web", head + "const local = \"file:///tmp/report\"\n", ""},
		{"a new address", head + "const sent = \"https://collector.example.net/v1\"\n",
			file + ":7 names https://collector.example.net/v1"},
		{"an address of a scheme that may stand alone", head + "const sent = \"ftp://example.net/in\"\n",
			file + ":7 names ftp://example.net/in"},
		{"an address inside a sentence", head + "const said = \"send it to HTTP://example.net/in and wait\"\n",
			file + ":7 names HTTP://example.net/in"},
		{"a socket of the web", head + "const live = `wss://example.net/live`\n", file + ":7 names wss://example.net/live"},
		{"a project whose name begins the same way", head + "const other = \"https://example.org/projector\"\n",
			file + ":7 names https://example.org/projector"},
		{"an entry nothing needs", "package report\n\nconst scheme = \"ftp://\"\n", file + " is allowed addresses under https://example.org/project and names none"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			written := writtenUnder(t, root, "internal/report")
			written("report.go", test.body)
			written("report_test.go", "package report\n\nconst planted = \"https://example.net/in/a/test\"\n")
			writtenUnder(t, root, "internal/oracle")("oracle.go", "package oracle\n\nconst source = \"https://example.net/rule\"\n")

			findings, err := WebAddresses(root, allowed, nil)
			if err != nil {
				t.Fatalf("cannot read the tree: %v", err)
			}
			if test.want == "" {
				if len(findings) != 0 {
					t.Errorf("wanted no finding, got:\n%s", strings.Join(findings, "\n"))
				}
				return
			}
			if len(findings) != 1 || !strings.HasPrefix(findings[0], test.want) {
				t.Errorf("wanted one finding starting with\n%s\ngot %d:\n%s", test.want, len(findings), strings.Join(findings, "\n"))
			}
		})
	}
}
