package values

import "github.com/donislawdev/qadatagenerator/internal/domain/provider"

// The kinds that describe a person.
const (
	FirstName = "first_name"
	LastName  = "last_name"
	Gender    = "gender"
	BirthDate = "birth_date"
)

// people are the kinds on the shelf TopicPeople.
var people = map[string]generator{
	FirstName: {entries: Source.firstNames, list: "first-names",
		needs: fromLists("first-names-female", "first-names-male"),
		reads: everywhere(provider.RoleGender), byLocale: true, fieldType: TypeString},
	LastName: {entries: Source.lastNames, list: "last-names", needs: surnameLists,
		reads: whereSurnamesInflect, byLocale: true, fieldType: TypeString},
	// A string rather than an enum, although it draws from two values and
	// looks like the enumeration the catalog means. The entry that puts a
	// value outside a set also requires the set itself, and a set is something
	// a recipe declares on the field. Calling this an enum would hand a
	// mutator a capability nothing supplies, which is the failure DEC-98
	// already paid for once.
	Gender:    {produce: Source.gender, byLocale: true, fieldType: TypeString},
	BirthDate: {produce: Source.birthDate, fieldType: TypeDate},
}
