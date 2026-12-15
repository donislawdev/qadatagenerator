package values

import "testing"

// Every generator says what type of field it fills.
//
// # What went wrong once, on 2026-09-06
//
// A fourteenth generator was added to the registry and not to the map of types
// that stood beside it then. Nothing failed. The column it fills carries no
// type, an entry of the catalog covers an untyped column only through the
// reserved word any, and two of the fifty two entries use it. So the new scheme
// silently left fifty entries inapplicable. The type is a field of the entry
// since 2026-12-15 (DEC-372), so it cannot be left in another file, but it can
// still be left out of the entry, and this is what notices.
func TestEveryGeneratorSaysWhatKindOfValueItProduces(t *testing.T) {
	for name, known := range producers {
		if known.fieldType == "" {
			t.Errorf("the generator %s says nothing about the type of field it fills, so the column "+
				"is matched only by entries using the reserved word any", name)
		}
	}
}

// A name is declared in one file of the registry.
//
// The registry is gathered from several maps (registry.go), and the compiler
// refuses a name twice in one map but not in two. gathered keeps the first and
// would drop the second without a word, which is a kind that seems to exist in
// its file and is never produced.
func TestNoKindIsDeclaredTwice(t *testing.T) {
	seen := map[string]int{}
	for _, on := range shelves {
		for name := range on.kinds {
			seen[name]++
		}
	}
	for _, kinds := range schemeKinds {
		for name := range kinds {
			seen[name]++
		}
	}
	for name, times := range seen {
		if times > 1 {
			t.Errorf("the kind %s is declared in %d files of the registry and only one of them is used", name, times)
		}
	}
	if len(seen) != len(producers) {
		t.Errorf("the files declare %d kinds and the registry holds %d", len(seen), len(producers))
	}

	// The canary: the count above has to see a name declared twice.
	twice := map[string]int{}
	// Literal maps, not the shelves themselves: a shelf map read here would
	// count as used, and the linter would stop seeing one left off the list
	// in registry.go.
	for _, kinds := range []map[string]generator{{FirstName: {}}, {FirstName: {}}} {
		for name := range kinds {
			twice[name]++
		}
	}
	if twice[FirstName] != 2 {
		t.Error("counting the files does not see a name declared in two of them, so the check above cannot fail")
	}
}

// Every shelf has a name of its own and at least one kind on it.
//
// An empty shelf would be a heading the window never draws, which is harmless
// today and a word somebody translates into every language for nothing. Two
// shelves with one name would put their kinds under one heading in an order
// nobody chose.
func TestEveryShelfIsNamedOnceAndHoldsAKind(t *testing.T) {
	named := map[string]bool{}
	for _, on := range shelves {
		if on.topic == "" {
			t.Error("a shelf has no name, so the window has nothing to word it by")
		}
		if named[on.topic] {
			t.Errorf("two shelves are named %s", on.topic)
		}
		named[on.topic] = true
		if len(on.kinds) == 0 {
			t.Errorf("the shelf %s holds no kind", on.topic)
		}
	}
}
