package guard

import (
	"fmt"
	"sort"
	"strings"
)

// part is one piece of the program, and the pieces below it that it may use.
type part struct {
	// name is what the other parts and every finding call it.
	name string
	// packages are the directories it is made of. An entry ending in /...
	// stands for everything under that directory, and a package added there
	// belongs to the part at once.
	packages []string
	// uses names the parts it may import. Each is written earlier in the
	// table, which is what keeps every import pointing down. An entry nothing
	// needs is a finding, so the list says what is true today and not what was
	// once convenient.
	uses []string
	// among lists the imports between packages of this same part, by importing
	// package. Everything not listed is refused, which is what keeps two use
	// cases, two formats or two screens from knowing each other.
	among map[string][]string
	// pure marks a part that touches no file, reads no clock and draws nothing
	// at random, so that the same input always gives the same answer.
	pure bool
	// why is printed with a finding, because a rule whose reason is not at
	// hand gets deleted by whoever meets it first.
	why string
}

// programParts is the architecture, written from the bottom up.
//
// # Why a table of what is allowed
//
// Until 2026-12-21 this was a list of what is forbidden, one entry per part
// somebody had thought of. A new package had no entry, so it could import
// anything and be imported by anything, and nothing said so. Here a package
// that belongs to no part is a finding, so the question of where it lives is
// asked on the day it is written.
var programParts = []part{
	{
		name: "failure kinds", packages: []string{"internal/fault"}, pure: true,
		why: "the kind of a failure sits under everything else, so it can depend on nothing of ours",
	},
	{
		name: "versions", packages: []string{"internal/version"}, pure: true,
		why: "every part reads the version numbers, so they may know none of them",
	},
	{
		name: "command words", packages: []string{"internal/commandline"}, pure: true,
		why: "writing a command down for a person to copy is one rule for both surfaces, so it may know neither",
	},
	{
		name: "example recipes", packages: []string{"examples"}, pure: true,
		why: "the examples are files carried in the program and nothing more",
	},
	{
		name: "licences", packages: []string{"internal/license"}, uses: []string{"versions"},
		why: "the register of what ships is a list of facts, which may not depend on who asks for it",
	},
	{
		name: "domain", packages: []string{"internal/domain/..."}, pure: true,
		uses: []string{"failure kinds"},
		among: map[string][]string{
			"internal/domain/catalog":  {"internal/domain/capability"},
			"internal/domain/manifest": {"internal/domain/catalog"},
			"internal/domain/mutator": {"internal/domain/catalog", "internal/domain/provider",
				"internal/domain/recipe", "internal/domain/seed"},
			"internal/domain/provider": {"internal/domain/capability", "internal/domain/seed"},
			"internal/domain/recipe":   {"internal/domain/capability"},
		},
		why: "the domain knows nothing about files, formats, the command line or the window",
	},
	{
		name: "use cases", packages: []string{"internal/app/..."}, pure: true,
		uses: []string{"domain", "versions", "failure kinds"},
		why: "a use case takes what it needs as a port, does not know where the data comes from, " +
			"and never runs another use case",
	},
	{
		name: "adapters", packages: []string{"internal/adapter/..."},
		uses: []string{"use cases", "domain", "versions", "failure kinds"},
		among: map[string][]string{
			"internal/adapter/i18n":         {"internal/adapter/provider/corpus"},
			"internal/adapter/manifestjson": {"internal/adapter/boundedfile", "internal/adapter/textmark"},
			"internal/adapter/provider/us":  {"internal/adapter/provider/corpus"},
			"internal/adapter/recipefile": {"internal/adapter/recipeyaml", "internal/adapter/store",
				"internal/adapter/textmark"},
			"internal/adapter/recipeyaml": {"internal/adapter/textmark"},
			"internal/adapter/responsefile": {"internal/adapter/boundedfile", "internal/adapter/csvfault",
				"internal/adapter/textmark"},
			"internal/adapter/sourcecsv": {"internal/adapter/csvfault", "internal/adapter/textmark"},
			"internal/adapter/values": {"internal/adapter/provider/corpus", "internal/adapter/provider/intl",
				"internal/adapter/provider/pl", "internal/adapter/provider/us"},
		},
		why: "an adapter knows one side of the outside world, and nothing of who uses it or of the adapter beside it",
	},
	{
		name: "damaging", packages: []string{"internal/damage"},
		uses: []string{"adapters", "use cases", "domain", "versions", "failure kinds"},
		why:  "breaking records is one assembly for both pillars and both surfaces, so it may know none of them",
	},
	{
		name: "take and corrupt", packages: []string{"internal/take"},
		uses: []string{"damaging", "adapters", "use cases", "domain", "versions", "failure kinds"},
		why:  "both surfaces run this one mode, which it cannot serve while knowing either",
	},
	{
		name: "producing a recipe", packages: []string{"internal/produce"},
		uses: []string{"damaging", "adapters", "use cases", "domain", "licences", "versions", "failure kinds"},
		why:  "both surfaces run this one mode, which it cannot serve while knowing either",
	},
	{
		name: "quick values", packages: []string{"internal/quick"},
		uses: []string{"adapters", "use cases", "domain", "failure kinds"},
		why:  "both surfaces run this one mode, which it cannot serve while knowing either",
	},
	{
		name: "checking values", packages: []string{"internal/inspect"},
		uses: []string{"quick values", "adapters", "domain"},
		why:  "both surfaces run this one mode, which it cannot serve while knowing either (DEC-379)",
	},
	{
		name: "words of the modes", packages: []string{"internal/quick/words", "internal/inspect/words"},
		uses: []string{"checking values", "quick values", "adapters", "domain"},
		why:  "the words both surfaces say about a value are written once, below both",
	},
	{
		name: "command line", packages: []string{"internal/cli"},
		uses: []string{"words of the modes", "checking values", "quick values", "producing a recipe",
			"take and corrupt", "damaging", "adapters", "use cases", "domain", "licences",
			"command words", "versions", "failure kinds"},
		why: "the two surfaces run the same logic and never each other",
	},
	{
		name: "window values",
		packages: []string{"internal/gui/appicon", "internal/gui/assets", "internal/gui/prose",
			"internal/gui/socialcard", "internal/gui/theme"},
		why: "colours, sizes, pictures and the shape of a sentence are values, so they know nothing that is drawn with them",
	},
	{
		name: "window drawing", packages: []string{"internal/gui/paint"}, uses: []string{"window values"},
		why: "the one place that turns a value of the look into something drawn, so it may know no control and no screen",
	},
	{
		name: "window work", packages: []string{"internal/gui/background", "internal/gui/kept"},
		uses: []string{"producing a recipe", "take and corrupt", "failure kinds"},
		why:  "running work beside the window is the same for every screen, so it may know none of them",
	},
	{
		name: "window controls", packages: []string{"internal/gui/parts"},
		uses: []string{"window drawing", "window values"},
		why: "a control gets its words and its values from the screen that shows it, which is what lets " +
			"the catalogue of controls draw it alone",
	},
	{
		name: "window look", packages: []string{"internal/gui/fynetheme"},
		uses: []string{"window drawing", "window values", "adapters"},
		why:  "the look handed to the toolkit is one for the whole window, so it may know no screen",
	},
	{
		name: "window frame", packages: []string{"internal/gui/shell"},
		uses: []string{"window controls", "window drawing", "window values"},
		why:  "the frame holds any screen, so it may know none of them by name",
	},
	{
		name: "shared by screens",
		packages: []string{"internal/gui/damageparts", "internal/gui/outward", "internal/gui/pick",
			"internal/gui/running"},
		uses: []string{"window frame", "window controls", "window work", "window drawing", "window values",
			"damaging", "adapters", "failure kinds"},
		among: map[string][]string{
			"internal/gui/running": {"internal/gui/damageparts", "internal/gui/outward"},
		},
		why: "what several screens share may know none of them",
	},
	{
		name: "screens",
		packages: []string{"internal/gui/about", "internal/gui/inspectview", "internal/gui/manifestview",
			"internal/gui/quickview", "internal/gui/recipeview", "internal/gui/takeview"},
		uses: []string{"shared by screens", "window controls", "window work", "window drawing", "window values",
			"words of the modes", "checking values", "quick values", "producing a recipe", "take and corrupt",
			"damaging", "adapters", "use cases", "domain", "licences", "example recipes", "command words",
			"versions", "failure kinds"},
		why: "a screen never knows another screen, so each can be rebuilt without reading the rest",
	},
	{
		name: "catalogue of controls", packages: []string{"internal/gui/catalogue"},
		uses: []string{"screens", "shared by screens", "window frame", "window controls", "window drawing",
			"window values", "adapters"},
		why: "the catalogue shows what the window is made of, so only the list of screens and the program may know it",
	},
	{
		name: "states of the screens", packages: []string{"internal/gui/screens"},
		uses: []string{"catalogue of controls", "screens", "shared by screens", "window frame", "window work",
			"window drawing", "quick values", "producing a recipe", "take and corrupt", "damaging", "adapters",
			"use cases", "domain", "versions", "failure kinds"},
		why: "the list of every state a screen can be in is above the screens it drives",
	},
	{
		name: "command line program", packages: []string{"cmd/qadg"}, uses: []string{"command line"},
		why: "the program hands its arguments to the command line and decides nothing itself, and reaching " +
			"the window would pull in the graphical toolkit, which stops it building for another system",
	},
	{
		name: "window program", packages: []string{"cmd/qadg-gui"},
		uses: []string{"states of the screens", "catalogue of controls", "screens", "shared by screens",
			"window frame", "window look", "window controls", "window work", "window drawing", "window values",
			"take and corrupt", "adapters", "versions", "failure kinds"},
		why: "the window runs the same modes as the command line and never the command line itself",
	},
	{
		name: "bill of materials", packages: []string{"cmd/sbom"}, uses: []string{"licences", "versions"},
		why: "the release tool reads the register of what ships and nothing of what the product does",
	},
	{
		name: "checks", packages: []string{"internal/guard", "internal/oracle"},
		why: "only tests may import these, so no part names them and they name no part",
	},
}

