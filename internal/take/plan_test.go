package take

import (
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/donislawdev/qadatagenerator/internal/app/corrupt"
)

// A directory left unnamed becomes the folder of the source, one named without
// its root is taken inside that folder, and one named from its root stays as
// it was typed (B-302, B-207).
func TestADirectoryIsCountedFromTheFolderOfTheSource(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "in")
	source := filepath.Join(folder, "contacts.csv")
	elsewhere := filepath.Join(t.TempDir(), "elsewhere")
	// A separator and a name, which is rooted everywhere and whole only where
	// paths have no drive, so on Windows it is the one rooted path that is not
	// whole.
	fromTheRoot := string(filepath.Separator) + "elsewhere"
	for _, each := range []struct {
		name, out, source, want string
	}{
		{"nothing named", "", source, folder},
		{"a file named without a folder", "", "contacts.csv", "."},
		{"a directory named without its root", "written", source, filepath.Join(folder, "written")},
		{"the dot the command line defaults to", DefaultOut, source, folder},
		{"a directory above the folder", "..", source, filepath.Dir(folder)},
		{"a whole path", elsewhere, source, elsewhere},
		{"a path from the root of the drive", fromTheRoot, source, fromTheRoot},
	} {
		settings := Defaults()
		settings.Out = each.out
		if got := settings.Beside(each.source).Out; got != each.want {
			t.Errorf("%s: writes into %q, want %q", each.name, got, each.want)
		}
	}
}

// The plan of a run says, for each layer that was named, how much of it can be
// done to this file, and the two sums are the sums of those rows.
//
// # Why a row per layer and not only the sums
//
// Two sums say that something is missing and not what. Somebody who ordered
// two layers and reads six of sixteen cannot tell which of the two their file
// can barely carry, and that is the question the manifest exists to answer
// about a run before anybody runs it (DEC-245).
//
// The order is the order the layers were named, because the screen draws the
// rows in the order a person ticked the boxes and the command line prints them
// in the order --layers listed them, and both are that order.
func TestThePlanSplitsWhatItWouldDoByLayerInTheOrderTheLayersWereNamed(t *testing.T) {
	dir := t.TempDir()
	settings := usable()
	settings.Layers = []string{"L3", "L2"}
	opened, err := Open(sourceFile(t, dir), settings, corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("the file could not be read: %v", err)
	}
	defer func() { _ = opened.Close() }()

	planned, err := opened.Plan(settings, loaded(t))
	if err != nil {
		t.Fatalf("a usable plan was refused: %v", err)
	}
	if len(planned.ByLayer) != 2 || planned.ByLayer[0].Layer != "L3" || planned.ByLayer[1].Layer != "L2" {
		t.Fatalf("the plan splits into %v, want the two layers in the order they were named", planned.ByLayer)
	}
	ordered, possible := 0, 0
	for _, layer := range planned.ByLayer {
		if layer.Ordered <= 0 {
			t.Errorf("layer %s: the catalog describes no damage in it, so it is not a layer anybody can name", layer.Layer)
		}
		if layer.Possible < 0 || layer.Possible > layer.Ordered {
			t.Errorf("layer %s: %d possible of %d ordered", layer.Layer, layer.Possible, layer.Ordered)
		}
		ordered += layer.Ordered
		possible += layer.Possible
	}
	if ordered != planned.Ordered || possible != planned.Possible {
		t.Errorf("the rows sum to %d of %d, and the plan says %d of %d",
			possible, ordered, planned.Possible, planned.Ordered)
	}
	if len(planned.Skipped) != planned.Ordered-planned.Possible || len(planned.Skipped) == 0 {
		t.Errorf("%d kinds are named as skipped, and %d of %d are possible, so the rest go without a word",
			len(planned.Skipped), planned.Possible, planned.Ordered)
	}
}

// 🔴 The defects a plan says a run will order are the defects the run reports
// as ordered, on a real file, for shares that choose none, some and all of it.
//
// The two numbers stand on one screen a few lines apart, the plan before the
// run and the counts after it (DEC-345). A seed other than the one the file was
// opened with is counted again rather than read off the tally the opening made,
// and the case with a second seed holds that road to the same answer.
func TestThePlanCountsWhatTheRunThenOrders(t *testing.T) {
	dir := t.TempDir()
	source := sourceFile(t, dir)
	described := loaded(t)
	opening := usable()
	opened, err := Open(source, opening, corrupt.NeverStops{})
	if err != nil {
		t.Fatalf("the file could not be read: %v", err)
	}
	defer func() { _ = opened.Close() }()

	chose := map[string]bool{}
	for _, each := range []struct{ rows, perRow, seed string }{
		{"0%", "", opening.Seed}, {"", "", opening.Seed}, {"40%", "any", opening.Seed},
		{"100%", "", opening.Seed}, {"40%", "any", "another"},
	} {
		settings := usable()
		// Damage of the first layer suits any text, and nothing of the second can
		// be done to this file, so a run orders some and skips some.
		settings.Layers = []string{"UNI", "L5"}
		settings.Rows, settings.PerRow, settings.Seed = each.rows, each.perRow, each.seed
		settings.Out = filepath.Join(dir, each.rows+each.perRow+each.seed)
		planned, err := opened.Plan(settings, described)
		if err != nil {
			t.Fatalf("%+v: a usable plan was refused: %v", each, err)
		}
		result, err := opened.Corrupt(settings, described, corrupt.NeverStops{}, time.Now())
		if err != nil {
			t.Fatalf("%+v: the run did not finish: %v", each, err)
		}
		if planned.Expected.Defects != result.Counts.Requested ||
			!slices.Equal(planned.Skipped, result.Counts.Skipped) {
			t.Errorf("%+v: the plan said %+v and skipped %d kinds, and the run ordered %d and skipped %d",
				each, planned.Expected, len(planned.Skipped), result.Counts.Requested, len(result.Counts.Skipped))
		}
		if planned.Expected.Rows != sourceRows {
			t.Errorf("%+v: the plan counts %d records of a file holding %d", each, planned.Expected.Rows, sourceRows)
		}
		switch planned.Expected.Chosen {
		case 0:
			chose["none"] = true
		case sourceRows:
			chose["all"] = true
		default:
			chose["some"] = true
		}
	}
	if len(chose) != 3 {
		t.Errorf("the shares chose %v of none, some and all, so a case is not being tested", chose)
	}
}
