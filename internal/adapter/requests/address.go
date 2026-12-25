package requests

import (
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Address is where the records of one entity are sent.
type Address struct{ Entity, URL string }

// ExampleAddress is what the refusals show, so that a person reads the shape
// rather than a description of it.
const ExampleAddress = "http://localhost:8080/customers"

// addressesOf reads the addresses a person wrote, in the order of the entities of
// the recipe. An address stands alone when there is one entity it can be for, and
// after the name of an entity and an equals sign otherwise.
func addressesOf(written []string, rec recipe.Recipe) ([]Address, error) {
	given := map[string]string{}
	for _, each := range written {
		entity, address, named := split(strings.TrimSpace(each), rec)
		if !named {
			only, err := onlyOne(rec, address)
			if err != nil {
				return nil, err
			}
			entity = only
		}
		if _, known := rec.Entity(entity); !known {
			return nil, fault.New(fault.Usage, "an address was given for "+fault.Quoted(entity)+
				", and there is no entity with that name").DoInstead("choose from " + names(rec.Entities))
		}
		if _, twice := given[entity]; twice {
			return nil, fault.New(fault.Usage, "two addresses were given for "+fault.Quoted(entity)+
				", and its records are sent to one").DoInstead("leave one of them out")
		}
		if err := usable(address); err != nil {
			return nil, err
		}
		given[entity] = address
	}
	if len(given) == 0 {
		return nil, fault.New(fault.Usage, "the requests have nowhere to go, because no address was given").
			DoInstead("give the address of the application the records are sent to, such as " + ExampleAddress)
	}
	var to []Address
	for _, entity := range rec.Entities {
		if address, sent := given[entity.Name]; sent {
			to = append(to, Address{Entity: entity.Name, URL: address})
		}
	}
	return to, nil
}

// split tells an address standing alone from one after the name of an entity.
// What begins as an address is one, because an address holds equals signs too.
// So is what has a colon or a slash before the sign, unless an entity is called
// that: it is an address whose scheme was left out, and is refused as one.
func split(written string, rec recipe.Recipe) (entity, address string, named bool) {
	if _, alone := afterScheme(written); alone {
		return "", written, false
	}
	// The longest name that fits, because a recipe may call one entity a and
	// another a=b, and the first equals sign then stands inside a name.
	for _, known := range rec.Entities {
		after, theirs := strings.CutPrefix(written, known.Name+"=")
		if theirs && (!named || len(known.Name) > len(entity)) {
			entity, address, named = known.Name, strings.TrimSpace(after), true
		}
	}
	if named {
		return entity, address, true
	}
	entity, address, named = strings.Cut(written, "=")
	entity = strings.TrimSpace(entity)
	if _, known := rec.Entity(entity); !named || !known && strings.ContainsAny(entity, ":/") {
		return "", written, false
	}
	return entity, strings.TrimSpace(address), true
}

// onlyOne is the entity an address without a name is for. The records that belong
// to another one travel inside it, so they need no address and are not counted.
func onlyOne(rec recipe.Recipe, address string) (string, error) {
	var roots []recipe.Entity
	for _, entity := range rec.Entities {
		if len(entity.Parents) == 0 {
			roots = append(roots, entity)
		}
	}
	if len(roots) == 1 {
		return roots[0].Name, nil
	}
	if err := usable(address); err != nil {
		return "", err
	}
	first := ""
	if len(roots) > 0 {
		first = roots[0].Name
	}
	return "", fault.New(fault.Usage, "the address "+fault.Shorten(repeatable(address))+" does not say whose records go there, and "+
		"there is more than one entity to choose from: "+names(roots)).
		DoInstead("write the entity in front of its address, such as " + first + "=" + repeatable(address) +
			", and give one for every entity to send")
}

func names(entities []recipe.Entity) string {
	said := make([]string, 0, len(entities))
	for _, entity := range entities {
		said = append(said, entity.Name)
	}
	return fault.Listed(said)
}

// ExampleFor is an address to show beside an entity, ending in its name when an
// address can hold it as it is.
func ExampleFor(entity string) string {
	named := "http://localhost:8080/" + entity
	if entity == "" || strings.Contains(entity, "%") || usable(named) != nil {
		return ExampleAddress
	}
	return named
}

// CheckAddress says what is wrong with one address, for a surface that asks for the
// address of every entity in a field of its own and can say it at that field.
func CheckAddress(address string) error { return usable(strings.TrimSpace(address)) }

// AddressBegun reports whether an address is one somebody has only begun to type,
// which a surface reading it on every letter has no reason to refuse yet.
func AddressBegun(address string) bool {
	address = strings.ToLower(strings.TrimSpace(address))
	return strings.HasPrefix("http://", address) || strings.HasPrefix("https://", address)
}

// usable refuses an address the requests could not be sent to as it is written.
//
// A character no address holds is refused rather than written another way,
// because that would send the records somewhere nobody wrote. A name and a
// password in it are refused because the requests are files people commit.
func usable(address string) error {
	if address == "" {
		return fault.New(fault.Usage, "an entity was given an empty address").
			DoInstead("write the whole address, such as " + ExampleAddress)
	}
	if strings.Contains(server(address), "@") {
		return fault.New(fault.Usage, "the address holds a user name or a password, which would be written into "+
			"the files of the requests").
			DoInstead("leave them out of the address, and send a token instead when the application takes one")
	}
	if bad, found := unwritable(address); found {
		return wrongAddress(address, "holds "+strconv.QuoteRune(bad)+
			", which an address cannot hold as it is").
			DoInstead("copy the address from the browser, which writes such a character as % and two digits")
	}
	if _, known := afterScheme(address); !known {
		return wrongAddress(address, "does not begin with http:// or https://").
			DoInstead("write the whole address, such as " + ExampleAddress)
	}
	if !reachable(server(address)) {
		return wrongAddress(address, "does not name a server the requests could be "+
			"sent to").DoInstead("begin with http:// or https:// and the server, such as " + ExampleAddress)
	}
	if halfWritten(address) {
		return wrongAddress(address, "has a % without two digits after it, and "+
			"applications read such an address in different ways").DoInstead("write %25 for a percent sign itself")
	}
	if strings.Contains(address, "#") {
		return wrongAddress(address, "has a part after #, which is never sent to a "+
			"server").DoInstead("leave out # and what follows it")
	}
	return nil
}

// unwritable is the first character of an address that no address holds as it is.
// The braces are among them, so none of the tools finds a variable in one.
func unwritable(address string) (rune, bool) {
	for _, symbol := range address {
		if symbol <= ' ' || symbol >= 0x7f || strings.ContainsRune("\"<>\\^`{|}", symbol) {
			return symbol, true
		}
	}
	return 0, false
}

func afterScheme(address string) (string, bool) {
	for _, scheme := range []string{"http://", "https://"} {
		if len(address) >= len(scheme) && strings.EqualFold(address[:len(scheme)], scheme) {
			return address[len(scheme):], true
		}
	}
	return "", false
}

// server is the part of an address between the scheme, when there is one, and the
// path.
func server(address string) string {
	if _, rest, begun := strings.Cut(address, "://"); begun {
		address = rest
	}
	if end := strings.IndexAny(address, "/?#"); end >= 0 {
		return address[:end]
	}
	return address
}

// wrongAddress refuses an address for what stands after it in the sentence.
func wrongAddress(address, what string) *fault.Error {
	return fault.New(fault.Usage, "the address "+shown(address)+" "+what)
}

// shown is an address the way a refusal repeats it.
func shown(address string) string { return fault.Quoted(repeatable(address)) }

// repeatable is an address without what nobody else should read, because a refusal
// goes into the log of a pipeline. What stands before an at sign may be a password,
// also in an address too broken to say where its server is, and what stands after
// the question mark goes whole when any of it looks like a secret.
func repeatable(address string) string {
	if (Address{URL: address}).SecretIn() != "" {
		before, _, _ := strings.Cut(address, "?")
		address = before + "?..."
	}
	if at := strings.LastIndex(address, "@"); at >= 0 {
		return "..." + address[at:]
	}
	return address
}

// secretWords are what a part of an address is called when it opens a door.
var secretWords = []string{"token", "secret", "password", "passwd", "apikey", "api_key", "api-key", "access_key",
	"signature"}

// SecretIn is the first part after the question mark of an address that looks by
// its name like something nobody else should read, or nothing.
func (a Address) SecretIn() string {
	_, query, _ := strings.Cut(a.URL, "?")
	for _, part := range strings.Split(query, "&") {
		name, value, _ := strings.Cut(part, "=")
		if value == "" {
			continue
		}
		small := strings.ToLower(name)
		for _, word := range secretWords {
			if small == "key" || strings.Contains(small, word) {
				return name
			}
		}
	}
	return ""
}

// NotSent is the entities whose records reach no request, neither on their own
// nor inside another one.
func (s Settings) NotSent(rec recipe.Recipe) []string {
	var left []string
	for _, entity := range rec.Entities {
		if !format.Travels(rec, s.entities(), entity.Name) {
			left = append(left, entity.Name)
		}
	}
	return left
}