// impurities are the packages of the standard library a pure part may not
// import, and what each would bring in.
var impurities = map[string]string{
	"os":            "the file system and the environment",
	"io/fs":         "the file system",
	"path/filepath": "the file paths of one system",
	"time":          "the clock",
	"math/rand":     "chance",
	"math/rand/v2":  "chance",
	"crypto/rand":   "chance",
}

// Layers reports every way the packages and the table of parts disagree: a
// package in no part, an import its part may not make, and an entry of the
// table that no longer describes anything.
//
// Both directions are asked because the second one is how a table like this
// dies. Permission that outlives the import it was given for is an open edge
// nobody is looking at.
func Layers(pkgs []Package, module string, table []part) []string {
	placed, findings := place(pkgs, table)
	for i, piece := range table {
		findings = append(findings, piece.usesOnlyWhatIsBelow(table[:i])...)
		findings = append(findings, piece.disagreements(placed, module)...)
	}
	sort.Strings(findings)
	return findings
}

// placement is where every package belongs, and what each imports.
type placement struct {
	partOf map[string]string
	pkgs   []Package
}

// place gives every package its part, and reports the packages with none, the
// packages with two and the entries that name no package.
func place(pkgs []Package, table []part) (placement, []string) {
	placed := placement{partOf: map[string]string{}, pkgs: pkgs}
	var findings []string
	found := map[string]bool{}
	for _, pkg := range pkgs {
		for _, piece := range table {
			for _, entry := range piece.packages {
				if !covers(entry, pkg.Path) {
					continue
				}
				found[entry] = true
				if already, twice := placed.partOf[pkg.Path]; twice {
					findings = append(findings, fmt.Sprintf("%s belongs to both %q and %q", pkg.Path, already, piece.name))
				}
				placed.partOf[pkg.Path] = piece.name
			}
		}
		if _, belongs := placed.partOf[pkg.Path]; !belongs {
			findings = append(findings, pkg.Path+" belongs to no part, so nothing says what it may import. "+
				"Give it a place in guard.programParts")
		}
	}
	return placed, append(findings, namingNothing(table, found)...)
}

