// Package yamlbounds measures YAML text before the parser is handed it.
//
// # Why a package of its own
//
// The parser of YAML this build uses takes gigabytes for a small file written
// to make it do so, and there is no taking them back once it has begun. Two
// readers here are given files written by somebody else, a recipe and the
// description of an API, and both have to ask the same questions first. A copy
// in each would be the guard somebody forgets to change.
//
// Every function answers with a number and refuses nothing. How much is too
// much differs between the two files, and so do the words that say so.
package yamlbounds

import "github.com/goccy/go-yaml/token"

// Flow returns the deepest the flow collections of a document nest,
// counted from its tokens.
//
// # Why the tokens and not the bytes
//
// The tokens are what the parser builds the tree from, so the depth counted
// here is the depth it would build: a bracket inside quotes or after a comment
// mark is part of a string token and moves nothing. Counting bytes had to guess
// that and guessed wrong in one direction (Brackets below). Teaching the
// byte scan about quoting would have been a second reader of YAML to keep in
// step with the first, and the first was already running.
//
// # What it costs
//
// Nothing that was not paid before, because the parser tokenized the bytes
// itself and now takes these tokens instead. Measured on 2026-10-26 on the
// shape from the outside review, allocations, median of five after one
// discarded: 2048 levels 2.2 MiB, 4096 levels 4.3 MiB, 8192 levels 8.9 MiB in
// about 8 ms, growing in step with the input, while parsing 4096 levels took
// 59.1 MiB and the review measured 445 MiB at 8192.
func Flow(tokens token.Tokens) int {
	depth, deepest := 0, 0
	for _, each := range tokens {
		switch each.Type {
		case token.SequenceStartType, token.MappingStartType:
			depth++
			if depth > deepest {
				deepest = depth
			}
		case token.SequenceEndType, token.MappingEndType:
			if depth > 0 {
				depth--
			}
		}
	}
	return deepest
}

// Brackets returns the deepest run of unclosed flow brackets, counting
// square brackets and braces together.
//
// It reads bytes rather than a parsed document, and that is the whole point:
// the cost being guarded against belongs to the parser, so the answer has to
// arrive before the parser does. One pass, four characters compared, no
// allocation.
//
// # Why both kinds, and why one counter
//
// This counted square brackets alone until 2026-08-03. The note beside the
// limit cleared braces on the strength of a single measurement at sixteen
// kilobytes, which is six percent of the largest recipe this build accepts, and
// a conclusion drawn at six percent of a range does not hold across it.
// Measured on the same shape written with braces:
//
//	4 000 levels    20 kB    27 MB
//	8 000 levels    40 kB   194 MB
//	16 000 levels   80 kB   597 MB
//
// The growth is faster than linear, so the size limit alone leaves the same
// machine killed by the operating system that the square bracket limit exists
// to prevent. It is the same failure through the other spelling of the same
// idea.
//
// One counter rather than two, because the two nest inside each other. Separate
// counters would each stay under the limit while the document reached twice it,
// which is the arithmetic a hostile recipe is written to find.
//
// A bracket inside a quoted string counts towards the depth as well, which
// errs in the safe direction for an opening one: the scan can refuse a recipe
// nobody would write.
//
// # 🔴 What this scan is NOT, since 2026-10-26
//
// It is a cheap first pass, not the limit. A sentence stood here until that day
// saying the scan "can never accept one that is a bomb", and it was false: a
// CLOSING bracket inside quotes lowers the count as well, so a recipe of the
// shape x: ["]", ["]", ... nests as deep as it likes and reads as one level.
// An outside review measured 8192 levels in 57 350 bytes passing it, and 445
// MiB taken by the parser. The limit is now held by Flow, on the tokens
// the parser is about to read. This pass stays because it refuses the plain
// spelling without allocating anything, which the tokens cannot.
func Brackets(data []byte) int {
	depth, deepest := 0, 0
	for _, symbol := range data {
		switch symbol {
		case '[', '{':
			depth++
			if depth > deepest {
				deepest = depth
			}
		case ']', '}':
			if depth > 0 {
				depth--
			}
		}
	}
	return deepest
}

