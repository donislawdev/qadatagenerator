package take

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/adapter/catalogyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
)

// recordsOf reads comma separated text with the reader of the standard library
// alone, so that nothing this tool does to a file on the way in is repeated
// here.
func recordsOf(text []byte) ([][]string, error) {
	return csv.NewReader(bytes.NewReader(bytes.TrimPrefix(text, []byte("\xef\xbb\xbf")))).ReadAll()
}

// disagreements are the ways a manifest does not tell what happened to a file,
// given the file, its damaged copy and the entries.
//
// Every cell that differs has to have an entry, and every entry that was
// applied has to name a cell that held one value and holds the other.
func disagreements(before, after [][]string, defects []manifest.Defect) []string {
	if len(before) != len(after) {
		return []string{fmt.Sprintf("the file has %d records and its copy %d", len(before), len(after))}
	}
	columns := map[string]int{}
	for at, name := range before[0] {
		columns[name] = at
	}
	var wrong []string
	told := map[cell]bool{}
	for _, defect := range defects {
		if !defect.Applied {
			continue
		}
		column, known := columns[defect.Location.Field]
		row := defect.Location.Row
		if !known || row < 1 || row >= len(before) {
			wrong = append(wrong, fmt.Sprintf("%s names row %d of %q, which the file does not have",
				defect.ID, row, defect.Location.Field))
			continue
		}
		told[cell{row, column}] = true
		wrong = append(wrong, entryFaults(defect, before[row][column], after[row][column])...)
	}
	return append(wrong, untold(before, after, told)...)
}

// cell is one place in a file, counted from the header.
type cell struct{ row, column int }

// entryFaults are the values an entry names and its cell did not hold.
func entryFaults(defect manifest.Defect, before, after string) []string {
	var wrong []string
	if defect.HasValueAfter && after != defect.ValueAfter {
		wrong = append(wrong, fmt.Sprintf("%s says row %d of %q holds %q and it holds %q",
			defect.ID, defect.Location.Row, defect.Location.Field, defect.ValueAfter, after))
	}
	if defect.HasValueBefore && before != defect.ValueBefore {
		wrong = append(wrong, fmt.Sprintf("%s says row %d of %q held %q and it held %q",
			defect.ID, defect.Location.Row, defect.Location.Field, defect.ValueBefore, before))
	}
	return wrong
}

// untold are the cells that changed without an entry.
func untold(before, after [][]string, told map[cell]bool) []string {
	var wrong []string
	for row := range before {
		for column := range before[row] {
			if before[row][column] != after[row][column] && !told[cell{row, column}] {
				wrong = append(wrong, fmt.Sprintf("row %d, column %d went from %q to %q and no entry says so",
					row, column, before[row][column], after[row][column]))
			}
		}
	}
	return wrong
}