// namingNothing reports the entries of the table no package was found for.
func namingNothing(table []part, found map[string]bool) []string {
	var findings []string
	for _, piece := range table {
		for _, entry := range piece.packages {
			if !found[entry] {
				findings = append(findings, fmt.Sprintf("the part %q names %s, and no package is there", piece.name, entry))
			}
		}
	}
	return findings
}

// covers reports whether an entry of the table stands for a package.
func covers(entry, path string) bool {
	if under, isTree := strings.CutSuffix(entry, "/..."); isTree {
		return within(path, under)
	}
	return path == entry
}

// usesOnlyWhatIsBelow reports every part this one names that is not written
// before it.
func (p part) usesOnlyWhatIsBelow(below []part) []string {
	var findings []string
	for _, used := range p.uses {
		known := false
		for _, lower := range below {
			known = known || lower.name == used
		}
		if !known {
			findings = append(findings, fmt.Sprintf("the part %q uses %q, which is not a part written before it", p.name, used))
		}
	}
	return findings
}

// disagreements reports every import of this part's packages that the entry
// does not allow, and everything the entry allows that no package does.
func (p part) disagreements(placed placement, module string) []string {
	var findings []string
	needed := map[string]bool{}
	for _, pkg := range placed.pkgs {
		if placed.partOf[pkg.Path] != p.name {
			continue
		}
		for _, importPath := range pkg.Imports {
			if brings, impure := impurities[importPath]; impure && p.pure {
				findings = append(findings, fmt.Sprintf("%s imports %s, which brings in %s: %s", pkg.Path, importPath, brings, p.why))
			}
			target, ours := moduleRelative(importPath, module)
			if !ours {
				continue
			}
			permission := p.permissionFor(pkg.Path, target, placed.partOf[target])
			if permission == "" {
				findings = append(findings, fmt.Sprintf("%s imports %s, which the part %q may not: %s", pkg.Path, target, p.name, p.why))
				continue
			}
			needed[permission] = true
		}
	}
	for _, permission := range p.permissions() {
		if !needed[permission] {
			findings = append(findings, fmt.Sprintf("the part %q may import %s and no longer does, so the entry has to go", p.name, permission))
		}
	}
	return findings
}

