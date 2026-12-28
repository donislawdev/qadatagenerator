package infer

import (
	"slices"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/jsontext"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The types a person can declare besides text. They are spelled the way a recipe
// spells them.
const (
	typeInteger = "integer"
	typeDecimal = "decimal"
	typeBoolean = "boolean"
)

// Declared is what a person said one column of their file holds.
//
// It is the only way a column becomes a number or a yes and no here. A column of
// digits is not a column of numbers, and damage promising that an application
// refuses a word in it would be a promise made from the look of a few values
// (DEC-161). Somebody who knows the application can say so, and then it is not a
// guess.
type Declared struct{ Field, Type string }

// Declarable is every type a column can be declared to hold.
func Declarable() []string { return []string{typeInteger, typeDecimal, typeBoolean, typeString} }

// DeclaredIn reads a list such as quantity=integer,active=boolean.
//
// A header may hold a comma and an equals sign. So a part ends where a comma
// follows a type, and the type is what stands after the last equals sign.
func DeclaredIn(written string) ([]Declared, error) {
	if strings.TrimSpace(written) == "" {
		return nil, nil
	}
	var said []Declared
	held := ""
	for _, part := range strings.Split(written, ",") {
		at := strings.LastIndex(part, "=")
		if at < 0 || !slices.Contains(Declarable(), strings.TrimSpace(part[at+1:])) {
			held += part + ","
			continue
		}
		said = append(said, Declared{Field: strings.TrimSpace(held + part[:at]), Type: strings.TrimSpace(part[at+1:])})
		held = ""
	}
	left := strings.TrimSpace(strings.TrimSuffix(held, ","))
	if left == "" {
		return said, nil
	}
	if err := notAType(left); err != nil {
		return nil, err
	}
	return nil, fault.New(fault.Usage, "nothing says what "+fault.Quoted(left)+" holds").
		DoInstead("write the column, an equals sign and one of " + fault.Listed(Declarable()) +
			", such as quantity=integer")
}

// notAType refuses what stands after the first equals sign of a list in which
// no part ends in a type, and is nil when there is no equals sign in it.
func notAType(list string) error {
	for part := range strings.SplitSeq(list, ",") {
		if at := strings.LastIndex(part, "="); at >= 0 {
			return fault.New(fault.Usage, "a column cannot be declared to hold "+
				fault.Quoted(strings.TrimSpace(part[at+1:]))).
				DoInstead("choose from " + fault.Listed(Declarable()) + ", such as quantity=integer")
		}
	}
	return nil
}

// Declaring returns the shape with what a person said about its columns.
//
// A numbering scheme the values proved by themselves stays, because declaring a
// tax number a whole number says how it is written and not that its check digit
// means nothing.
func (s Schema) Declaring(all []Declared) (Schema, error) {
	if len(all) == 0 {
		return s, nil
	}
	s.findings, s.fields = slices.Clone(s.findings), slices.Clone(s.fields)
	seen := map[string]bool{}
	for _, said := range all {
		at := slices.IndexFunc(s.findings, func(one Finding) bool { return one.Field == said.Field })
		if at < 0 {
			return Schema{}, s.noColumn(said.Field)
		}
		if seen[said.Field] {
			return Schema{}, fault.New(fault.Usage, "two types were declared for "+fault.Quoted(said.Field)).
				DoInstead("leave one of them out")
		}
		seen[said.Field] = true
		finding := s.findings[at]
		finding.Declared = said.Type
		if finding.Scheme == "" {
			finding.Type = said.Type
			finding.Basis = "whoever ran this declared it"
			if said.Type != typeString {
				finding.NamePart, finding.Choice = "", false
			}
		}
		finding.Unlike = unlike(said.Type, s.looked[said.Field])
		s.findings[at] = finding
		s.fields[at].Type, s.fields[at].NamePart, s.fields[at].Choice = finding.Type, finding.NamePart, finding.Choice
		s.fields[at].InJSON = inJSON(said.Type)
	}
	return s, nil
}

// noColumn refuses a type declared for a column the file does not have.
//
// In quantity=number,active=boolean the first part ends in no type, so it was
// read as the beginning of a header with a comma in it. The file has no such
// column, so what is wrong is the word number, and that is what is named.
func (s Schema) noColumn(name string) error {
	if comma := strings.LastIndex(name, ","); comma >= 0 {
		if err := notAType(name[:comma]); err != nil {
			return err
		}
	}
	return fault.New(fault.Usage, "a type was declared for "+fault.Quoted(name)+
		", and the file has no column with that name").DoInstead("choose from " + s.columns())
}

// columnsNamed is how many columns a refusal lists before it stops. A file can
// have thousands.
const columnsNamed = 20

func (s Schema) columns() string {
	var said []string
	for _, finding := range s.findings {
		if len(said) == columnsNamed {
			return strings.Join(said, ", ") + " and the rest of the header"
		}
		said = append(said, fault.Quoted(finding.Field))
	}
	return fault.Listed(said)
}

// inJSON is how the values of a type stand in JSON.
func inJSON(kind string) jsontext.Kind {
	switch kind {
	case typeInteger, typeDecimal:
		return jsontext.Number
	case typeBoolean:
		return jsontext.Boolean
	}
	return jsontext.Text
}

// unlike is the first of the values that is not of the type, or nothing.
func unlike(kind string, values []string) string {
	written := inJSON(kind)
	if written == jsontext.Text {
		return ""
	}
	for _, value := range values {
		if !written.Bare(value) || kind == typeInteger && strings.ContainsAny(value, ".eE") {
			return value
		}
	}
	return ""
}
