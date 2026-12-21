package recipeyaml

// The two sections of a recipe that are about a run rather than about a table:
// what to break, and what to write. The tables themselves are read in
// decode.go.

import (
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/dataset"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
)

// policy reads what a run should break.
//
// Nothing here checks that a layer has damage behind it in this build. That
// question belongs to whoever holds the catalog, and this package holds only
// the file. Asking it here would put a copy of the catalog's vocabulary in the
// reader, and the reader would then answer differently from the verb that runs
// the damage.
func (r *reader) policy(node any) recipe.Policy {
	var built recipe.Policy
	items, ok := r.mapping("policy", node)
	if !ok {
		return built
	}
	for _, item := range items {
		key, ok := r.key("policy", item)
		if !ok {
			continue
		}
		where := "policy." + key
		switch key {
		case "layers":
			built.Layers = r.listOrOne(where, item.Value)
		case "rows":
			built.Rows, _ = r.text(where, item.Value)
		case "per_row":
			built.PerRow = r.oneOf(where, item.Value, perRowChoices)
		case "exclude_fields":
			built.ExcludeFields = r.listOrOne(where, item.Value)
		case "only_when":
			built.OnlyWhen, _ = r.text(where, item.Value)
			// 🔴 Refused while expressions are not evaluated (DEC-266). It
			// used to be run with a warning, and the run damaged every row,
			// the ones the condition left out included.
			if strings.TrimSpace(built.OnlyWhen) != "" {
				r.report(where, "this build does not evaluate conditions yet, so it cannot "+
					"damage only the rows that meet one, and damaging every row instead "+
					"would do more than the recipe asks", "",
					"remove only_when, and leave columns alone with exclude_fields")
			}
		default:
			r.report(where, "the policy section has no such key", strings.Join(policyKeys, ", "),
				"remove the line or check the spelling")
		}
	}
	if len(built.Layers) == 0 {
		r.report("policy.layers", "the policy names no layers, so it orders no damage",
			"one or more of L0, L1, L2, L3, L4, L5, SEC, UNI, REV",
			"name the lines of defence to attack, or remove the policy section")
	}
	return built
}

// output reads what a run should write, and where.
func (r *reader) output(node any) recipe.Output {
	var built recipe.Output
	items, ok := r.mapping("output", node)
	if !ok {
		return built
	}
	for _, item := range items {
		key, ok := r.key("output", item)
		if !ok {
			continue
		}
		where := "output." + key
		switch key {
		case "format":
			built.Format = r.oneOf(where, item.Value, writableFormats)
		case "dialect":
			built.Dialect = r.oneOf(where, item.Value, writableDialects)
		case "dir":
			built.Dir, _ = r.text(where, item.Value)
		case "file_per_entity":
			built.FilePerEntity = r.flag(where, item.Value)
			built.FilePerEntityGiven = true
		case "create_tables":
			built.CreateTables = r.flag(where, item.Value)
		case "encoding":
			built.Encoding = r.encoding(where, item.Value)
		case "delimiter":
			built.Delimiter = r.delimiter(where, item.Value)
		default:
			r.report(where, "the output section has no such key", strings.Join(outputKeys, ", "),
				"remove the line or check the spelling")
		}
	}
	// Reported against the format, which is the line that was written. A
	// guess here would be a file that changes values in every database but
	// the guessed one (dataset.Dialects says why).
	if built.Format == dataset.FormSQL && built.Dialect == "" {
		r.report("output.format", "the sql form writes statements for one database, and the "+
			"recipe does not say which", strings.Join(writableDialects, ", "),
			"add dialect: under output, naming the database the file will be loaded into")
	}
	return built
}

// encoding asks the writer's rule here, so that validate and generate agree
// about a recipe naming an encoding this build does not write.
func (r *reader) encoding(where string, value any) string {
	named, _ := r.text(where, value)
	if !dataset.UsableEncoding(named) {
		r.report(where, "this build writes UTF-8 and the recipe asks for "+
			strconv.Quote(named), strings.Join(writableEncodings, ", "),
			"leave the line out for UTF-8")
	}
	return named
}

// delimiter asks the writer's rule here.
//
// 🔴 Asked here as well as by the writer since 2026-10-26. Until then validate
// said a recipe could be used and generate refused its delimiter, and a line
// feed passed both. The same rule as the writer's, so the two cannot disagree
// again.
func (r *reader) delimiter(where string, value any) string {
	given, _ := r.text(where, value)
	if _, usable := dataset.UsableSeparator(given); given != "" && !usable {
		r.report(where, "the delimiter has to be one character other than a quote or a "+
			"line end, and the recipe gives "+strconv.Quote(given),
			"one character other than a quote or a line end, such as a comma, a semicolon or a tab",
			"leave the line out for a comma")
	}
	return given
}
