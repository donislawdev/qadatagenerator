package guard

import (
	"strings"
	"testing"
)

// Every package has a place, and imports only what its place allows.
func TestRepositoryRespectsTheLayers(t *testing.T) {
	if findings := Layers(scanRepository(t), module, programParts); len(findings) != 0 {
		t.Fatalf("the packages and guard.programParts disagree:\n%s", strings.Join(findings, "\n"))
	}
}

// A module from elsewhere is known only to the packages the register names.
func TestModulesFromElsewhereStayWhereTheyWereLetIn(t *testing.T) {
	if findings := Borrowed(scanRepository(t), module, borrowedModules); len(findings) != 0 {
		t.Fatalf("the imports and guard.borrowedModules disagree:\n%s", strings.Join(findings, "\n"))
	}
}

// plantedProgram is a small program that keeps to plantedParts, for a test to
// break in one way at a time.
func plantedProgram() []Package {
	return []Package{
		{Path: "internal/base"},
		{Path: "internal/rules/one", Imports: []string{"sort", module + "/internal/base"}},
		{Path: "internal/rules/two", Imports: []string{module + "/internal/rules/one"}},
		{Path: "internal/screen", Imports: []string{"os", module + "/internal/rules/two"}},
	}
}

func plantedParts() []part {
	return []part{
		{name: "base", packages: []string{"internal/base"}, why: "it sits under everything"},
		{name: "rules", packages: []string{"internal/rules/..."}, uses: []string{"base"}, pure: true,
			among: map[string][]string{"internal/rules/two": {"internal/rules/one"}}, why: "it knows no screen"},
		{name: "screen", packages: []string{"internal/screen"}, uses: []string{"rules"}, why: "it sits on top"},
	}
}

func TestTheLayerGuardSeesEveryWayTheTableAndThePackagesDisagree(t *testing.T) {
	if findings := Layers(plantedProgram(), module, plantedParts()); len(findings) != 0 {
		t.Fatalf("a program that keeps to its table was refused: %v", findings)
	}

	cases := []struct {
		name   string
		change func(pkgs []Package, table []part) ([]Package, []part)
		want   string
	}{
		{"an import pointing up", func(pkgs []Package, table []part) ([]Package, []part) {
			pkgs[1].Imports = append(pkgs[1].Imports, module+"/internal/screen")
			return pkgs, table
		}, `internal/rules/one imports internal/screen, which the part "rules" may not: it knows no screen`},
		{"an import pointing down that nobody allowed", func(pkgs []Package, table []part) ([]Package, []part) {
			pkgs[3].Imports = append(pkgs[3].Imports, module+"/internal/base")
			return pkgs, table
		}, `internal/screen imports internal/base, which the part "screen" may not`},
		{"two packages of one part knowing each other", func(pkgs []Package, table []part) ([]Package, []part) {
			pkgs[1].Imports = append(pkgs[1].Imports, module+"/internal/rules/two")
			return pkgs, table
		}, `internal/rules/one imports internal/rules/two, which the part "rules" may not`},
		{"a new package nobody gave a place", func(pkgs []Package, table []part) ([]Package, []part) {
			return append(pkgs, Package{Path: "internal/helpers"}), table
		}, "internal/helpers belongs to no part"},
		{"a package with two places", func(pkgs []Package, table []part) ([]Package, []part) {
			table[0].packages = append(table[0].packages, "internal/rules/one")
			return pkgs, table
		}, `internal/rules/one belongs to both "base" and "rules"`},
		{"a place for a package that is gone", func(pkgs []Package, table []part) ([]Package, []part) {
			table[0].packages = append(table[0].packages, "internal/gone")
			return pkgs, table
		}, `the part "base" names internal/gone, and no package is there`},
		{"a permission no import needs", func(pkgs []Package, table []part) ([]Package, []part) {
			pkgs[1].Imports = nil
			return pkgs, table
		}, `the part "rules" may import base and no longer does`},
		{"a permission between neighbours no import needs", func(pkgs []Package, table []part) ([]Package, []part) {
			pkgs[2].Imports = nil
			return pkgs, table
		}, `the part "rules" may import internal/rules/one from internal/rules/two and no longer does`},
		{"a part using one written after it", func(pkgs []Package, table []part) ([]Package, []part) {
			table[1], table[2] = table[2], table[1]
			return pkgs, table
		}, `the part "screen" uses "rules", which is not a part written before it`},
		{"a pure part reading the clock", func(pkgs []Package, table []part) ([]Package, []part) {
			pkgs[1].Imports = append(pkgs[1].Imports, "time")
			return pkgs, table
		}, "internal/rules/one imports time, which brings in the clock"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			pkgs, table := test.change(plantedProgram(), plantedParts())
			findings := Layers(pkgs, module, table)
			if len(findings) != 1 || !strings.HasPrefix(findings[0], test.want) {
				t.Errorf("wanted one finding starting with\n%s\ngot %d:\n%s", test.want, len(findings), strings.Join(findings, "\n"))
			}
		})
	}
}

func TestTheRegisterOfModulesFromElsewhereIsReadBothWays(t *testing.T) {
	register := []borrowed{
		{module: "example.org/yaml", where: []string{"internal/reader"}, why: "one package reads it"},
		{module: "example.org/window/v2", where: []string{"internal/gui/..."}, why: "it needs a display"},
	}
	kept := func() []Package {
		return []Package{
			{Path: "internal/reader", Imports: []string{"encoding/json", module + "/internal/base", "example.org/yaml/ast"}},
			{Path: "internal/gui/button", Imports: []string{"example.org/window/v2"}},
		}
	}
	if findings := Borrowed(kept(), module, register); len(findings) != 0 {
		t.Fatalf("modules used where the register names them were refused: %v", findings)
	}

	cases := []struct {
		name, want string
		change     func(pkgs []Package) []Package
	}{
		{"a module used outside its place", "internal/cli imports example.org/window/v2, which guard.borrowedModules does not allow there: it needs a display",
			func(pkgs []Package) []Package {
				return append(pkgs, Package{Path: "internal/cli", Imports: []string{"example.org/window/v2"}})
			}},
		{"a module nobody entered", "internal/reader imports example.com/new, which guard.borrowedModules does not allow there: it is new here",
			func(pkgs []Package) []Package {
				pkgs[0].Imports = append(pkgs[0].Imports, "example.com/new")
				return pkgs
			}},
		{"a module whose name only begins the same way", "internal/reader imports example.org/yamlish, which guard.borrowedModules does not allow there: it is new here",
			func(pkgs []Package) []Package {
				pkgs[0].Imports = append(pkgs[0].Imports, "example.org/yamlish")
				return pkgs
			}},
		{"an entry nothing uses", "example.org/yaml in internal/reader is allowed and not used",
			func(pkgs []Package) []Package { return pkgs[1:] }},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			findings := Borrowed(test.change(kept()), module, register)
			if len(findings) != 1 || !strings.HasPrefix(findings[0], test.want) {
				t.Errorf("wanted one finding starting with\n%s\ngot %d:\n%s", test.want, len(findings), strings.Join(findings, "\n"))
			}
		})
	}
}
