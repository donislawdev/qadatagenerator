package guard

import (
	"path/filepath"
	"strings"
	"testing"
)

// The rule applied to the repository as it stands: one file may call C, and
// only the Windows names its entry lists.
func TestTheProductCallsCOnlyWhereItIsAllowed(t *testing.T) {
	root, err := ModuleRoot()
	if err != nil {
		t.Fatalf("cannot find the module root: %v", err)
	}
	findings, err := CgoUse(root, CgoAllowed, CgoOwnC)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("C is called where it may not be:\n%s\n\n"+
			"guard.CgoAllowed says which file may call C and which names it may take, and\n"+
			"guard.CgoOwnC which file may write C and the words it may hold. Widening either\n"+
			"is a decision about the promise that nothing here reaches outside this machine, not a\n"+
			"formality.",
			strings.Join(findings, "\n"))
	}
}

// Without this the rule above would pass by scanning a tree that is not there,
// and the C of the file chooser would pass unread. Read with its names allowed
// and its own C not, every line of that C is refused.
func TestTheCScanReachesTheProduct(t *testing.T) {
	root, err := ModuleRoot()
	if err != nil {
		t.Fatalf("cannot find the module root: %v", err)
	}
	findings, err := CgoUse(root, nil, nil)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if !strings.Contains(strings.Join(findings, "\n"), "console_windows.go imports C") {
		t.Fatalf("scanning the repository with no allowance did not report the file that calls C, "+
			"so the walk is not reaching it: %v", findings)
	}
	findings, err = CgoUse(root, CgoAllowed, nil)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if !strings.Contains(strings.Join(findings, "\n"), `dialog_windows.go writes "static HRESULT chooserCreate`) {
		t.Fatalf("scanning the repository with no C allowed did not report the C of the file chooser, "+
			"so CgoOwnC is not what lets it through: %v", findings)
	}
}

// C a file may write passes when every word is listed, and is refused for a
// word nobody listed, a listed word it no longer writes, a directive, and
// anything that hides a word or calls an address. A file allowed C of its own
// but not to call C is refused too.
func TestCScannerHoldsCAFileWritesToItsWords(t *testing.T) {
	// The C below is what a file would hand to the C compiler, so its
	// semicolons end statements.
	const function = "static int answer(void) { return 1; }" // punctuation: test data
	words := []string{"static", "int", "answer", "void", "return", "1"}
	cases := []struct {
		name    string
		c       string
		words   []string
		refused string
	}{
		{"every word listed", function, words, ""},
		{"spread over lines", "static int answer(void)\n{\n\treturn 1;\n}", words, ""}, // punctuation: test data
		{"a word nobody listed", "static int answer(void) { return socket(); }", words, // punctuation: test data
			"writes the word socket in its own C"},
		{"a listed word no longer written", function, append(words, "socket"), "no longer writes the word socket"},
		{"a macro", "#define answer socket\n" + function, words, "#define answer socket"},
		{"a macro written with the other hash", "%:define answer socket\n" + function, words, "%:define"},
		{"a comment", function + " // socket", words, "writes // in its own C"},
		{"a block comment", "static int /* socket */ answer(void) { return 1; }", words, "writes /* in its own C"}, // punctuation: test data
		{"a backslash", "static int ans\\\nwer(void) { return 1; }", // punctuation: test data
			[]string{"static", "int", "ans", "wer", "void", "return", "1"}, `writes \ in its own C`},
		{"a quote", "static int answer(void) { return sizeof \"x\"; }", append(words, "sizeof", "x"), // punctuation: test data
			`writes " in its own C`},
		{"a call through a cast", "static void run(void *at) { ((void (*)(void))at)(); }", // punctuation: test data
			[]string{"static", "void", "run", "at"}, "writes )( in its own C"},
		{"the same with space between", "static void run(void *at) { ((void (*) (void))at) (); }", // punctuation: test data
			[]string{"static", "void", "run", "at"}, "writes )( in its own C"},
		{"a call through a table", "static void run(void **at) { at[0](); }", // punctuation: test data
			[]string{"static", "void", "run", "at", "0"}, "writes ]( in its own C"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			preamble := "/*\n#include <windows.h>\n" + c.c + "\n*/"
			if strings.Contains(c.c, "*/") {
				preamble = "// #include <windows.h>\n// " + strings.ReplaceAll(c.c, "\n", "\n// ")
			}
			writeGo(t, filepath.Join(dir, "own.go"), "package sample\n\n"+preamble+"\nimport \"C\"\n\nfunc ask() { C.answer() }\n")
			findings, err := CgoUse(dir, map[string][]string{"own.go": {"answer"}}, map[string][]string{"own.go": c.words})
			if err != nil {
				t.Fatalf("scan failed: %v", err)
			}
			if c.refused == "" {
				if len(findings) != 0 {
					t.Fatalf("C keeping to its words was refused: %v", findings)
				}
				return
			}
			if !strings.Contains(strings.Join(findings, "\n"), c.refused) {
				t.Fatalf("expected a finding naming %s, got %v", c.refused, findings)
			}
		})
	}

	findings, err := CgoUse(t.TempDir(), nil, map[string][]string{"own.go": words})
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	if len(findings) != 1 || !strings.Contains(findings[0], "guard.CgoOwnC names own.go") {
		t.Fatalf("a file allowed C of its own and not to call C was not reported: %v", findings)
	}
}

