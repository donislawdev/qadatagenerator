package values

import (
	"sync"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
)

// What one source works out once and remembers for as long as it lives: the
// entries of a word list that fit a limit on length, and what the settings of a
// date ask for.
//
// A file of its own because it is the one place in this package that shares
// something mutable, and the guard on concurrency names files rather than
// lines. Everything here is that and nothing else.

// entriesWithin is the entries of a word list within the declared maximum
// length, worked out the first time a run asks and remembered after that.
//
// # Why remembered, and why only for one source
//
// Until 2026-10-28 every value of a field with a limit measured the whole list
// again, which for the Polish surnames is about four thousand entries a value
// (found by an outside review on 2026-10-22). The draw and the domain of a
// unique column both read through this, so the two cannot be handed different
// lists.
//
// The key is the list, the limit and the unit. The locale is not in it because
// one source has one locale. Nothing is remembered beyond the source, which
// lives for one run, one preview or one call of the quick verb, so a limit the
// window was given once does not stay in memory after it.
func (s Source) entriesWithin(found listing, req generate.Request) []string {
	if !req.HasMaxLength {
		return found.entries
	}
	return s.fitted.of(fitKey{list: found.key, limit: req.MaxLength, unit: req.Unit},
		func() []string { return fitting(found.entries, req) })
}

// fitKey names one list under one limit.
type fitKey struct {
	list  string
	limit int
	unit  string
}

// remembered keeps the answers already worked out, by what was asked.
//
// A lock rather than a promise that a source is only ever used by one
// goroutine. Today it is, and a promise like that is broken by the first
// screen that shares one without anybody reading this.
type remembered[Asked comparable, Answer any] struct {
	mu   sync.Mutex
	kept map[Asked]Answer
}

// of answers what is remembered for a question, working it out the first time.
// A source made without a memory works it out each time.
func (r *remembered[Asked, Answer]) of(asked Asked, work func() Answer) Answer {
	if r == nil {
		return work()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if kept, known := r.kept[asked]; known {
		return kept
	}
	if r.kept == nil {
		r.kept = map[Asked]Answer{}
	}
	kept := work()
	r.kept[asked] = kept
	return kept
}
