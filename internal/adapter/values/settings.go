package values

import (
	"sort"
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// What a generator can be told beyond the keys every field has (DEC-363).
//
// # One declaration, read by every surface
//
// A setting is declared once, beside the generator in the registry, and
// everything that offers it reads that declaration: a recipe checks the value
// before the first row, quick takes it as a flag named after it, and the window
// draws a field for it beside the kinds that take it. Nothing else lists the
// settings, so a new one is a line in the registry and words on each screen,
// and the guards beside this file and beside those screens hold the words to
// the declarations from both sides.
//
// The words a person reads about a setting are not declared here. This package
// makes values and knows nothing of a window, so each surface keeps its own
// words by the name of the setting. Names repeat across generators, so that
// list stays short however many generators take them.

// The settings a generator of this build can take.
const (
	// SettingPattern is the shape of a value written in the language of
	// pattern.go, such as ???-#####.
	SettingPattern = "pattern"
)

// setting is one thing a generator can be told.
type setting struct {
	name string
	// fallback is what the generator takes when nothing says otherwise.
	fallback string
	// check refuses a value the generator could not draw from as it was meant,
	// in the words a person reads. The same function answers the recipe, the
	// command line and the window, and the generator asks it again before it
	// draws, so a path that never asked still gets the refusal rather than a
	// value drawn from a pattern nobody checked.
	check func(value string) error
}

// SettingsOf names the settings a generator takes, sorted. An unknown
// generator takes none, which is the answer RolesRead gives for the reason
// written there.
func (s Source) SettingsOf(generator string) []string {
	known := producers[generator].settings
	names := make([]string, 0, len(known))
	for _, declared := range known {
		names = append(names, declared.name)
	}
	sort.Strings(names)
	return names
}

// SettingDefault is what a generator takes for a setting nobody gave, and
// whether it takes that setting at all.
func (s Source) SettingDefault(generator, name string) (string, bool) {
	declared, takes := settingOf(generator, name)
	return declared.fallback, takes
}

// CheckSetting refuses a value of a setting, or the setting itself when the
// generator does not take it. Nil means the value will be used as it is.
func (s Source) CheckSetting(generator, name, value string) error {
	declared, takes := settingOf(generator, name)
	if !takes {
		return fault.New(fault.Config, generator+" takes no setting called "+strconv.Quote(name))
	}
	return declared.check(value)
}

// SettingNames names every setting a generator of this build takes, sorted and
// once each, for a surface that offers one control per setting.
func SettingNames() []string {
	seen := map[string]bool{}
	var names []string
	for _, known := range producers {
		for _, declared := range known.settings {
			if !seen[declared.name] {
				seen[declared.name] = true
				names = append(names, declared.name)
			}
		}
	}
	sort.Strings(names)
	return names
}

// settingOf finds the declaration of one setting of one generator.
func settingOf(generator, name string) (setting, bool) {
	for _, declared := range producers[generator].settings {
		if declared.name == name {
			return declared, true
		}
	}
	return setting{}, false
}

// valueIn is what a request says for this setting, or the default when it says
// nothing, checked either way.
//
// A method of the declaration rather than a lookup in the registry by the name
// of the generator, because a generator asking the registry would make the
// registry's own initialiser refer to itself, which Go refuses as a cycle. So a
// generator holds its declaration in a variable, and the registry lists the
// same variable.
func (declared setting) valueIn(req generate.Request) (string, error) {
	value, given := req.Setting(declared.name)
	if !given {
		value = declared.fallback
	}
	if err := declared.check(value); err != nil {
		return "", err
	}
	return value, nil
}
