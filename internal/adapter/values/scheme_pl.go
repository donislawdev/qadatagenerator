package values

import (
	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/pl"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
)

// The kinds behind a Polish scheme.
const (
	Pesel = "pesel"
	Nip   = "nip"
	Regon = "regon"
	Krs   = "krs"
	// PLIDCard carries the country in its name, unlike pesel or nip, because
	// an identity card is a kind many countries have and a bare id_card would
	// one day have to mean two numbers.
	PLIDCard = "pl_id_card"
)

// polishSchemes are the kinds whose provider is in the package pl.
var polishSchemes = map[string]generator{
	Pesel: {produce: fromProvider(pl.PESEL{}), behind: pl.PESEL{},
		reads: everywhere(provider.RoleBirthDate, provider.RoleGender), fieldType: TypeIdentifier},
	Nip:      {produce: fromProvider(pl.NIP{}), behind: pl.NIP{}, fieldType: TypeIdentifier},
	Regon:    {produce: fromProvider(pl.REGON{}), behind: pl.REGON{}, fieldType: TypeIdentifier},
	Krs:      {produce: fromProvider(pl.KRS{}), behind: pl.KRS{}, fieldType: TypeIdentifier},
	PLIDCard: {produce: fromProvider(pl.IDCard{}), behind: pl.IDCard{}, fieldType: TypeIdentifier},
}
