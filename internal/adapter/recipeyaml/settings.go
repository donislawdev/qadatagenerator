package recipeyaml

import (
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Settings is what the generators of this build take beyond the keys every
// field has, such as the pattern of a SKU (DEC-363). The registry of
// generators answers it.
type Settings interface {
	// SettingsOf names the settings a generator takes, sorted, and none for a
	// generator this build does not have.
	SettingsOf(generator string) []string
	// FillerOf names the generator that fills a type written without one, such
	// as date for type: date, and whether there is one. It takes the settings
	// of such a field, because it is what draws them.
	FillerOf(kind string) (string, bool)
	// CheckSetting refuses a value of a setting the generator takes, with
	// what to write instead, and says nothing about a value it will use.
	CheckSetting(generator, name, value string) error
	// WholeNumber reports whether that setting takes a whole number, which
	// the recipe has to write as a number rather than as text (DEC-367).
	WholeNumber(generator, name string) bool
	// CheckTogether refuses settings that each pass CheckSetting and do not
	// fit each other, and names the one to change. It is asked only once every
	// setting of the field has passed.
	CheckTogether(generator string, given []recipe.Parameter) (string, error)
}

// ReadBy hands every generator setting of the recipe to the generator it was
// written for.
//
// A setting the generator takes is checked. A value it refuses becomes a
// problem on the line it was written on, so the recipe cannot be used and
// generate stops before the first row, and either way the setting stops being
// reported as unchecked, because something has now looked at it. A setting the
// generator does not take stays unchecked, and the note says which ones it
// does take, so a misspelling is one look away.
//
// # Why after reading rather than while reading
//
// Reading the file does not know which generators exist, and the registry
// that does lives beside the values rather than beside the YAML. So Decode
// carries every setting and notes it as unchecked, and this is the step where
// the generators of the build look at what they were given. A surface that
// forgot this step would leave every setting reported as unchecked, which is
// true, rather than approved without a look, which would not be.
func (r Result) ReadBy(settings Settings) Result {
	problems := slices.Clone(r.Problems)
	verdicts := map[string]string{}
	for _, entity := range r.Recipe.Entities {
		for _, field := range entity.Fields {
			under := "entities." + entity.Name + ".fields." + field.Name + "."
			problems = append(problems, r.readField(settings, field, under, verdicts)...)
		}
	}

	unchecked := make([]recipe.Unchecked, 0, len(r.Unchecked))
	for _, note := range r.Unchecked {
		reason, setting := verdicts[note.Where]
		switch {
		case !setting:
			unchecked = append(unchecked, note)
		case reason != "":
			note.Reason = shorten(reason)
			unchecked = append(unchecked, note)
		}
	}
	recipe.SortProblems(problems)
	r.Problems = problems
	r.Unchecked = unchecked
	r.Recipe.Unchecked = unchecked
	return r
}

// readField hands the settings of one field to its generator, notes in verdicts
// why each one stays unchecked, or that it does not, and answers with what was
// refused. under is the place of the field, which the name of a setting ends.
//
// The settings are asked about together only once each has passed alone, so a
// year written wrong is one problem and not two.
func (r Result) readField(settings Settings, field recipe.Field, under string, verdicts map[string]string) []recipe.Problem {
	generator := field.Generator
	if generator == "" && len(field.Values) == 0 {
		generator, _ = settings.FillerOf(field.Type)
	}
	var taken []string
	if generator != "" {
		taken = settings.SettingsOf(generator)
	}
	var problems []recipe.Problem
	for _, given := range field.Parameters {
		place := under + given.Name
		if !slices.Contains(taken, given.Name) {
			verdicts[shorten(place)] = notTaken(generator, taken)
			continue
		}
		verdicts[shorten(place)] = ""
		if quoted, ok := writtenAsText(settings, generator, given); ok {
			problems = append(problems, quoted.at(place, r.Lines[place]))
			continue
		}
		if err := settings.CheckSetting(generator, given.Name, given.Value); err != nil {
			problems = append(problems, r.refused(place, err))
		}
	}
	if len(problems) > 0 || len(taken) == 0 {
		return problems
	}
	if name, err := settings.CheckTogether(generator, field.Parameters); err != nil {
		problems = append(problems, r.refused(under+name, err))
	}
	return problems
}

// refused is what a generator refused, as a problem on the line of the setting.
func (r Result) refused(place string, err error) recipe.Problem {
	return recipe.Problem{
		Where: shorten(place),
		What:  shorten(err.Error()),
		Hint:  shorten(fault.InsteadOf(err)),
		Line:  r.Lines[place],
	}
}

// quotedNumber is a whole number a recipe wrote as text.
type quotedNumber struct{ name, value string }

// writtenAsText finds a whole number written in quotes, such as cost: "10".
//
// It is refused rather than read, because every other number of the format is
// refused that way (count: "10" says to write it without quotes), and a
// setting reading what the rest of the recipe refuses would make one format
// with two rules. Text that is not a number goes on to the generator, whose
// own refusal says what the setting takes.
func writtenAsText(settings Settings, generator string, given recipe.Parameter) (quotedNumber, bool) {
	if !given.Text || !settings.WholeNumber(generator, given.Name) {
		return quotedNumber{}, false
	}
	if _, err := strconv.Atoi(given.Value); err != nil {
		return quotedNumber{}, false
	}
	return quotedNumber{name: given.Name, value: given.Value}, true
}

// at is the problem on the line the number was written on.
func (q quotedNumber) at(place string, line int) recipe.Problem {
	return recipe.Problem{
		Where:   shorten(place),
		What:    shorten("the setting " + q.name + " is a number written as text"),
		Allowed: shorten("a whole number without quotes"),
		Hint:    shorten("write it without quotes, such as " + q.name + ": " + q.value),
		Line:    line,
	}
}

// notTaken says why a setting stays unchecked once the generator it was
// written for has been asked.
func notTaken(generator string, taken []string) string {
	misspelling := ". A misspelling of " + strings.Join(fieldKeys, ", ") + " also lands here"
	switch {
	case generator == "":
		return "a field without a generator takes no settings" + misspelling
	case len(taken) == 0:
		return generator + " takes no settings" + misspelling
	}
	return generator + " takes only " + strings.Join(taken, ", ") + misspelling
}