// A file nobody allowed is a finding, the same file with its names allowed is
// not, and a name beyond the entry is one again.
func TestCScannerSeesAFileNobodyAllowedAndANameBeyondItsEntry(t *testing.T) {
	dir := t.TempDir()
	writeGo(t, filepath.Join(dir, "reaching.go"), `package sample

/*
#include <winsock2.h>
*/
import "C"

func open() { C.FreeConsole() }

func dial() { C.socket(2, 1, 0) }
`)

	findings := scanC(t, dir, nil)
	if len(findings) != 1 || !strings.Contains(findings[0], "only the files in guard.CgoAllowed") {
		t.Fatalf("a file calling C with no allowance was not reported: %v", findings)
	}

	findings = scanC(t, dir, map[string][]string{"reaching.go": {"FreeConsole", "socket"}})
	if len(findings) != 0 {
		t.Fatalf("the allowed file was still reported: %v", findings)
	}

	findings = scanC(t, dir, map[string][]string{"reaching.go": {"FreeConsole"}})
	if len(findings) != 1 || !strings.Contains(findings[0], "C.socket") {
		t.Fatalf("a name outside the allowance was not reported: %v", findings)
	}
}

// C written above the import is a function with any name doing anything, and a
// flag can change what an allowed name means, so only system headers, the
// linker flags in CgoLinkerFlags and the compiler flags in CgoCompilerFlags may
// stand there. A flag taking the word after it is read with that word, so an
// allowed language or framework does not let another through. The allowed
// preamble is asked too, written both ways cgo reads, or the check could
// refuse every one.
func TestCScannerSeesCWrittenAboveTheImport(t *testing.T) {
	const single, grouped = "import \"C\"", "import (\n\t\"C\"\n)"
	cases := []struct {
		name     string
		preamble string
		imports  string
		refused  string
	}{
		{"build line and system header", "/*\n#cgo LDFLAGS: -Wl,--subsystem,windows\n#include <windows.h>\n*/", single, ""},
		{"the same in line comments", "// #cgo LDFLAGS: -Wl,--subsystem,windows\n// #include <windows.h>", single, ""},
		{"a function of its own", "/*\n#include <windows.h>\nstatic void hello(void) { }\n*/", single, "static void hello(void) { }"},
		{"a function above an import of one in parentheses", "/*\nstatic void hello(void) { }\n*/", grouped, "static void hello(void) { }"},
		{"a header of our own", "/*\n#include \"ours.h\"\n*/", single, `#include \"ours.h\"`},
		{"a macro renaming an allowed call", "// #define FreeConsole socket", single, "#define FreeConsole socket"},
		{"a directive the comment text leaves out", "//line hidden.go:1\n// #include <windows.h>", single, "line hidden.go:1"},
		{"the allowed flag for one system", "// #cgo windows LDFLAGS: -Wl,--subsystem,windows", single, ""},
		{"a compiler flag renaming an allowed call", "// #cgo CFLAGS: -DFreeConsole=socket", single, "passes -DFreeConsole=socket to the compiler"},
		{"the same flag after a tab", "/*\n#cgo\tCPPFLAGS: -DFreeConsole=socket\n*/", single, `#cgo\tCPPFLAGS`},
		{"the language and the frameworks of a panel", "/*\n#cgo CFLAGS: -x objective-c\n#cgo LDFLAGS: -framework AppKit\n*/", single, ""},
		{"another language", "// #cgo CFLAGS: -x c++", single, "passes -x c++ to the compiler"},
		{"the language with a renaming flag beside it", "// #cgo CFLAGS: -x objective-c -DFreeConsole=socket", single, "passes -DFreeConsole=socket"},
		{"a framework nobody named", "// #cgo LDFLAGS: -framework AppKit -framework Network", single, "passes -framework Network to the linker"},
		{"a framework flag with nothing after it", "// #cgo LDFLAGS: -framework", single, "passes -framework to the linker"},
		{"a linker flag nobody named", "// #cgo LDFLAGS: -Wl,--subsystem,windows -lws2_32", single, "passes -lws2_32 to the linker"},
		{"a library found by pkg-config", "// #cgo pkg-config: ws2", single, "#cgo pkg-config: ws2"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			writeGo(t, filepath.Join(dir, "calling.go"), "package sample\n\n"+c.preamble+"\n"+c.imports+"\n\nfunc stop() { C.FreeConsole() }\n")
			findings := scanC(t, dir, map[string][]string{"calling.go": {"FreeConsole"}})
			if c.refused == "" {
				if len(findings) != 0 {
					t.Fatalf("a preamble of build lines and system headers was refused: %v", findings)
				}
				return
			}
			if len(findings) != 1 || !strings.Contains(findings[0], c.refused) {
				t.Fatalf("expected one finding naming %s, got %v", c.refused, findings)
			}
		})
	}
}

// 🔴 The exception is one package wide in the network rule and no wider. The
// window's package may import C, the store may not.
func TestTheNetworkRuleStillRefusesCOutsideTheAllowedPackage(t *testing.T) {
	allowed := Package{Path: "cmd/qadg-gui", Imports: []string{"C"}}
	other := Package{Path: "internal/adapter/store", Imports: []string{"C"}}

	findings := Network([]Package{allowed, other})
	if len(findings) != 1 || !strings.Contains(findings[0], "internal/adapter/store") {
		t.Fatalf("expected the package with no allowance to be the only finding, got %v", findings)
	}
}

func scanC(t *testing.T, dir string, allowed map[string][]string) []string {
	t.Helper()
	findings, err := CgoUse(dir, allowed, nil)
	if err != nil {
		t.Fatalf("scan failed: %v", err)
	}
	return findings
}