// 🔴 Whatever file somebody brings, it is either refused with a reason or its
// damaged copy differs from it exactly where the manifest says.
//
// This is the promise the whole tool stands on, asked of files nobody thought
// of. The file is read back by a reader that is not ours, so a value this tool
// changed on the way in or out shows as a change without an entry.
func FuzzTheManifestTellsEverythingThatChangedInAFile(f *testing.F) {
	people := "id,first_name,last_name,email\n"
	for range 9 {
		people += "1,Zofia,Świętek,zofia@example.com\n"
	}
	for _, seed := range []string{
		people, "a\n1\n", "a,b\n\"x\ny\",\"\"\"\"\n", "a\n\"\"\n", "a,b\r\n1,2\r\n",
		"a;b\n1;2\n", // punctuation: test data
		"\xef\xbb\xbfid,v\n1,2\n", "a,b\n1\n", "a,a\n1,2\n", "a\n\xff\n", "a\n\"open\n", "", "\n", ",\n,\n",
		" a ,b\n 1 , \n", "a,b\n\"1\r\n2\",3\n", "card\n4111111111111111\n4111111111111111\n",
	} {
		f.Add([]byte(seed), "one")
	}
	for _, seed := range []string{"", " ", "\v", "\x00", "\xff"} {
		f.Add([]byte(people), seed)
	}
	described, err := catalogyaml.Load()
	if err != nil {
		f.Fatalf("the catalog inside this binary could not be read: %v", err)
	}
	settings := Defaults()
	settings.Layers = []string{"L2", "L3", "L4", "UNI", "REV"}
	settings.Rows = "100%"
	settings.PerRow = PerRowChoices()[len(PerRowChoices())-1]
	settings.Overwrite = true

	f.Fuzz(func(t *testing.T, content []byte, seed string) {
		settings := settings
		settings.Seed = seed
		dir := t.TempDir()
		settings.Out = filepath.Join(dir, "out")
		source := filepath.Join(dir, "source.csv")
		if err := os.WriteFile(source, content, 0o600); err != nil {
			t.Fatal(err)
		}
		opened, err := Open(source, settings, corrupt.NeverStops{})
		if err != nil {
			if len(err.Error()) > longestRefusal {
				t.Errorf("a file of %d bytes was refused in %d", len(content), len(err.Error()))
			}
			return
		}
		defer func() { _ = opened.Close() }()
		if _, err := opened.Corrupt(settings, described, corrupt.NeverStops{}, time.Unix(0, 0)); err != nil {
			t.Fatalf("the file was read and then not damaged: %v", err)
		}
		record, err := manifestjson.Load(filepath.Join(settings.Out, manifestjson.Name))
		if err != nil {
			t.Fatalf("the manifest of the run cannot be read back: %v", err)
		}
		damaged, err := os.ReadFile(filepath.Join(settings.Out, OutputName(source)))
		if err != nil {
			t.Fatal(err)
		}
		before, err := recordsOf(content)
		if err != nil {
			t.Fatalf("this tool reads a file the standard reader refuses: %v", err)
		}
		after, err := recordsOf(damaged)
		if err != nil {
			t.Fatalf("the damaged copy cannot be read: %v\n%q", err, damaged)
		}
		if wrong := disagreements(before, after, record.Defects()); len(wrong) > 0 {
			t.Errorf("%s\nfrom %q\nto   %q", strings.Join(wrong, "\n"), content, damaged)
		}
	})
}

// longestRefusal is how long a refusal of a file may be. It carries names and
// values out of the file, and a file can hold a name of any length.
const longestRefusal = 2000

// The comparison above has to see a change nobody told, a change told wrong and
// a record that is gone, or the target proves nothing.
func TestTheComparisonOfAFileWithItsManifestSeesEachKindOfLie(t *testing.T) {
	before := [][]string{{"a", "b"}, {"1", "2"}, {"3", "4"}}
	told := manifest.Defect{ID: "d1", Applied: true, Location: manifest.Location{Row: 1, Field: "b"},
		ValueBefore: "2", HasValueBefore: true, ValueAfter: "x", HasValueAfter: true}
	with := func(change func(*manifest.Defect)) []manifest.Defect {
		defect := told
		change(&defect)
		return []manifest.Defect{defect}
	}
	damaged := [][]string{{"a", "b"}, {"1", "x"}, {"3", "4"}}
	if wrong := disagreements(before, damaged, []manifest.Defect{told}); len(wrong) != 0 {
		t.Fatalf("a manifest that tells the truth is called wrong: %v", wrong)
	}
	for _, each := range []struct {
		why     string
		after   [][]string
		defects []manifest.Defect
	}{
		{"nothing told", damaged, nil},
		{"told as not applied", damaged, with(func(d *manifest.Defect) { d.Applied = false })},
		{"another value told", damaged, with(func(d *manifest.Defect) { d.ValueAfter = "y" })},
		{"another value before", damaged, with(func(d *manifest.Defect) { d.ValueBefore = "9" })},
		{"another row told", damaged, with(func(d *manifest.Defect) { d.Location.Row = 2 })},
		{"a column nobody has", damaged, with(func(d *manifest.Defect) { d.Location.Field = "c" })},
		{"a record gone", damaged[:2], []manifest.Defect{told}},
		{"a header changed", [][]string{{"a", "c"}, {"1", "x"}, {"3", "4"}}, []manifest.Defect{told}},
	} {
		if wrong := disagreements(before, each.after, each.defects); len(wrong) == 0 {
			t.Errorf("%s was not noticed", each.why)
		}
	}
}