// Dashes returns the deepest a single line nests sequences
// written with dashes rather than brackets.
//
// # Why this is not the function above with more characters in its switch
//
// The bracketed shapes announce where they close, so one counter walks the
// whole file. A dash closes nothing: what ends it is the end of the line, and
// depth carried on beyond that is bought with indentation, which the note at
// the limit shows costs the square of the depth and is therefore capped by the
// size limit at around seven hundred. So the two are counted differently
// because they are shaped differently, and the count that matters here resets
// at every newline.
//
// # What counts as one level
//
// A dash followed by one or more blanks, because that is what the format calls
// an entry and because a dash with two spaces after it was measured nesting
// exactly as deep and costing exactly as much. Counting a two byte token would
// have refused the cheapest spelling and waved the next one through.
//
// A run inside a quoted string counts as well, on the same terms the bracket
// scan is written on and erring the same safe way. Sixty four dashes in a row
// inside a value is not a recipe anybody has written, and reading quotes here
// would mean keeping a second parser correct.
func Dashes(data []byte) int {
	deepest, run, at := 0, 0, 0
	for at < len(data) {
		if data[at] == '-' && at+1 < len(data) && blank(data[at+1]) {
			run++
			if run > deepest {
				deepest = run
			}
			at++
			for at < len(data) && blank(data[at]) {
				at++
			}
			continue
		}
		// Anything else ends the run, and the end of a line is one of those
		// things rather than a case of its own. A newline is not a blank, so
		// it arrives here, which is the whole of how the count stays inside a
		// line. Written as its own branch it would have done exactly what this
		// one does, and a condition nobody can break is a condition nobody can
		// test.
		run, at = 0, at+1
	}
	return deepest
}

// blank reports whether a byte is what YAML puts between one token and the
// next. A newline is deliberately not one of them.
func blank(symbol byte) bool { return symbol == ' ' || symbol == '\t' }

// Marks counts the characters YAML gives a meaning to, line ends included.
//
// # Why this and not only the size of the file
//
// What the parser takes grows with the pieces it cuts the text into and not
// with the bytes. Measured on 2026-12-25 on 4 MB of text, one run each: one
// long string took 60 MB and "a list of empty strings" 1004 MB. A description
// of an API is mostly sentences, so a limit on bytes tight enough for the
// second would refuse the first. This counts from above: a comma inside a
// sentence is counted although it cuts nothing.
func Marks(data []byte) int {
	count := 0
	for _, symbol := range data {
		if marked[symbol] {
			count++
		}
	}
	return count
}

// marked is every character that can begin or end a piece of YAML.
var marked = func() (set [256]bool) {
	for _, symbol := range []byte("\n,:[]{}\"'#&*!|>%@`?-") {
		set[symbol] = true
	}
	return set
}()

// Widest returns the most keys one mapping written on lines of its own has.
//
// # Why a mapping has a width worth asking about
//
// The parser puts the keys of such a mapping together one at a time, and the
// work of each grows with the ones already there. Measured on 2026-12-25, one
// mapping and one run each: 500 kB of short keys 2.8 s, 1 MB 10 s, 2 MB 38 s.
// The same keys in mappings of 2000 took 0.2 s, 0.4 s and 0.8 s. A mapping
// written in braces grows in step with its size, so it is not counted.
//
// The keys are told apart by the column they begin in. A key or a dash further
// to the left ends every mapping to its right, which is how the parser reads
// them. Without the dash a list of ten thousand short mappings would read as
// one of ten thousand keys.
func Widest(tokens token.Tokens) int {
	var open mappings
	widest, braces := 0, 0
	for _, each := range tokens {
		switch each.Type {
		case token.MappingStartType, token.SequenceStartType:
			braces++
		case token.MappingEndType, token.SequenceEndType:
			braces--
		case token.SequenceEntryType:
			if braces == 0 && each.Position != nil {
				open.endRightOf(each.Position.Column)
			}
		case token.MappingValueType:
			if braces == 0 && each.Prev != nil && each.Prev.Position != nil {
				widest = max(widest, open.key(each.Prev.Position.Column))
			}
		}
	}
	return widest
}

// mappings are the ones not ended yet, the outermost first: the column the keys
// of each begin in, and how many it has so far.
type mappings []struct{ column, keys int }

// endRightOf ends every mapping whose keys begin to the right of a column.
func (open *mappings) endRightOf(column int) {
	for len(*open) > 0 && (*open)[len(*open)-1].column > column {
		*open = (*open)[:len(*open)-1]
	}
}

// key counts a key that begins in a column, and answers how many its mapping has
// with it.
func (open *mappings) key(column int) int {
	open.endRightOf(column)
	if len(*open) == 0 || (*open)[len(*open)-1].column < column {
		*open = append(*open, struct{ column, keys int }{column: column})
	}
	last := &(*open)[len(*open)-1]
	last.keys++
	return last.keys
}
