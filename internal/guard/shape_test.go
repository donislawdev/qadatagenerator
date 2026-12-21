package guard

import (
	"strings"
	"testing"
)

// Nothing in the product has grown past what a person can follow.
func TestNothingInTheProductHasGrownPastItsLimit(t *testing.T) {
	root, err := ModuleRoot()
	if err != nil {
		t.Fatalf("cannot find the module root: %v", err)
	}
	findings, measured, err := ProductShapes(root, ProductShape)
	if err != nil {
		t.Fatalf("cannot measure the product: %v", err)
	}
	if measured.Files < 300 || measured.Functions < 2000 {
		t.Fatalf("only %d files and %d functions were measured, which is not the product", measured.Files, measured.Functions)
	}
	t.Logf("%d files, the largest %d lines of code (%s)", measured.Files, measured.LargestFile.size, measured.LargestFile.what)
	t.Logf("%d functions, the longest %d lines of code (%s), %d of them over %d", measured.Functions,
		measured.LargestFunction.size, measured.LargestFunction.what, measured.Long, ProductShape.Long)
	t.Logf("the deepest nesting is %d (%s)", measured.DeepestFunction.size, measured.DeepestFunction.what)
	if len(findings) > 0 {
		t.Errorf("%d things have grown past guard.ProductShape, which may only be lowered:\n%s",
			len(findings), strings.Join(findings, "\n"))
	}
}

// What counts as a line of code decides what the limit is a limit on, so each
// kind of line is asked about on its own.
func TestALimitOnSizeCountsCodeAndNotExplanation(t *testing.T) {
	const head = "package sample\n\nfunc f() int {\n"
	const foot = "\treturn 1\n}\n"
	cases := []struct {
		name, added string
		lines       int
	}{
		{"nothing", "", 0},
		{"a statement", "\t_ = 1\n", 1},
		{"a statement and why it is there", "\t_ = 1 // the reason\n", 1},
		{"ninety lines of why", strings.Repeat("\t// the reason\n", 90), 0},
		{"a comment of the other kind", "\t/* the\n\treason */\n", 0},
		{"blank lines", "\n\n\n", 0},
		{"slashes inside a string", "\t_ = \"// not a comment\"\n", 1},
		{"a text over several lines", "\t_ = `one\ntwo // three\n\nfour`\n", 1},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			file, err := measure("sample.go", []byte(head+test.added+foot))
			if err != nil {
				t.Fatal(err)
			}
			// The package clause, the head of the function, its return and
			// its closing brace are there in every case.
			if file.lines != 4+test.lines || file.functions[0].lines != 3+test.lines {
				t.Errorf("wanted %d lines in the file and %d in the function, got %d and %d",
					4+test.lines, 3+test.lines, file.lines, file.functions[0].lines)
			}
		})
	}
}

func TestNestingIsWhatAPersonSeesIndented(t *testing.T) {
	cases := []struct {
		name, body string
		deep       int
	}{
		{"flat", "\ta()\n\tb()\n", 0},
		{"one block", "\tif x {\n\t\ta()\n\t}\n", 1},
		{"two blocks one after the other", "\tif x {\n\t\ta()\n\t}\n\tfor x {\n\t\tb()\n\t}\n", 1},
		{"a chain of else if", "\tif x {\n\t\ta()\n\t} else if y {\n\t\tb()\n\t} else if z {\n\t\tc()\n\t} else {\n\t\td()\n\t}\n", 1},
		{"a block inside the end of a chain", "\tif x {\n\t\ta()\n\t} else if y {\n\t\tb()\n\t} else {\n\t\tfor z {\n\t\t\tc()\n\t\t}\n\t}\n", 2},
		{"a switch", "\tswitch x {\n\tcase 1:\n\t\tif y {\n\t\t\ta()\n\t\t}\n\t}\n", 2},
		{"a function handed over", "\ta(func() {\n\t\tif x {\n\t\t\tb()\n\t\t}\n\t})\n", 2},
		{"a function in the condition", "\tif a(func() {\n\t\tfor x {\n\t\t\tb()\n\t\t}\n\t}) {\n\t\tc()\n\t}\n", 2},
		{"every kind at once", "\tfor range x {\n\t\tselect {\n\t\tcase <-y:\n\t\t\tswitch z.(type) {\n\t\t\tcase int:\n\t\t\t\tif w {\n\t\t\t\t\ta()\n\t\t\t\t}\n\t\t\t}\n\t\t}\n\t}\n", 4},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			file, err := measure("sample.go", []byte("package sample\n\nfunc f() {\n"+test.body+"}\n"))
			if err != nil {
				t.Fatal(err)
			}
			if got := file.functions[0].nesting; got != test.deep {
				t.Errorf("wanted %d, got %d", test.deep, got)
			}
		})
	}
}

// Each limit is met by a file built to stand on it, and broken by one step
// further, so none of them is a number nobody reads.
func TestEachLimitOnShapeStopsWhatIsOneStepOverIt(t *testing.T) {
	limit := Shape{FunctionLines: 6, FileLines: 14, Nesting: 2, Long: 5, LongShare: 500}
	function := func(name string, statements int) string {
		return "func " + name + "() {\n" + strings.Repeat("\ta()\n", statements) + "}\n"
	}
	cases := []struct {
		name, body, want string
	}{
		{"everything on its limit", function("longest", 4) + function("short", 2) +
			"func (s *some) deep() {\n\tif x { if y { a() } }\n}\n", ""},
		{"a function one line longer", function("longest", 5) + function("short", 1), "sample.go:3 longest holds 7 lines of code and the limit is 6"},
		{"a file one line longer", function("one", 3) + function("two", 3) + function("three", 2),
			"sample.go holds 15 lines of code and the limit is 14"},
		{"one block deeper", function("short", 1) + "func (s *some) deep() {\n\tif x { if y { if z { a() } } }\n}\n",
			"sample.go:6 some.deep nests 3 deep and the limit is 2"},
		{"too many long ones", function("one", 4) + function("two", 4),
			"2 of 2 functions hold more than 5 lines of code, and the limit is 500 in a thousand"},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			written := writtenUnder(t, root, "internal/sample")
			written("sample.go", "package sample\n\n"+test.body)
			written("sample_test.go", "package sample\n\n"+function("long", 90))
			findings, _, err := ProductShapes(root, limit)
			if err != nil {
				t.Fatal(err)
			}
			if test.want == "" {
				if len(findings) != 0 {
					t.Errorf("wanted no finding, got:\n%s", strings.Join(findings, "\n"))
				}
				return
			}
			if len(findings) != 1 || !strings.HasPrefix(strings.TrimPrefix(findings[0], "internal/sample/"), test.want) {
				t.Errorf("wanted one finding starting with\n%s\ngot %d:\n%s", test.want, len(findings), strings.Join(findings, "\n"))
			}
		})
	}
}
