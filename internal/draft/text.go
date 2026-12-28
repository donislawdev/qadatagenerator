package draft

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/donislawdev/qadatagenerator/internal/adapter/openapi"
	"github.com/donislawdev/qadatagenerator/internal/adapter/recipeyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// tries is how many values of a proposal are drawn and held to the rules. A
// proposal that breaks a rule once in ten values gets past it once in twelve
// tries, and one that breaks it always never does.
const tries = 24

// mostValues is how many values of a list are written into the recipe. A list
// of every time zone would hide the rest of the recipe.
const mostValues = 50

// column is the field for one value, with what has to be said about it.
func (m *maker) column(name string, property openapi.Property) (column, string) {
	schema := property.Schema
	made, why := m.field(name, schema)
	if why != "" {
		return column{}, why
	}
	made.field.Name = name
	made.field.Required = property.Required && !schema.Nullable
	if property.Required && schema.Nullable {
		made.says = append(made.says, "The API requires this one and also takes null for it, so it is not marked as "+
			"required here: null would be promised to be refused.")
	}
	if schema.Kind == openapi.Unsaid {
		made.says = append(made.says, "The description does not say what this holds.")
	}
	if schema.Shapes > 1 {
		made.says = append(made.says, "The API takes "+number(schema.Shapes)+" shapes of this value, and this is the first.")
	}
	if len(schema.Unread) > 0 {
		made.says = append(made.says, "The description has rules this recipe does not follow: "+
			strings.Join(schema.Unread, ", ")+".")
	}
	return made, ""
}

func (m *maker) field(name string, schema *openapi.Schema) (column, string) {
	if schema.Listed {
		return listed(schema)
	}
	switch schema.Kind {
	case openapi.Boolean:
		return column{field: recipe.Field{Type: values.TypeBoolean}}, ""
	case openapi.Whole, openapi.Decimal:
		return numeric(name, schema)
	default:
		return m.text(name, schema)
	}
}

// kindOfField is the type a field of the recipe declares for each kind of value.
var kindOfField = map[openapi.Kind]string{openapi.Whole: values.TypeInteger, openapi.Decimal: values.TypeDecimal,
	openapi.Boolean: values.TypeBoolean}

// listed is a field that takes only the values the description lists.
func listed(schema *openapi.Schema) (column, string) {
	made := column{field: recipe.Field{Type: kindOfField[schema.Kind]}}
	// A list may hold the text "1" and the number 1, which are one value here.
	seen := map[string]bool{}
	for _, value := range schema.Allowed {
		switch {
		case seen[value.Text]:
		case value.Text == "":
			made.says = append(made.says, "The API also takes an empty text here, which a list in a recipe cannot hold.")
		default:
			made.field.Values = append(made.field.Values, value.Text)
		}
		seen[value.Text] = true
	}
	switch count := len(made.field.Values); {
	case count == 0:
		return column{}, "allows no value a recipe can write"
	case count > mostValues:
		made.field.Values = made.field.Values[:mostValues]
		made.says = append(made.says, "The first "+number(mostValues)+" of the "+number(count)+
			" values the API takes.")
	}
	return made, ""
}

// rules are what the description asks of a text.
type rules struct {
	least, most int
	bounded     bool
	patterns    []*regexp.Regexp
	// unread are the patterns this build cannot use (readable).
	unread []string
	shape  *regexp.Regexp
}

// shapes are how a value of each format looks, for the formats whose values a
// wrong proposal could miss. Checked for shape and not for sense: every value
// tried comes from a generator that already makes sense.
var shapes = map[string]*regexp.Regexp{
	"date":      regexp.MustCompile(`^\d{4}-\d\d-\d\d$`),
	"date-time": regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?(Z|[+-]\d\d:\d\d)$`),
	"time":      regexp.MustCompile(`^\d\d:\d\d:\d\d(\.\d+)?(Z|[+-]\d\d:\d\d)$`),
	"email":     regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`),
	"uuid":      regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`),
	"uri":       regexp.MustCompile(`^[a-z]+://`),
	"url":       regexp.MustCompile(`^[a-z]+://`),
	"ipv4":      regexp.MustCompile(`^\d+(\.\d+){3}$`),
	"ipv6":      regexp.MustCompile(`^[0-9a-f:]+$`),
	"byte":      regexp.MustCompile(`^([A-Za-z0-9+/]{4})*([A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$`),
}

func (m *maker) rulesOf(schema *openapi.Schema) rules {
	asked := rules{least: schema.MinLength, most: schema.MaxLength, bounded: schema.HasMaxLength, shape: shapes[schema.Format]}
	for _, pattern := range schema.Patterns {
		if read := m.readable(pattern); read != nil {
			asked.patterns = append(asked.patterns, read)
			continue
		}
		asked.unread = append(asked.unread, pattern)
	}
	return asked
}

// takes reports whether a value keeps every rule that could be read. A length
// is counted in characters, as JSON Schema counts it.
func (r rules) takes(value string) bool {
	length := utf8.RuneCountInString(value)
	if length < r.least || r.bounded && length > r.most || r.shape != nil && !r.shape.MatchString(value) {
		return false
	}
	for _, pattern := range r.patterns {
		if !pattern.MatchString(value) {
			return false
		}
	}
	return true
}

// byFormat is what the format of a text proposes. A format of the
// description's own, such as iban or phone, is read the way a name is.
func (m *maker) byFormat(format string) []recipe.Field {
	switch strings.ToLower(format) {
	case "":
		return nil
	case "date":
		return []recipe.Field{{Generator: values.Date}}
	case "date-time":
		return []recipe.Field{momentField}
	case "time":
		return m.withForms(values.Time)
	case "idn-email":
		return []recipe.Field{{Generator: values.Email}}
	case "byte":
		return []recipe.Field{patterned("????????")}
	case "duration":
		return []recipe.Field{patterned("PT#H")}
	}
	return m.proposed(format)
}

