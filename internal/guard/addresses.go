package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// exampleServer is where the examples in the product send their requests.
const exampleServer = "http://localhost:8080/"

// What an address begins with, for the files that only tell one from other text.
const (
	overHTTP  = "http://"
	overHTTPS = "https://"
)

// Addressed is one file allowed to name addresses of the web.
type Addressed struct {
	// Under are what its addresses may begin with. One ending in / allows
	// everything below it, and any other allows itself and what lies under it.
	Under []string
	// Why says what the address is for, and that nothing here opens it.
	Why string
}

// WebAddressesAllowed are the files of the product that may name an address of
// the web, and which.
//
// # Why addresses are counted at all
//
// An address written in the code is not an import, so every guard reading
// imports is blind to it, and it is the first thing somebody adding an update
// check or a report of use would write. This does not stop a request. It makes
// the place one would go visible, on the day it is written, with a reason.
//
// The two files in ToolkitNetworkAllowed are held there, to exact addresses,
// and are not listed twice.
var WebAddressesAllowed = map[string]Addressed{
	"internal/adapter/requests/address.go": {
		Under: []string{overHTTP, overHTTPS, exampleServer},
		Why: "what an address given with --url begins with, and an example of one. The requests are files, and the " +
			"tool that reads them is what sends anything",
	},
	"internal/adapter/openapi/operations.go": {
		Under: []string{overHTTP, overHTTPS},
		Why:   "what the address of a server in a description of an API begins with. It is read as text and shown, never opened",
	},
	"internal/cli/recipe.go": {
		Under: []string{overHTTP, overHTTPS},
		Why:   "how an argument that is an address is told from a file, so that it can be refused: nothing is fetched",
	},
	"internal/mcp/plans.go": {
		Under: []string{"http://localhost:3000/customers"},
		Why:   "an example, for an assistant, of the address requests are written for. The server opens no connection",
	},
	"internal/draft/draft.go": {
		Under: []string{"http://localhost:8080"},
		Why:   "the server in the command shown when a description names none, for a person to replace",
	},
	"internal/draft/expression.go": {
		Under: []string{"https://example.com/"},
		Why:   "the values tried for a pattern that describes an address, on the name set aside for examples",
	},
	"internal/draft/names.go": {
		Under: []string{"https://example.com/"},
		Why:   "the values generated for a field that holds an address, on the name set aside for examples",
	},
	"internal/adapter/requests/postman.go": {
		Under: []string{"https://schema.getpostman.com/json/collection/v2.1.0/collection.json"},
		Why:   "the name of the format a collection of Postman is in, which every collection carries and nobody opens",
	},
	"internal/gui/screens/requests.go": {
		Under: []string{exampleServer},
		Why:   "the address typed into the pictures of the screens that ask for one",
	},
	"internal/cli/requests.go": {
		Under: []string{exampleServer},
		Why:   "the example of an address in the help of --url",
	},
	"internal/cli/commands.go": {
		Under: []string{"https://github.com/donislawdev/qadatagenerator"},
		Why:   "the page describing the response format, printed in the help for a person to open",
	},
	"internal/license/registry.go": {
		Under: []string{"https://fyne.io/", "https://github.com/", "https://go.yaml.in/", "https://golang.org/",
			"https://www.census.gov/"},
		Why: "where each component and each list of names came from, printed by --license",
	},
	"cmd/sbom/spdx.go": {
		Under: []string{"https://github.com/donislawdev/qadatagenerator"},
		Why:   "the project itself, named in the bill of materials a release carries",
	},
}

// webAddress is an address of a scheme that reaches another machine, wherever
// in a string it stands.
var webAddress = regexp.MustCompile("(?i)(?:https?|ftps?|wss?)://[^\\s\"'`<>)]*")

// WebAddresses reports every address of the web written in the product outside
// the register, and every entry of the register that no longer describes one.
//
// The guards and the independent validators are left out, because no part of
// the product may import them (programParts).
//
// # What it does not see
//
// An address put together while the program runs, from a host and a scheme
// kept apart, and one written in a data file rather than in code.
func WebAddresses(root string, allowed map[string]Addressed, heldElsewhere map[string]ToolkitAllowance) ([]string, error) {
	var findings []string
	needed := map[string]bool{}
	err := eachProductFile(root, ".", func(path, name string) error {
		if _, held := heldElsewhere[name]; held || within(name, "internal/guard") || within(name, "internal/oracle") {
			return nil
		}
		found, err := addressesIn(path)
		if err != nil {
			return err
		}
		for _, one := range found {
			under := allowed[name].covering(one.text)
			if under == "" {
				findings = append(findings, fmt.Sprintf("%s:%d names %s, which guard.WebAddressesAllowed does not list for that "+
					"file. This program connects to nothing, so say there what the address is for", name, one.line, one.text))
				continue
			}
			needed[name+" "+under] = true
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	for name, entry := range allowed {
		for _, under := range entry.Under {
			if !needed[name+" "+under] {
				findings = append(findings, fmt.Sprintf("%s is allowed addresses under %s and names none, so the entry has to go", name, under))
			}
		}
	}
	sort.Strings(findings)
	return findings, nil
}

// covering names the entry an address falls under, or nothing. An address
// falls under one that ends where a part of it ends, so an entry for a project
// does not cover another project whose name only begins the same way. One that is
// a scheme alone covers that scheme said alone, and no address that begins so.
func (a Addressed) covering(address string) string {
	for _, under := range a.Under {
		rest, begins := strings.CutPrefix(address, under)
		if begins && (rest == "" || !strings.HasSuffix(under, "://") &&
			(strings.HasSuffix(under, "/") || strings.ContainsAny(rest[:1], "/?#"))) {
			return under
		}
	}
	return ""
}

// foundAddress is one address and the line its string starts on.
type foundAddress struct {
	text string
	line int
}

// addressesIn reads the addresses out of the strings of one file. A comment is
// not a string, so a page cited beside the code is not a finding.
func addressesIn(path string) ([]foundAddress, error) {
	fileSet := token.NewFileSet()
	parsed, err := parser.ParseFile(fileSet, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var found []foundAddress
	ast.Inspect(parsed, func(node ast.Node) bool {
		literal, isLiteral := node.(*ast.BasicLit)
		if !isLiteral || literal.Kind != token.STRING {
			return true
		}
		if text, err := strconv.Unquote(literal.Value); err == nil {
			for _, address := range webAddress.FindAllString(text, -1) {
				found = append(found, foundAddress{text: address, line: fileSet.Position(literal.Pos()).Line})
			}
		}
		return true
	})
	return found, nil
}
