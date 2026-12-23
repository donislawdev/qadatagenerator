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
			for _, entry := range piece.covering(pkg.Path) {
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

// covering are the entries of this part that stand for a package.
func (p part) covering(path string) []string {
	var entries []string
	for _, entry := range p.packages {
		if covers(entry, path) {
			entries = append(entries, entry)
		}
	}
	return entries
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
		if placed.partOf[pkg.Path] == p.name {
			findings = append(findings, p.importsRefused(pkg, placed, module, needed)...)
		}
	}
	for _, permission := range p.permissions() {
		if !needed[permission] {
			findings = append(findings, fmt.Sprintf("the part %q may import %s and no longer does, so the entry has to go", p.name, permission))
		}
	}
	return findings
}

// importsRefused reports the imports of one package this part's entry does not
// allow, and marks as needed the permissions the others rest on.
func (p part) importsRefused(pkg Package, placed placement, module string, needed map[string]bool) []string {
	var findings []string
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
	findings = append(findings, lentForNothing(register, needed)...)
	sort.Strings(findings)
	return findings
}

// lentForNothing reports the places a module is allowed and no import uses.
func lentForNothing(register []borrowed, needed map[string]bool) []string {
	var findings []string
	for _, loan := range register {
		for _, where := range loan.where {
			if !needed[loan.entry(where)] {
				findings = append(findings, loan.entry(where)+" is allowed and not used, so the entry has to go")
			}
		}
	}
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
