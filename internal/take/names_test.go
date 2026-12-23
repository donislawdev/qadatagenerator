package take

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
)

// namedRows is how many records the files below hold. The entries about people
// take turns with the other entries of their layer, so the file has to be long
// enough for each of them to come round several times.
const namedRows = 60

// peopleFile writes a file this tool did not make, under the headers given, with
// the same row in every record.
func peopleFile(t *testing.T, dir string, header, row string) string {
	t.Helper()
	lines := []string{header}
	for range namedRows {
		lines = append(lines, row)
	}
	path := filepath.Join(dir, "people.csv")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("cannot write the file this test damages: %v", err)
	}
	return path
}

// namesDamaged runs the layer of unusual but valid values over every record of
// a file and returns the entries about names the manifest holds, and the damage
// about names it says was skipped.
func namesDamaged(t *testing.T, header, row string) ([]manifest.Defect, []manifest.Skipped) {
	t.Helper()
	dir := t.TempDir()
	settings := usable()
	settings.Layers = []string{"REV"}
	settings.Rows = "100%"
	settings.Out = filepath.Join(dir, "out")
	opened, err := Open(peopleFile(t, dir, header, row), settings, corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("the file could not be read: %v", err)
	}
	defer func() { _ = opened.Close() }()
	if _, err := opened.Corrupt(settings, loaded(t), corrupt.NeverStops{}, time.Now()); err != nil {
		t.Fatalf("the run did not finish: %v", err)
	}
	record, err := manifestjson.Load(filepath.Join(settings.Out, manifestjson.Name))
	if err != nil {
		t.Fatalf("the manifest could not be read back: %v", err)
	}
	var names []manifest.Defect
	for _, defect := range record.Defects() {
		if strings.HasPrefix(string(defect.Mutator), "REV.name.") {
			names = append(names, defect)
		}
	}
	var skipped []manifest.Skipped
	for _, each := range record.Run().Skipped {
		if strings.HasPrefix(string(each.Mutator), "REV.name.") {
			skipped = append(skipped, each)
		}
	}
	return names, skipped
}

// 🔴 In somebody else's file, a surname with an apostrophe lands only under a
// header naming surnames, a name with accents under one naming a given name or
// a surname, and nothing about names lands on a column of towns.
//
// This is the whole road a header travels: read in the inference, answered by
// the column, aimed by the selector, carried out by the damage, written to the
// manifest. Each step has its own test, and none of them sees the others drop
// the answer.
func TestNamesLandOnlyUnderAHeaderNamingThem(t *testing.T) {
	landed := map[catalog.ID]map[string]int{}
	names, _ := namesDamaged(t, "miasto,imi\U00000119,nazwisko", "Szczyrk,Anna,Nowak")
	for _, defect := range names {
		if !defect.Applied {
			t.Errorf("%s was refused in row %d of a file with a column for it: %s",
				defect.Mutator, defect.Location.Row, defect.FailureReason)
			continue
		}
		if landed[defect.Mutator] == nil {
			landed[defect.Mutator] = map[string]int{}
		}
		landed[defect.Mutator][defect.Location.Field]++
	}
	allowed := map[catalog.ID][]string{
		"REV.name.apostrophe":   {"nazwisko"},
		"REV.name.null_surname": {"nazwisko"},
		"REV.name.diacritics":   {"imi\U00000119", "nazwisko"},
		"REV.name.cjk":          {"imi\U00000119", "nazwisko"},
	}
	for id, columns := range allowed {
		if len(landed[id]) == 0 {
			t.Errorf("%s never landed, so this test says nothing about where it lands", id)
		}
		for column, times := range landed[id] {
			if !strings.Contains(","+strings.Join(columns, ",")+",", ","+column+",") {
				t.Errorf("%s landed %d times on %q, which may carry only %v", id, times, column,
					columns)
			}
		}
	}
}

// 🔴 Under a header naming a whole name, every entry about names lands, and each
// puts a whole name in place of the whole value.
//
// The column holds a given name and a surname in one value, and nothing in the
// value says where one ends. The damage never looks for the surname, it
// replaces all of it, so the value written has to be a whole name rather than
// a surname alone.
func TestAWholeNameGetsAWholeNameInItsPlace(t *testing.T) {
	const whole = "imi\U00000119 i nazwisko"
	landed := map[catalog.ID]int{}
	names, _ := namesDamaged(t, "miasto,"+whole, "Szczyrk,Anna Nowak")
	for _, defect := range names {
		if !defect.Applied {
			t.Errorf("%s was refused in row %d of a file with a column for it: %s",
				defect.Mutator, defect.Location.Row, defect.FailureReason)
			continue
		}
		landed[defect.Mutator]++
		if defect.Location.Field != whole {
			t.Errorf("%s landed on %q, which holds no names", defect.Mutator, defect.Location.Field)
		}
		if defect.ValueBefore != "Anna Nowak" || defect.ValueAfter == "Anna Nowak" ||
			!wholeNameShape(defect.ValueAfter) {
			t.Errorf("%s put %q in place of %q, where a whole name was due", defect.Mutator,
				defect.ValueAfter, defect.ValueBefore)
		}
	}
	for _, id := range []catalog.ID{"REV.name.apostrophe", "REV.name.null_surname",
		"REV.name.diacritics", "REV.name.cjk"} {
		if landed[id] == 0 {
			t.Errorf("%s never landed on a column of whole names", id)
		}
	}
}

// wholeNameShape is a given name and a surname with one space between, or two
// characters with none, which is how a whole Chinese name is written.
func wholeNameShape(value string) bool {
	if words := strings.Split(value, " "); len(words) == 2 && words[0] != "" && words[1] != "" {
		return true
	}
	return !strings.Contains(value, " ") && len([]rune(value)) == 2
}

// Without a header naming them, damage about names is named in the manifest as
// skipped rather than guessed onto a column of text, and the reason is what the
// run lacks rather than the value.
func TestWithoutAHeaderNamingThemNamesAreSkippedRatherThanGuessed(t *testing.T) {
	names, skipped := namesDamaged(t, "miasto,uwagi", "Szczyrk,Anna Nowak")
	for _, defect := range names {
		t.Errorf("%s was ordered in row %d of a file with no column of names",
			defect.Mutator, defect.Location.Row)
	}
	lacking := 0
	for _, each := range skipped {
		if each.FailureKind == manifest.RunLacksCapability {
			lacking++
		}
	}
	if lacking < 4 {
		t.Errorf("%d kinds of damage about names were skipped for want of a column of names, "+
			"want the four this build carries out: %+v", lacking, skipped)
	}
}
