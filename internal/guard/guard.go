// Package guard holds the checks that keep the architecture honest.
//
// It is imported by tests only. The rules it protects are the ones whose
// breach costs a rewrite rather than a fix: the dependency rule between the
// layers, the ban on network traffic, and the one import edge that would stop
// the command line binary from cross compiling.
//
// The checks take a package graph as their input instead of reading the disk
// themselves. That is what lets a test feed them a graph that breaks the rule
// and prove that they notice. A guard that has never failed is a guess.
package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Package is one directory of Go source, described the way the rules need it.
type Package struct {
	// Path is the directory relative to the module root, with forward
	// slashes, for example internal/cli.
	Path string
	// Imports are the imports of the ordinary source files.
	Imports []string
	// TestImports are the imports of the test files, kept apart because a
	// test is allowed to reach places the product code is not.
	TestImports []string
}

// skipped directories hold no product source of ours. Three of them are
// outside the repository altogether and one holds bytes that are deliberately
// not valid anything.
//
// third_party holds somebody else's module, carried as published with one
// change, and is a module of its own, so the go command does not count it as
// part of this one either. The guards here are rules for code this project
// writes, and a generated binding of thousands of functions fails half of them
// by design. What may sit in that directory, and how far it may differ from
// what was published, is asked by TestTheOpenGLBindingIsThePublishedOnePlusOneChange,
// so nothing of ours can hide there.
var skippedDirs = map[string]bool{
	".git":        true,
	".claude":     true,
	"docs":        true,
	"tools":       true,
	"spec":        true,
	"testdata":    true,
	"vendor":      true,
	"third_party": true,
}

// importedAs is the name a file calls an imported package by: its last path
// element, the alias it was given, "." for a dot import, or "" when the file
// does not import it. The last element stands in for the package's own name,
// which is what every package this module reads by name has.
func importedAs(parsed *ast.File, path string) (string, error) {
	for _, spec := range parsed.Imports {
		unquoted, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return "", err
		}
		if unquoted != path {
			continue
		}
		if spec.Name != nil {
			return spec.Name.Name, nil
		}
		return path[strings.LastIndex(path, "/")+1:], nil
	}
	return "", nil
}

// passedBy says whether a directory of this name is one no guard reads.
func passedBy(name string) bool {
	return skippedDirs[name] || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// eachProductFile hands every Go source file under where, tests left out, to
// visit with its path on disk and its name relative to root.
func eachProductFile(root, where string, visit func(path, name string) error) error {
	return eachProductEntry(root, where, func(path, name string) error {
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			return nil
		}
		return visit(path, name)
	})
}

// eachProductEntry hands every file under where, in the directories the guards
// read, to visit with its path on disk and its name relative to root. Go
// source and everything beside it alike.
//
// A tree that is not there is an error rather than nothing found, because a
// guard reading an empty directory reports a clean window.
func eachProductEntry(root, where string, visit func(path, name string) error) error {
	dir := filepath.Join(root, filepath.FromSlash(where))
	if _, err := os.Stat(dir); err != nil {
		return fmt.Errorf("%s is not there, so this guard would check nothing there: %w", where, err)
	}
	return filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != dir && passedBy(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		return visit(path, filepath.ToSlash(relative))
	})
}

// ModuleRoot returns the directory holding go.mod, starting from the working
// directory and walking upwards.
//
// Tests run with their own package directory as the working directory, so
// anything that reads a file of the repository needs this.
func ModuleRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", os.ErrNotExist
		}
		dir = parent
	}
}

// Scan reads the package graph of the module rooted at root.
func Scan(root string) ([]Package, error) {
	var found []Package
	walkErr := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		if path != root && passedBy(entry.Name()) {
			return filepath.SkipDir
		}
		pkg, hasSource, readErr := readDir(root, path)
		if readErr != nil {
			return readErr
		}
		if hasSource {
			found = append(found, pkg)
		}
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}
	return found, nil
}

func readDir(root, dir string) (Package, bool, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return Package{}, false, err
	}
	relative, err := filepath.Rel(root, dir)
	if err != nil {
		return Package{}, false, err
	}
	pkg := Package{Path: filepath.ToSlash(relative)}
	hasSource := false
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		hasSource = true
		imports, err := importsOf(filepath.Join(dir, entry.Name()))
		if err != nil {
			return Package{}, false, err
		}
		if strings.HasSuffix(entry.Name(), "_test.go") {
			pkg.TestImports = append(pkg.TestImports, imports...)
			continue
		}
		pkg.Imports = append(pkg.Imports, imports...)
	}
	return pkg, hasSource, nil
}

func importsOf(file string) ([]string, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), file, nil, parser.ImportsOnly)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, spec := range parsed.Imports {
		unquoted, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			return nil, err
		}
		paths = append(paths, unquoted)
	}
	return paths, nil
}
