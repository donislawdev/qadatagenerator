package recipeyaml

import (
	"slices"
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
	// CheckSetting refuses a value of a setting the generator takes, with
	// what to write instead, and says nothing about a value it will use.
	CheckSetting(generator, name, value string) error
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
			var taken []string
			if field.Generator != "" {
				taken = settings.SettingsOf(field.Generator)
			}
			for _, given := range field.Parameters {
				place := "entities." + entity.Name + ".fields." + field.Name + "." + given.Name
				if !slices.Contains(taken, given.Name) {
					verdicts[shorten(place)] = notTaken(field.Generator, taken)
					continue
				}
				verdicts[shorten(place)] = ""
				if err := settings.CheckSetting(field.Generator, given.Name, given.Value); err != nil {
					problems = append(problems, recipe.Problem{
						Where: shorten(place),
						What:  shorten(err.Error()),
						Hint:  shorten(fault.InsteadOf(err)),
						Line:  r.Lines[place],
					})
				}
			}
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
