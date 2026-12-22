package recipeyaml

import (
	"bytes"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/goccy/go-yaml"
	"github.com/goccy/go-yaml/token"

	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The hint below is the whole reason text is demanded rather than accepted in
// whatever shape YAML felt like reading it. Measured in a sister project:
// 010 becomes 8 because YAML reads it as octal, and 1.0 becomes a floating
// point number that comes back out as 1. Both change the value silently, and a
// seed or a version that changes silently is the worst possible place for it.
const quoteHint = "put the value in quotes, because YAML reads 010 as 8 and 1.0 as 1"

func (r *reader) key(where string, item yaml.MapItem) (string, bool) {
	key, ok := item.Key.(string)
	if !ok {
		r.report(where, fmt.Sprintf("the key %v is not text", item.Key), "", quoteHint)
		return "", false
	}
	return key, true
}

// text demands a YAML string. A number where text belongs is refused rather
// than converted, because the conversion is where the value changes.
func (r *reader) text(where string, node any) (string, bool) {
	switch value := node.(type) {
	case string:
		return value, true
	case nil:
		r.report(where, "the value is missing", "", "write the value or remove the line")
		return "", false
	case bool:
		r.report(where, "the value has to be text and YAML read it as true or false", "", quoteHint)
		return "", false
	case yaml.MapSlice, []any:
		r.report(where, "the value has to be a single piece of text", "", "")
		return "", false
	default:
		r.report(where, fmt.Sprintf("the value has to be text and YAML read %v as a number", value), "", quoteHint)
		return "", false
	}
}

// oneOf demands text from a closed list, and names the list when it is not.
func (r *reader) oneOf(where string, node any, allowed []string) string {
	value, ok := r.text(where, node)
	if !ok {
		return ""
	}
	for _, candidate := range allowed {
		if value == candidate {
			return value
		}
	}
	r.report(where, "this build does not know "+value, strings.Join(allowed, ", "), "")
	return ""
}

func (r *reader) mapping(where string, node any) (yaml.MapSlice, bool) {
	switch value := node.(type) {
	case yaml.MapSlice:
		return value, true
	case nil:
		r.report(where, "the section is empty", "", "fill it in or remove it")
		return nil, false
	default:
		r.report(where, "this has to be a section with keys under it", "", "")
		return nil, false
	}
}

func (r *reader) sequence(where string, node any) ([]any, bool) {
	switch value := node.(type) {
	case []any:
		return value, true
	case nil:
		r.report(where, "the list is empty", "", "fill it in or remove it")
		return nil, false
	default:
		r.report(where, "this has to be a list", "", "write each entry on its own line starting with a dash")
		return nil, false
	}
}

// count demands a whole number that is not negative. Zero is allowed on
// purpose: a recipe that asks for no rows of one entity is odd but legal, and
// refusing it would be this tool deciding what somebody meant to test.
// There is deliberately no upper limit here beyond what this build can hold.
// Whether a count can actually be produced is a question for the engine, which
// has its own exit code for a recipe that is valid and cannot be satisfied. A
// number chosen today would become a public contract without a measurement
// behind it.
func (r *reader) count(where string, node any) int {
	number, fault := wholeNumber(node)
	switch fault {
	case numberNotWhole:
		r.report(where, "the number of rows has to be a whole number", "", "write it without quotes, such as count: 100")
		return 0
	case numberOutOfRange:
		r.report(where, "the number of rows is larger than this build can hold", "a whole number this build can count to",
			"write a number of rows that a machine could produce")
		return 0
	case numberOK:
	}
	if number < 0 {
		r.report(where, "the number of rows is below zero", "zero or more", "")
		return 0
	}
	return number
}

// maxLength demands a whole number above zero.
//
// Zero is refused here although a count of zero is accepted a few lines up,
// and the difference is not an inconsistency. No rows of an entity is a
// smaller dataset. A maximum length of nothing is a field no value can ever
// satisfy, so every row would fail a limit the recipe set on itself.
func (r *reader) maxLength(where string, node any) (int, bool) {
	number, fault := wholeNumber(node)
	switch fault {
	case numberNotWhole:
		r.report(where, "the maximum length has to be a whole number", "",
			"write it without quotes, such as max_length: 30")
		return 0, false
	case numberOutOfRange:
		r.report(where, "the maximum length is larger than this build can hold",
			"a whole number this build can count to", "write a limit a value could actually reach")
		return 0, false
	case numberOK:
	}
	if number <= 0 {
		r.report(where, "the maximum length is not above zero", "one or more",
			"remove the limit instead, because no value can be shorter than nothing")
		return 0, false
	}
	// A limit is not only described, it is built: damage that goes past a limit
	// puts that many characters in a cell. The reasoning behind the number is
	// with the constant.
	if number > MaxDeclarableLength {
		r.report(where, "the maximum length is larger than this build will build a value to reach",
			"a whole number up to "+strconv.Itoa(MaxDeclarableLength),
			"a column this wide is more than a test dataset can carry, so write the limit the "+
				"system under test actually declares")
		return 0, false
	}
	return number, true
}

// largestExactPointed is where a number written with a decimal point stops
// arriving as exactly what was typed.
//
// YAML hands such a number over as a float, and a float holds fifteen
// significant digits for certain. A bound below ten to the thirteenth with two
// places has at most fifteen, so its shortest text is the text that was
// written. Past it the shortest text may be a neighbour of what was written,
// and the range would quietly be a different one.
const largestExactPointed = 1e13

// bound reads one end of the range a number is drawn from, as the decimal text
// of the number written, and returns nothing after reporting why when it cannot.
//
// It asks only whether this is a number. Whether the number suits the field,
// which depends on its type and on its maximum length, is a question for
// whoever makes the value, and the plan asks it there.
func (r *reader) bound(where string, node any) string {
	const quoted = "write it in plain digits without quotes, such as max_value: 100"
	switch value := node.(type) {
	case int:
		return strconv.Itoa(value)
	case int64:
		return strconv.FormatInt(value, 10)
	case uint64:
		return strconv.FormatUint(value, 10)
	case float64:
		if math.IsNaN(value) || math.IsInf(value, 0) {
			r.report(where, fmt.Sprintf("the bound has to be a number and YAML read %v", value),
				"a number such as 1 or 99.99", quoted)
			return ""
		}
		if math.Abs(value) >= largestExactPointed {
			r.report(where, "a number this large is read exactly only when it is written without a decimal point",
				"a whole number, or a number with a point below 10000000000000",
				"write it as a whole number, or write a smaller bound")
			return ""
		}
		return strconv.FormatFloat(value, 'f', -1, 64)
	case string:
		r.report(where, "the bound has to be a number and the recipe gives the text "+strconv.Quote(value),
			"a number such as 1 or 99.99", quoted)
		return ""
	case nil:
		r.report(where, "the value is missing", "a number such as 1 or 99.99", "write the number or remove the line")
		return ""
	default:
		r.report(where, "the bound has to be a single number", "a number such as 1 or 99.99", quoted)
		return ""
	}
}

func (r *reader) flag(where string, node any) bool {
	value, ok := node.(bool)
	if !ok {
		r.report(where, "this has to be true or false", "true, false", "write it without quotes")
		return false
	}
	return value
}

// share reads a percentage written the way the format documents it, as 15%.
// A bare number is refused, because 15 and 15% differ by a factor of a hundred
// and nothing downstream could tell which one was meant.
func (r *reader) share(where string, node any) (float64, bool) {
	value, ok := r.text(where, node)
	if !ok {
		return 0, false
	}
	if !strings.HasSuffix(value, "%") {
		r.report(where, "the share has to end with a percent sign", "a share such as 15%", "")
		return 0, false
	}
	share, err := strconv.ParseFloat(strings.TrimSuffix(value, "%"), 64)
	if err != nil {
		r.report(where, "the share is not a number", "a share such as 15%", "")
		return 0, false
	}
	// Not a number and infinity are refused before the range is compared, and
	// the order is the whole point. Every comparison against NaN is false, so
	// the range test below passes it, and so does the rule a few files away
	// that refuses a field both required and sometimes empty. One value would
	// therefore switch off a check written to catch it, which is worse than
	// being accepted: the recipe reads as though it had been examined.
	if math.IsNaN(share) || math.IsInf(share, 0) {
		r.report(where, "the share is not a number that can be counted with", "a share such as 15%",
			"write a plain number between 0 and 100 followed by a percent sign")
		return 0, false
	}
	if share < 0 || share > 100 {
		r.report(where, "the share is outside nought to a hundred percent", "a share such as 15%", "")
		return 0, false
	}
	return share, true
}

func (r *reader) list(where string, node any) []string {
	entries, ok := r.sequence(where, node)
	if !ok {
		return nil
	}
	values := make([]string, 0, len(entries))
	for index, entry := range entries {
		value, ok := r.text(fmt.Sprintf("%s[%d]", where, index), entry)
		if ok {
			values = append(values, value)
		}
	}
	return values
}

// valueList reads the list a field draws from.
//
// An empty entry and an entry written twice are refused rather than kept
// (DEC-266). A blank in the list would be a blank row that required and unique
// know nothing about, while the share under empty already says how many rows
// are blank. An entry written twice has no meaning this build gives it, and
// refusing it now leaves room to give it one later, where accepting it would
// freeze whatever it happened to do.
//
// The answer is never nil once the key is there, even when nothing in it could
// be read, so that the field is not also told it names no source. That one is
// already reported here, entry by entry.
func (r *reader) valueList(where string, node any) []string {
	values := []string{}
	entries, ok := r.sequence(where, node)
	if !ok {
		return values
	}
	if len(entries) == 0 {
		r.report(where, "the list of values is empty", "at least one value",
			"write the values the field draws from, or remove values")
		return values
	}
	seen := make(map[string]bool, len(entries))
	for index, entry := range entries {
		at := fmt.Sprintf("%s[%d]", where, index)
		value, ok := r.text(at, entry)
		switch {
		case !ok:
		case value == "":
			r.report(at, "the entry is empty", "a value of at least one character",
				"remove it, and give the field a share under empty if some rows should be blank")
		case seen[value]:
			r.report(at, "the list names "+strconv.Quote(value)+" twice", "each value once",
				"remove the second one")
		default:
			seen[value] = true
			values = append(values, value)
		}
	}
	return values
}

// listOrOne accepts both a list and a single value, because a rule tying one
// field to one other field reads better as postal_code matches: city than as a
// list of one.
func (r *reader) listOrOne(where string, node any) []string {
	if _, isList := node.([]any); isList {
		return r.list(where, node)
	}
	if value, ok := r.text(where, node); ok {
		return []string{value}
	}
	return nil
}

// numberFault says why a number could not be used.
//
// It is three states rather than a boolean so that a value too large to hold
// is not reported as though it were not a number. The two need different words:
// one is a mistake in what was written, the other is a limit of this build.
type numberFault int

const (
	numberOK numberFault = iota
	// numberNotWhole means the value is not a whole number at all.
	numberNotWhole
	// numberOutOfRange means it is one this build cannot hold.
	numberOutOfRange
)

// exactWhole is the largest magnitude at which a float64 still represents every
// whole number.
//
// Above it the gaps between representable values exceed one, so the number that
// arrives is not the number somebody typed, and accepting it would mean
// generating a different count than the page asks for.
const exactWhole = 1 << 53

// wholeNumber accepts the shapes a YAML integer arrives in.
//
// Every conversion to int is guarded, and that is not defensive habit. Go
// leaves the result undefined when the source does not fit, so the unguarded
// form turned a number above the range into a negative one, which was then
// reported as a count below zero: a message about something the user never
// wrote.
func wholeNumber(node any) (int, numberFault) {
	switch value := node.(type) {
	case int:
		return value, numberOK
	case int64:
		if value > math.MaxInt || value < math.MinInt {
			return 0, numberOutOfRange
		}
		return int(value), numberOK
	case uint64:
		if value > uint64(math.MaxInt) {
			return 0, numberOutOfRange
		}
		return int(value), numberOK
	case float64:
		// A number written with a decimal point is not a count. Saying so
		// beats rounding it and generating a different number of rows.
		if math.IsNaN(value) || math.IsInf(value, 0) || value != math.Trunc(value) {
			return 0, numberNotWhole
		}
		// Both bounds are compared as floats, because converting first is the
		// undefined step this guard exists to avoid.
		if value > exactWhole || value < -exactWhole {
			return 0, numberOutOfRange
		}
		if value > float64(math.MaxInt) || value < float64(math.MinInt) {
			return 0, numberOutOfRange
		}
		return int(value), numberOK
	default:
		return 0, numberNotWhole
	}
}

// parseSpan reads how many children one parent has, written as 0-5.
func parseSpan(text string) (int, int, bool) {
	low, high, found := strings.Cut(text, "-")
	if !found {
		return 0, 0, false
	}
	first, err := strconv.Atoi(strings.TrimSpace(low))
	if err != nil {
		return 0, 0, false
	}
	second, err := strconv.Atoi(strings.TrimSpace(high))
	if err != nil {
		return 0, 0, false
	}
	return first, second, true
}

var reference = regexp.MustCompile(`\$\{([^}]*)\}`)

// referencesIn pulls the names an expression mentions.
func referencesIn(expression string) []string {
	var names []string
	for _, match := range reference.FindAllStringSubmatch(expression, -1) {
		name := strings.TrimSpace(match[1])
		if name != "" {
			names = append(names, name)
		}
	}
	return names
}

// firstLine keeps a parser message to one line. The library prints the
// offending source underneath, which is useful in a terminal and unreadable
// inside a four part failure.
func firstLine(text string) string {
	line, _, _ := strings.Cut(text, "\n")
	return strings.TrimSpace(line)
}

// refusedBeforeParsing runs the checks that have to answer before the parser
// is handed anything, and reports whether one of them refused.
//
// All of them guard the same thing for the same reason: the cost they exist to
// avoid belongs to the parser, and there is no undoing it once it has begun.
// They are kept together so that the next one lands beside them rather than
// somewhere a reader has to go looking.
//
// # The rule this block has to keep
//
// Everything here reads bytes and nothing here parses. A third check used to
// live below that counted the documents in the file by running the parser over
// all of it, which spent exactly the cost the other two exist to refuse. It now
// reads the syntax tree that Decode builds once. Anything added here has to
// answer from the bytes alone, or it belongs on the other side of the parse.
func refusedBeforeParsing(r *reader, data []byte) bool {
	if problem, refused := unreadable(data); refused {
		r.report(problem.Where, problem.What, problem.Allowed, problem.Hint)
		return true
	}
	return refusedForNesting(r, data)
}

// Unreadable says why these bytes cannot be a recipe whatever they say: they
// are larger than this build reads, or they are not UTF-8 text. It answers from
// the bytes alone and in the words Decode uses for the same refusal.
//
// # Why it is exported
//
// The window opens a recipe file into a field a person edits, and that field
// holds text. A file refused here cannot be put there faithfully: bytes that are
// not UTF-8 would come back changed the moment the field is saved, and a file
// past the size limit is one this build would refuse to run anyway. So the
// window declines to open such a file and says why with this answer, rather than
// with a second copy of the rule that a later change would leave behind.
//
// A leading byte order mark is skipped first, as Decode skips it.
func Unreadable(data []byte) (recipe.Problem, bool) {
	return unreadable(stripBOM(data))
}

// unreadable is Unreadable for bytes whose mark is already gone, which is how
// Decode holds them by the time it asks.
func unreadable(data []byte) (recipe.Problem, bool) {
	// The size is not quoted back, and that is deliberate rather than terse.
	// Knowing it would mean holding the whole file, which is the cost this
	// limit exists to refuse, so whoever reads the file stops one byte past
	// the limit and this can only say which side of it the recipe fell on.
	if len(data) > MaxSize {
		return recipe.Problem{
			What:    fmt.Sprintf("the recipe is larger than the %d kB this build reads at most", MaxSize/1024),
			Allowed: fmt.Sprintf("a recipe up to %d kB", MaxSize/1024),
			Hint:    "split it into several recipes, or check that the file is a recipe and not something else",
		}, true
	}

	// The encoding is answered before the shape, because a file in the wrong
	// one produces a complaint about its shape that names the wrong culprit.
	if encoding, wrong := notUTF8(data); wrong {
		return recipe.Problem{
			What:    "the recipe is saved as " + encoding + " and this build reads UTF-8",
			Allowed: "UTF-8, with or without a byte order mark",
			Hint:    "save the file again as UTF-8. In the Notepad save dialog that is the entry named UTF-8, not the ones named Unicode",
		}, true
	}

	// A single byte encoding announces nothing, so it is caught by the bytes
	// failing to be UTF-8 rather than by a mark.
	//
	// # Why this is not the same check as the one above
	//
	// The marks above are a declaration. This is a measurement, and it is the
	// one that catches the encoding the people this tool is for are most likely
	// to produce: on a Polish Windows the ANSI entry of a save dialog means
	// Windows-1250, and older editors and spreadsheet exports still default to
	// it. Nothing in such a file says so.
	//
	// Measured 2026-08-03, before this: a recipe written in Windows-1250 was
	// accepted as usable, and the entity named zażółć reached the model as
	// za followed by four replacement characters. The report said the recipe
	// could be used, so nobody was told, and the damaged name is what a
	// generated column would have been headed with.
	//
	// YAML itself requires UTF-8, UTF-16 or UTF-32, so refusing anything else
	// follows the format rather than adding a rule of ours.
	if !utf8.Valid(data) {
		return recipe.Problem{
			What:    "the recipe is not valid UTF-8, so it was saved in some other encoding",
			Allowed: "UTF-8, with or without a byte order mark",
			Hint:    "save the file again as UTF-8. A Polish Windows writes Windows-1250 when the save dialog says ANSI",
		}, true
	}
	return recipe.Problem{}, false
}

// refusedForNesting answers the spellings of one bomb, and reports whether one
// of them refused.
//
// It is part of the block above rather than a check of its own: it reads bytes,
// it parses nothing, and the cost it refuses belongs to the parser. It sits in
// a function of its own because the block grew past the length this project
// holds a function to on the day a third spelling was counted, and a limit bent
// to fit the code it measures is not a limit.
func refusedForNesting(r *reader, data []byte) bool {
	// One pass over bytes already in hand, comparing four characters, which is
	// free next to what it refuses.
	if depth := deepestNesting(data); depth > MaxNestingDepth {
		reportNesting(r, depth)
		return true
	}

	// The same question asked of the spelling that needs no bracket, in a
	// second pass for the same reason the first one is free: both are linear
	// over bytes already in hand, and the gigabytes they refuse are not.
	if depth := deepestBlockSequence(data); depth > MaxNestingDepth {
		r.report("", fmt.Sprintf("the recipe opens %d lists with dashes along one line and this build reads at most %d", depth, MaxNestingDepth),
			fmt.Sprintf("up to %d dashes opening a list along one line", MaxNestingDepth),
			"nothing written by hand nests anywhere near this deep, so check that the file is a recipe and not something else")
		return true
	}

	return false
}

// reportNesting is the one sentence for a recipe that nests too deep, however
// the depth was counted.
func reportNesting(r *reader, depth int) {
	r.report("", fmt.Sprintf("the recipe nests brackets %d deep and this build reads at most %d", depth, MaxNestingDepth),
		fmt.Sprintf("nesting up to %d deep, counting square brackets and braces together", MaxNestingDepth),
		"nothing written by hand nests anywhere near this deep, so check that the file is a recipe and not something else")
}

// refusedForFlowNesting refuses a document whose brackets and braces nest
// deeper than the limit, as the parser will read them.
func refusedForFlowNesting(r *reader, tokens token.Tokens) bool {
	if depth := deepestFlow(tokens); depth > MaxNestingDepth {
		reportNesting(r, depth)
		return true
	}
	return false
}

// deepestFlow returns the deepest the flow collections of a document nest,
// counted from its tokens.
//
// # Why the tokens and not the bytes
//
// The tokens are what the parser builds the tree from, so the depth counted
// here is the depth it would build: a bracket inside quotes or after a comment
// mark is part of a string token and moves nothing. Counting bytes had to guess
// that and guessed wrong in one direction (deepestNesting above). Teaching the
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
func deepestFlow(tokens token.Tokens) int {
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

// mark is the byte order mark Notepad writes at the head of a file by default.
var mark = []byte{0xEF, 0xBB, 0xBF}

// The byte order marks of the encodings this build does not read.
//
// # Why these are named rather than left to the parser
//
// The same reason stripBOM exists, met on the other half of the same dialog.
// Notepad offers UTF-8, UTF-16 LE under the name Unicode, and UTF-16 BE. A
// recipe saved as either of the last two reaches the parser as text with a nul
// byte between every letter, and the complaint that comes back is that the
// recipe has to be a mapping of keys, followed by advice to add a version line
// which is already the first line of the file.
//
// Measured on 2026-08-03, before this: a UTF-16 file beginning with version:
// was refused with exactly that message. The reader is told to fix something
// that is not wrong, and nothing anywhere names the encoding.
//
// Refused rather than transcoded, on purpose. A recipe is untrusted input and
// converting encodings is a new surface for no gain: naming the cause removes
// the whole of the reader's loss, and the fix is one entry of the dialog they
// already used.
var (
	mark16LE = []byte{0xFF, 0xFE}
	mark16BE = []byte{0xFE, 0xFF}
	mark32LE = []byte{0xFF, 0xFE, 0x00, 0x00}
	mark32BE = []byte{0x00, 0x00, 0xFE, 0xFF}
)

// notUTF8 names the encoding when a file announces one this build cannot read.
//
// The four byte marks are tested first, because UTF-32 LE begins with the two
// bytes of UTF-16 LE and would otherwise be named as the wrong one.
func notUTF8(data []byte) (string, bool) {
	switch {
	case bytes.HasPrefix(data, mark32LE):
		return "UTF-32 little endian", true
	case bytes.HasPrefix(data, mark32BE):
		return "UTF-32 big endian", true
	case bytes.HasPrefix(data, mark16LE):
		return "UTF-16 little endian", true
	case bytes.HasPrefix(data, mark16BE):
		return "UTF-16 big endian", true
	}
	return "", false
}

// stripBOM removes a leading byte order mark.
//
// # Why this is ordinary rather than exotic
//
// Notepad on Windows writes one by default, and the people this tool is for
// are testers on Windows. A recipe arriving with one is a recipe somebody
// wrote normally.
//
// Measured before this existed: the mark became part of the first key, so the
// version was read as an unknown field and the recipe was refused for not
// declaring a schema version. The hint told the reader to add a line that was
// already the first line of their file, and the second message, which named
// the real culprit, was unreadable because the mark does not render.
//
// Only a leading mark and only one. Further into the file it is ordinary text
// that a comment or a value has every right to carry.
func stripBOM(data []byte) []byte {
	return bytes.TrimPrefix(data, mark)
}

// deepestNesting returns the deepest run of unclosed flow brackets, counting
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
// MiB taken by the parser. The limit is now held by deepestFlow, on the tokens
// the parser is about to read. This pass stays because it refuses the plain
// spelling without allocating anything, which the tokens cannot.
func deepestNesting(data []byte) int {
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

// deepestBlockSequence returns the deepest a single line nests sequences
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
func deepestBlockSequence(data []byte) int {
	deepest, run, at := 0, 0, 0
	for at < len(data) {
		if data[at] == '-' && at+1 < len(data) && blank(data[at+1]) {
			run++
			if run > deepest {
				deepest = run
			}
			for at++; at < len(data) && blank(data[at]); at++ {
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

// shorten trims one part of a message to something a report can carry.
//
// The rule and the reasoning moved to the fault package on 2026-08-11, when a
// second reader of untrusted input turned out to need the same bound and a copy
// beside each user would have been the guard somebody does not write. This name
// stays because every problem in this package is recorded through it, which is
// the one place that bounds all of them at once.
func shorten(text string) string { return fault.Shorten(text) }
