package values

import "github.com/donislawdev/qadatagenerator/internal/domain/provider"

// The kinds a person signs up or logs in with.
const (
	Password = "password"
	Email    = "email"
	Bcrypt   = "bcrypt"
)

// accounts are the kinds on the shelf TopicAccounts.
var accounts = map[string]generator{
	// Arithmetic over four alphabets, the same in every locale (password.go).
	Password: {produce: Source.password, fieldType: TypeString},
	// The name of the row, or one drawn from the lists of the locale when the
	// row has none, at a domain reserved for documentation (email.go).
	Email: {produce: Source.email, needs: nameLists,
		reads: everywhere(provider.RoleGivenName, provider.RoleSurname), byLocale: true, fieldType: TypeEmail},
	// The password of the row, or one drawn when the row has none, hashed
	// with a salt the seed gives at the cost a setting may raise (bcrypt.go).
	// A string, for the reason a SKU is one: the format has no check digit,
	// and a hash that does not verify is told apart only by the password.
	Bcrypt: {produce: Source.bcrypt, reads: everywhere(provider.RolePassword), fieldType: TypeString,
		settings: []setting{bcryptCost}},
}