// permissionFor names the entry that lets one package import another, or
// nothing when no entry does.
func (p part) permissionFor(from, target, targetPart string) string {
	if targetPart == p.name {
		for _, neighbour := range p.among[from] {
			if neighbour == target {
				return neighbourly(from, target)
			}
		}
		return ""
	}
	for _, used := range p.uses {
		if used == targetPart {
			return used
		}
	}
	return ""
}

// permissions are everything this part's entry allows, named the way
// permissionFor names them.
func (p part) permissions() []string {
	all := append([]string(nil), p.uses...)
	for from, targets := range p.among {
		for _, target := range targets {
			all = append(all, neighbourly(from, target))
		}
	}
	sort.Strings(all)
	return all
}

func neighbourly(from, target string) string { return target + " from " + from }

// borrowed is one module this project did not write, and the only packages
// that may import it.
type borrowed struct {
	module string
	// where are the packages allowed it, spelled the way a part spells its own.
	where []string
	why   string
}

// borrowedModules says where each module from elsewhere may be used.
//
// A dependency known to one package can be replaced by changing one package.
// One known to twenty stays for good.
var borrowedModules = []borrowed{
	{
		module: "fyne.io/fyne/v2", where: []string{"internal/gui/...", "cmd/qadg-gui"},
		why: "the graphical toolkit needs a C compiler and a display, and the command line promises to need neither",
	},
	{
		module: "github.com/go-gl/glfw/v3.4/glfw", where: []string{"cmd/qadg-gui"},
		why: "only the program that opens the window asks the system about it",
	},
	{
		module: "github.com/godbus/dbus/v5", where: []string{"internal/adapter/chooser"},
		why: "the message bus of a Linux desktop reaches programs that open addresses, so one file speaks " +
			"to it and guard.BusAllowed holds that file to what it says",
	},
	{
		module: "github.com/goccy/go-yaml",
		where:  []string{"internal/adapter/catalogyaml", "internal/adapter/i18n", "internal/adapter/recipeyaml"},
		why:    "only the readers of the three YAML formats know that they are YAML",
	},
	{
		module: "golang.org/x/crypto", where: []string{"internal/adapter/values"},
		why: "one generated value, the bcrypt hash, needs a cipher the standard library does not carry",
	},
	{
		module: "golang.org/x/text",
		where: []string{"internal/adapter/infer", "internal/adapter/mutators", "internal/adapter/values",
			"internal/gui/manifestview"},
		why: "the forms of Unicode are needed where a value is written, broken, read back or searched for",
	},
}

// Borrowed reports every import of a module from elsewhere that the register
// does not allow there, and every entry that no longer describes an import.
func Borrowed(pkgs []Package, module string, register []borrowed) []string {
	var findings []string
	needed := map[string]bool{}
	for _, pkg := range pkgs {
		for _, importPath := range pkg.Imports {
			if _, ours := moduleRelative(importPath, module); ours || !fromElsewhere(importPath) {
				continue
			}
			entry, why := lentTo(pkg.Path, importPath, register)
			if entry == "" {
				findings = append(findings, pkg.Path+" imports "+importPath+", which guard.borrowedModules does not allow there: "+why)
				continue
			}
			needed[entry] = true
		}
	}
	for _, loan := range register {
		for _, where := range loan.where {
			if !needed[loan.entry(where)] {
				findings = append(findings, loan.entry(where)+" is allowed and not used, so the entry has to go")
			}
		}
	}
	sort.Strings(findings)
	return findings
}

// entry is what one permission of a loan is called, in a finding and in the
// tally of the permissions something needed.
func (b borrowed) entry(where string) string { return b.module + " in " + where }

// lentTo names the entry that allows an import, or nothing and the reason when
// no entry does.
func lentTo(pkg, importPath string, register []borrowed) (entry, why string) {
	for _, loan := range register {
		if !within(importPath, loan.module) {
			continue
		}
		for _, where := range loan.where {
			if covers(where, pkg) {
				return loan.entry(where), ""
			}
		}
		return "", loan.why
	}
	return "", "it is new here, and a new module is a decision about its licence and its size first"
}

// fromElsewhere reports whether an import path names a module rather than the
// standard library. A module path begins with a host, which has a dot in it,
// and no package of the standard library does.
func fromElsewhere(importPath string) bool {
	first, _, _ := strings.Cut(importPath, "/")
	return strings.Contains(first, ".")
}