// text is a field for a text: the first proposal every tried value of which
// keeps the rules.
func (m *maker) text(name string, schema *openapi.Schema) (column, string) {
	if schema.HasMaxLength && schema.MaxLength == 0 {
		return column{}, "has to be empty"
	}
	asked := m.rulesOf(schema)
	proposed := slices.Concat(m.byName(name, asked), m.byFormat(schema.Format), byMeaning(asked))
	for _, pattern := range asked.patterns {
		proposed = append(proposed, fromExpression(pattern.String(), asked)...)
	}
	proposed = append(proposed, plainText(asked)...)
	for _, field := range proposed {
		field = limited(field, schema)
		if m.keeps(field, asked) {
			return column{field: field, says: append(unreadPatterns(asked), somebodys(name, field)...)}, ""
		}
	}
	// Nothing keeps every rule, so the last proposal stands with a word about it.
	m.unmet = append(m.unmet, fault.Named(name))
	last := column{field: limited(proposed[len(proposed)-1], schema)}
	last.says = append([]string{"No value this build makes keeps the rules the description gives, so the API will refuse " +
		"these. Write some that do under values." + rulesSaid(schema)}, unreadPatterns(asked)...)
	return last, ""
}

// somebodys warns about telephone numbers that are not the ones set aside for
// fiction, which is what a pattern of another country leads to.
func somebodys(name string, field recipe.Field) []string {
	if !isTelephone(name) || slices.Equal(field.Values, telephonesAbroad) ||
		len(field.Parameters) > 0 && field.Parameters[0].Value == telephone {
		return nil
	}
	return []string{"These numbers were made up to fit the pattern and can belong to somebody, so do not let the API " +
		"call them or send them messages."}
}

// limited gives a field the longest length of the description, which is also
// what the damage that goes past it needs to know.
func limited(field recipe.Field, schema *openapi.Schema) recipe.Field {
	if schema.HasMaxLength && schema.MaxLength <= recipeyaml.MaxDeclarableLength && len(field.Values) == 0 {
		field.MaxLength, field.HasMaxLength = schema.MaxLength, true
	}
	return field
}

func unreadPatterns(asked rules) []string {
	var says []string
	for _, pattern := range asked.unread {
		says = append(says, "Not checked against the pattern "+fault.Named(pattern)+", which this build cannot use.")
	}
	return says
}

func rulesSaid(schema *openapi.Schema) string {
	said := ""
	for _, pattern := range schema.Patterns {
		said += " The pattern is " + fault.Named(pattern) + "."
	}
	if schema.Format != "" {
		said += " The format is " + fault.Named(schema.Format) + "."
	}
	if schema.MinLength > 0 {
		said += " The shortest length is " + number(schema.MinLength) + "."
	}
	if schema.HasMaxLength {
		said += " The longest length is " + number(schema.MaxLength) + "."
	}
	return said
}

// keeps draws values of a field and holds each to the rules.
func (m *maker) keeps(field recipe.Field, asked rules) bool {
	if len(field.Values) > 0 {
		return !slices.ContainsFunc(field.Values, func(value string) bool { return !asked.takes(value) })
	}
	if fine, _ := m.values.CanProduce(field.Generator, m.locale); !fine {
		return false
	}
	request := generate.FieldRequest(field)
	for row := range int64(tries) {
		request.At = seed.Coordinate{Entity: "draft", Field: field.Generator, Row: row, Purpose: "value"}
		value, err := m.values.Produce(request)
		if err != nil || !asked.takes(value) {
			return false
		}
	}
	return true
}

// outsideEvery is what the damage that leaves a list of values writes instead
// of one of them (L2.enum.outside_set in the catalog, where a test looks).
const outsideEvery = "UNKNOWN"

// chosen is a field drawing from values written out, for a text no pattern of
// ours can say. It is proposed only when the rules refuse the value damage puts
// outside a list: the manifest promises that the API refuses it, and a list
// this package made up is no reason for the API to.
func chosen(from []string, asked rules) []recipe.Field {
	if len(from) == 0 || asked.takes(outsideEvery) {
		return nil
	}
	return []recipe.Field{{Values: from}}
}

// usualText is the text for a field nothing is known about.
const usualText = "Text ######"

// filling goes on after it when the text has to be longer.
const filling = " sample text"

// plainText is text of a length the rules take: words where there is room for
// them, then letters, then digits.
func plainText(asked rules) []recipe.Field {
	length := max(len(usualText), asked.least)
	if asked.bounded {
		length = min(length, asked.most)
	}
	if length > values.LongestPattern {
		return append(chosen([]string{padded("Text 1", length, asked)}, asked), patterned(usualText))
	}
	var proposed []recipe.Field
	if length >= len(usualText) {
		proposed = append(proposed, patterned(padded(usualText, length, asked)))
	}
	return append(proposed, patterned(strings.Repeat("?", max(length, 1))), patterned(strings.Repeat("#", max(length, 1))))
}

// mostPadded is the longest text written out in a recipe.
const mostPadded = 2000

// padded goes on in whole words until the text is long enough, and is cut only
// where the longest length says so.
func padded(begin string, length int, asked rules) string {
	text := begin
	for len(text) < min(length, mostPadded) {
		text += filling
	}
	if asked.bounded && len(text) > asked.most {
		text = text[:asked.most]
	}
	if len(text) > values.LongestPattern && length <= values.LongestPattern {
		text = text[:values.LongestPattern]
	}
	if strings.HasSuffix(text, " ") {
		text = text[:len(text)-1] + "."
	}
	return text
}
