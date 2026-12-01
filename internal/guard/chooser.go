package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ChooserPackage is the one place the window may open the toolkit's file and
// folder dialogs (DEC-351).
//
// The window asked for a file in seven places, each calling the toolkit's
// dialog its own way, and the dialog for a file to write empties a file that is
// there before it hands the name over. A screen now says what it asks for and
// the package decides what the person sees: the chooser of the system, or the
// toolkit's where there is none. A call to the toolkit's dialog anywhere else
// would bring back both the second way and the file emptied.
const ChooserPackage = "internal/gui/pick"

// toolkitChoosers are the calls that open the toolkit's file and folder
// dialogs (fyne v2.8.3, dialog/file.go and dialog/folder.go).
var toolkitChoosers = map[string]bool{
	"NewFileOpen": true, "NewFileSave": true, "NewFolderOpen": true,
	"ShowFileOpen": true, "ShowFileSave": true, "ShowFolderOpen": true,
}

// ToolkitChoosers reports every call outside ChooserPackage that opens one of
// the toolkit's file or folder dialogs, in the window and in the program that
// opens it.
//
// Tests are left out: a test of what the toolkit's dialog writes on its own,
// which internal/gui/kept holds, has to open one. Like ToolkitNetwork it reads
// the syntax tree and matches on the selected name, so the name in a comment
// is not a finding and an alias of the package is no way round it.
//
// allowed is how many such calls stand inside ChooserPackage. The package
// itself opens the toolkit's dialog where the system has no chooser, so a scan
// of the real tree that counts none there read nothing, and its empty list of
// findings would mean nothing either.
func ToolkitChoosers(root string) (findings []string, allowed int, err error) {
	for _, where := range []string{ViewRoot, WindowProgram} {
		dir := filepath.Join(root, filepath.FromSlash(where))
		if _, err := os.Stat(dir); err != nil {
			return nil, 0, fmt.Errorf("%s is not there, so this guard would check nothing there: %w", where, err)
		}
		err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				name := entry.Name()
				if path != dir && (skippedDirs[name] || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
				return nil
			}
			relative, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			name := filepath.ToSlash(relative)
			found, err := choosersIn(path, name)
			if strings.HasPrefix(name, ChooserPackage+"/") {
				allowed += len(found)
				return err
			}
			findings = append(findings, found...)
			return err
		})
		if err != nil {
			return nil, 0, err
		}
	}
	sort.Strings(findings)
	return findings, allowed, nil
}

// choosersIn reports the calls of one file that open a toolkit dialog.
func choosersIn(path, name string) ([]string, error) {
	fileSet := token.NewFileSet()
	parsed, err := parser.ParseFile(fileSet, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	var findings []string
	ast.Inspect(parsed, func(node ast.Node) bool {
		call, isCall := node.(*ast.CallExpr)
		if !isCall {
			return true
		}
		selected, isSelector := call.Fun.(*ast.SelectorExpr)
		if isSelector && toolkitChoosers[selected.Sel.Name] {
			findings = append(findings, fmt.Sprintf("%s:%d opens the toolkit's %s, which only %s may "+
				"open: ask through pick.On instead", name, fileSet.Position(call.Pos()).Line,
				selected.Sel.Name, ChooserPackage))
		}
		return true
	})
	return findings, nil
}
