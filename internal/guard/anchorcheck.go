package guard

import (
	"regexp"
	"strings"
)

// CountByAnchor counts the register by state.
//
// It takes the register rather than reading the package variable so that a test
// can hand it one that breaks a rule and check that the answer changes.
func CountByAnchor(anchors []Anchor) map[AnchorState]int {
	counts := make(map[AnchorState]int)
	for _, anchor := range anchors {
		counts[anchor.State]++
	}
	return counts
}

// ProvidersWithoutAnchor returns the provider identifiers that no entry covers.
//
// This is the direction that matters most. A provider nobody anchored is a set
// of rules resting on one reading, which is the failure this register exists to
// make visible.
func ProvidersWithoutAnchor(ids []string, anchors []Anchor) []string {
	covered := make(map[string]bool, len(anchors))
	for _, anchor := range anchors {
		covered[anchor.Provider] = true
	}

	var missing []string
	for _, id := range ids {
		if !covered[id] {
			missing = append(missing, id)
		}
	}
	return missing
}

// AnchorsNamingNoProvider returns the entries pointing at a provider that is not
// in the tree.
//
// A register naming something that is gone promises coverage nothing keeps, and
// a rename is the quietest way to get there.
func AnchorsNamingNoProvider(ids []string, anchors []Anchor) []string {
	exists := make(map[string]bool, len(ids))
	for _, id := range ids {
		exists[id] = true
	}

	var dangling []string
	for _, anchor := range anchors {
		if !exists[anchor.Provider] {
			dangling = append(dangling, anchor.Provider+": "+anchor.Rule)
		}
	}
	return dangling
}

// IncompleteAnchors returns the entries whose detail does not carry what their
// state promises.
//
// An entry saying a rule was measured, without saying what was measured or when,
// asks to be believed rather than repeated. That is the shape this register was
// built to refuse, so it is checked rather than trusted.
func IncompleteAnchors(anchors []Anchor) []string {
	var faults []string
	for _, anchor := range anchors {
		if anchor.Rule == "" || anchor.Provider == "" || anchor.Source == "" || anchor.Detail == "" {
			faults = append(faults, anchor.Provider+": an entry left a field empty")
			continue
		}
		if anchor.State == ByMeasurement && !detailIsRepeatable(anchor.Detail) {
			faults = append(faults, anchor.Provider+": "+anchor.Rule+
				" was measured and the detail does not say how many values or when")
		}
		if anchor.State == ByConstruction && !sourceSaysWhatItDoesNotAnswer(anchor.Source) {
			faults = append(faults, anchor.Provider+": "+anchor.Rule+
				" is called ours by construction and the source field does not say what was consulted and left unanswered")
		}
	}
	return faults
}

// unanswered are the ways of writing that a source was asked and did not
// answer.
//
// # This check is weak on purpose and saying so is part of it
//
// It cannot judge whether a sentence is true, only whether one was written. A
// rule taken from a source and mislabelled as ours would pass it by adding a
// denial that is simply false. What it does stop is the cheaper failure, which
// is the one that actually happens: reaching for this state because nothing was
// found yet, and leaving the field saying nothing at all. That belongs in
// Unanchored, which carries a ratchet precisely so it cannot be settled for.
var unanswered = []string{
	"does not", "do not", "did not", "no document", "no source", "is not one", "nothing",
}

// sourceSaysWhatItDoesNotAnswer reports whether the source field of a rule made
// here names something that was consulted and states that it left the question
// open.
func sourceSaysWhatItDoesNotAnswer(source string) bool {
	lowered := strings.ToLower(source)
	for _, phrase := range unanswered {
		if strings.Contains(lowered, phrase) {
			return true
		}
	}
	return false
}

// measuredOn matches the date a measurement was taken.
//
// The shape is fixed rather than lenient on purpose. A date somebody has to
// interpret is a date two sessions will read two ways.
var measuredOn = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}\b`)

// countedValues matches a number that is not part of the date.
//
// Checking for any run of digits would be satisfied by the date alone, which
// would make half of detailIsRepeatable dead while looking like it worked.
var countedValues = regexp.MustCompile(`\b\d+\b`)

// detailIsRepeatable says whether a measurement detail carries both a count of
// values and the date it was taken, which is the least somebody needs to run it
// again rather than believe it.
func detailIsRepeatable(detail string) bool {
	date := measuredOn.FindString(detail)
	if date == "" {
		return false
	}
	for _, number := range countedValues.FindAllString(detail, -1) {
		if !strings.Contains(date, number) {
			return true
		}
	}
	return false
}
