package inspect

// RefusalKind is why a request is not answered at all, as opposed to a value
// that is answered as invalid.
//
// Each surface words a kind for itself, the command line in English and the
// window through its catalogue, which is why the mode hands over a kind and
// what it needs to be said rather than a sentence (the reason quick.Refusal
// gives).
type RefusalKind int

const (
	// NotRefused is the zero value, so that a refusal nobody filled in cannot
	// be mistaken for a real one.
	NotRefused RefusalKind = iota
	// UnknownKind names a kind this build does not have. Allowed names the
	// kinds it can check.
	UnknownKind
	// KindWithoutScheme names a kind this build produces and cannot check,
	// such as a first name, which follows no rule a value could break. Allowed
	// names the kinds it can check.
	KindWithoutScheme
	// NoValues is a request with nothing to answer about: no arguments, or a
	// paste with nothing but empty lines.
	NoValues
	// TooMany is more values than MaxValues. Limit is that number.
	TooMany
	// TooLong is text past MaxBytes. Limit is that number.
	TooLong

	// kindsEnd is not a refusal. It stands after the last one so that Kinds
	// counts up to it rather than keeping a second list a new kind could be
	// left out of.
	kindsEnd
)

// Kinds is every refusal this mode can produce, so that each surface can be
// held to answering for all of them.
func Kinds() []RefusalKind {
	kinds := make([]RefusalKind, 0, int(kindsEnd-NotRefused-1))
	for kind := NotRefused + 1; kind < kindsEnd; kind++ {
		kinds = append(kinds, kind)
	}
	return kinds
}

// Refusal is why a request is not answered, with what a surface needs to say
// so in four parts.
type Refusal struct {
	// Kind is what was wrong.
	Kind RefusalKind
	// Value is the offending kind, for a refusal about one.
	Value string
	// Allowed is the kinds this build can check, for a refusal about a kind.
	Allowed []string
	// Limit is the number a request went past, for a refusal about size.
	Limit int
}

// Refused reports whether this is a refusal at all.
func (r Refusal) Refused() bool { return r.Kind != NotRefused }

// LimitInMiB is the limit in whole mebibytes, the unit every surface says a
// limit of text in. MaxBytes is a whole number of them, so nothing is lost.
// One method rather than a shift at each surface, so that the command line
// and the window cannot say two different numbers.
func (r Refusal) LimitInMiB() int { return r.Limit / mebibyte }

// mebibyte is the unit LimitInMiB counts in.
const mebibyte = 1 << 20
