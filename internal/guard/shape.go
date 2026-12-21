package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"sort"
	"strings"
)

// Shape is how large a piece of the product may grow before it has to be
// divided.
//
// # Why there is a limit at all
//
// Nobody reads every line of this project, so nobody would notice a function
// that grew to two hundred lines. No single change makes one. Thirty small ones
// do, each of them reasonable on its own day.
//
// Every number here is a ratchet and may only be lowered. Raising one to turn a
// run green is the same act as editing a stored answer for that reason.
type Shape struct {
	// FunctionLines and FileLines count lines that carry code. A line that is
	// blank, a comment or the inside of a text written over several lines is
	// not one, so explaining why costs nothing (DEC-145).
	FunctionLines int
	FileLines     int
	// Nesting is how many blocks deep the deepest line of a function may sit.
	// It answers a better question than length: a flat function of sixty lines
	// reads from top to bottom, and one of thirty nested five deep has to be
	// held in the head at once.
	Nesting int
	// Long is the length from which a function counts as a long one, and
	// LongShare is how many of a thousand functions may be. The limits above
	// stop one function at a time. This one sees all of them creeping up to
	// the limit together, which no single change would show (B-107). It is a
	// share, so a program ten times larger may have ten times as many.
	Long      int
	LongShare int
}

// ProductShape is the shape the product is held to.
var ProductShape = Shape{FunctionLines: 60, FileLines: 500, Nesting: 4, Long: 40, LongShare: 15}

// ProductShapes reports everything in the product larger than its limit, all
// of it at once, and what it measured.
//
// Tests are not measured. A table of cases is long by nature and reads better
// as one table than as twenty functions.
func ProductShapes(root string, limit Shape) ([]string, Measured, error) {
	var findings []string
	var measured Measured
	err := eachProductFile(root, ".", func(path, name string) error {
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		file, err := measure(name, source)
		if err != nil {
			return err
		}
		measured.add(file, limit)
		findings = append(findings, file.over(limit)...)
		return nil
	})
	if err != nil {
		return nil, Measured{}, err
	}
	if measured.Long*1000 > measured.Functions*limit.LongShare {
		findings = append(findings, fmt.Sprintf("%d of %d functions hold more than %d lines of code, and the limit is %d in a thousand. "+
			"Each may be inside its own limit while all of them drift towards it: divide the ones this change made longer",
			measured.Long, measured.Functions, limit.Long, limit.LongShare))
	}
	sort.Strings(findings)
	return findings, measured, nil
}

// Measured is what a run looked at, so that a run which looked at nothing
// cannot pass for a clean one.
type Measured struct {
	Files, Functions, Long int
	// Largest are the pieces nearest to each limit, for a person about to add
	// to one of them.
	LargestFile, LargestFunction, DeepestFunction piece
}

// piece is one thing measured: how much of it there is, and what a person
// would call it.
type piece struct {
	size int
	what string
}

func (p piece) or(other piece) piece {
	if other.size > p.size {
		return other
	}
	return p
}

func (m *Measured) add(file measuredFile, limit Shape) {
	m.Files++
	m.LargestFile = m.LargestFile.or(piece{file.lines, file.name})
	for _, function := range file.functions {
		m.Functions++
		if function.lines > limit.Long {
			m.Long++
		}
		m.LargestFunction = m.LargestFunction.or(piece{function.lines, function.what})
		m.DeepestFunction = m.DeepestFunction.or(piece{function.nesting, function.what})
	}
}

type measuredFile struct {
	name      string
	lines     int
	functions []measuredFunction
}

type measuredFunction struct {
	what           string
	lines, nesting int
}

func (f measuredFile) over(limit Shape) []string {
	var findings []string
	if f.lines > limit.FileLines {
		findings = append(findings, fmt.Sprintf("%s holds %d lines of code and the limit is %d. Divide it by what its parts do",
			f.name, f.lines, limit.FileLines))
	}
	for _, function := range f.functions {
		if function.lines > limit.FunctionLines {
			findings = append(findings, fmt.Sprintf("%s holds %d lines of code and the limit is %d",
				function.what, function.lines, limit.FunctionLines))
		}
		if function.nesting > limit.Nesting {
			findings = append(findings, fmt.Sprintf("%s nests %d deep and the limit is %d",
				function.what, function.nesting, limit.Nesting))
		}
	}
	return findings
}

// measure reads the sizes out of one file of source.
func measure(name string, source []byte) (measuredFile, error) {
	fileSet := token.NewFileSet()
	parsed, err := parser.ParseFile(fileSet, name, source, parser.SkipObjectResolution)
	if err != nil {
		return measuredFile{}, err
	}
	code := linesOfCode(source)
	found := measuredFile{name: name, lines: len(code)}
	for _, declaration := range parsed.Decls {
		function, isFunction := declaration.(*ast.FuncDecl)
		if !isFunction || function.Body == nil {
			continue
		}
		from, to := fileSet.Position(function.Pos()).Line, fileSet.Position(function.End()).Line
		lines := 0
		for line := from; line <= to; line++ {
			if code[line] {
				lines++
			}
		}
		found.functions = append(found.functions, measuredFunction{
			what:    fmt.Sprintf("%s:%d %s", name, from, calledAs(function)),
			lines:   lines,
			nesting: nesting(function.Body),
		})
	}
	return found, nil
}

// linesOfCode are the lines on which something of the language begins.
//
// It asks the scanner of the language rather than looking for slashes. A line
// with code and a comment after it is a line of code, and an address in a
// string is not a comment. A text over several lines counts where it starts.
func linesOfCode(source []byte) map[int]bool {
	fileSet := token.NewFileSet()
	file := fileSet.AddFile("", fileSet.Base(), len(source))
	var reader scanner.Scanner
	reader.Init(file, source, nil, 0)
	lines := map[int]bool{}
	for {
		at, kind, text := reader.Scan()
		if kind == token.EOF {
			return lines
		}
		// The scanner puts in the semicolon the end of a line stands for.
		if kind == token.SEMICOLON && text == "\n" {
			continue
		}
		lines[fileSet.Position(at).Line] = true
	}
}

// nesting is how many blocks stand one inside another at the deepest place of
// a body, the body itself left out. Each if, for, switch, select and function
// written inside opens one. An else if is as deep as the if it follows, since
// what follows the word is a statement rather than a block, and the two read
// as one chain.
func nesting(body *ast.BlockStmt) int {
	deepest := 0
	ast.Inspect(body, func(node ast.Node) bool {
		block, isBlock := node.(*ast.BlockStmt)
		if !isBlock || block == body {
			return true
		}
		deepest = max(deepest, 1+nesting(block))
		return false
	})
	return deepest
}

// calledAs is a function the way a person would name it, with the type it
// belongs to in front.
func calledAs(function *ast.FuncDecl) string {
	if function.Recv == nil || len(function.Recv.List) == 0 {
		return function.Name.Name
	}
	receiver := function.Recv.List[0].Type
	if pointer, isPointer := receiver.(*ast.StarExpr); isPointer {
		receiver = pointer.X
	}
	if generic, isGeneric := receiver.(*ast.IndexExpr); isGeneric {
		receiver = generic.X
	}
	if named, isNamed := receiver.(*ast.Ident); isNamed {
		return strings.Join([]string{named.Name, function.Name.Name}, ".")
	}
	return function.Name.Name
}
