// Package draft writes a recipe for the body of one request of an API, from the
// description of that API.
//
// # What it promises and what it does not
//
// The recipe is a first version for a person to look over, and it says so on
// its first lines. Every value it draws was tried against the description
// before the recipe was written, and what could not be followed stands as a
// comment above the field. A property the API requires and a recipe cannot
// describe is named, because without it the API would refuse every record and
// the fault would look like the tester's.
//
// # Why drawn and tried rather than looked up in a table
//
// The name of a field and its format say what a value is about. Its length, its
// pattern and its list say what the API takes. A postal code in a Polish
// pattern is not one from the United States, whatever the field is called. So
// the name only proposes, and the first proposal whose values keep the rules is
// taken.
//
// It sits below both surfaces and knows neither.
package draft

import (
	"slices"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/openapi"
	"github.com/donislawdev/qadatagenerator/internal/adapter/recipeyaml"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Order is what a recipe is wanted for.
type Order struct {
	Document  *openapi.Document
	Operation openapi.Operation
	// Locale is where the people and places come from. Empty is the default of
	// every recipe.
	Locale string
}

// LeftOut is a property of the body the recipe has no field for.
type LeftOut struct {
	// Name is the path of the property, with a dot between the objects.
	Name string
	// Why finishes the sentence "it is left out because ...".
	Why string
	// Required means the API refuses a body without it.
	Required bool
}

// Draft is a recipe and what to know about it.
type Draft struct {
	// Text is the whole recipe.
	Text string
	// Entity is the name of the table whose records are the bodies.
	Entity         string
	Tables, Fields int
	LeftOut        []LeftOut
	// Unmet are the fields whose values break a rule of the description.
	Unmet []string
	// List means the API takes a list of these records rather than one.
	List bool
	// Media is the type of body the API asks for, when it is not plain JSON.
	Media string
	Send  Send
}

// Send is how the requests made from the recipe reach the API.
type Send struct {
	Method string
	// Address is where to, always one the requests take. Guessed means the
	// description names no server.
	Address string
	Guessed bool
	// Filled are the parts of the path that were given a made up value.
	Filled []string
	Auth   openapi.Auth
	Scheme string
}

// Choose is the operation a person asked for by its identifier or by its
// method and path, or the only one there is when they asked for none.
func Choose(from *openapi.Document, wanted string) (openapi.Operation, error) {
	wanted = strings.TrimSpace(wanted)
	if wanted == "" {
		return only(from)
	}
	var found []openapi.Operation
	for _, each := range from.Operations() {
		if each.ID == wanted || sameAddress(each, wanted) {
			found = append(found, each)
		}
	}
	switch len(found) {
	case 0:
		return openapi.Operation{}, fault.New(fault.Usage, from.Name()+" has no operation called "+fault.Quoted(wanted)).
			DoInstead(choices(from.Usable()))
	case 1:
		return found[0], found[0].Refused()
	}
	return openapi.Operation{}, fault.New(fault.Usage, from.Name()+" has more than one operation called "+fault.Quoted(wanted)).
		DoInstead("name it by its method and path, such as " + quotedAddress(found[0]))
}

func only(from *openapi.Document) (openapi.Operation, error) {
	switch usable := from.Usable(); len(usable) {
	case 0:
		return openapi.Operation{}, fault.New(fault.Config, from.Name()+
			" describes no operation that takes a body in JSON with POST, PUT or PATCH").
			DoInstead("give the description of an API that takes data")
	case 1:
		return usable[0], nil
	default:
		return openapi.Operation{}, fault.New(fault.Usage, from.Name()+
			" describes more than one operation that takes data, so one has to be chosen").
			DoInstead(choices(usable))
	}
}

func sameAddress(one openapi.Operation, wanted string) bool {
	method, path, two := strings.Cut(wanted, " ")
	return two && strings.EqualFold(method, one.Method) && strings.TrimSpace(path) == one.Path
}

func quotedAddress(one openapi.Operation) string { return `"` + fault.Named(one.Address()) + `"` }

// mostChoices is how many operations a refusal lists. A service has hundreds,
// and a screen has forty lines.
const mostChoices = 30

func choices(usable []openapi.Operation) string {
	if len(usable) == 0 {
		return "give the description of an API that takes data with POST, PUT or PATCH"
	}
	named := make([]string, 0, mostChoices)
	for _, each := range usable[:min(len(usable), mostChoices)] {
		if each.ID == "" {
			named = append(named, quotedAddress(each))
			continue
		}
		named = append(named, fault.Named(each.ID))
	}
	said := "choose from " + strings.Join(named, ", ")
	if more := len(usable) - len(named); more > 0 {
		said += " and " + number(more) + " more"
	}
	return said
}

// Write makes the recipe.
func Write(order Order) (Draft, error) {
	body, err := order.Document.Body(order.Operation)
	if err != nil {
		return Draft{}, err
	}
	record, list, err := recordOf(order, body.Schema)
	if err != nil {
		return Draft{}, err
	}
	locale := order.Locale
	if locale == "" {
		locale = DefaultLocale
	}
	if known := values.Locales(); !slices.Contains(known, locale) {
		return Draft{}, fault.New(fault.Usage, "this build has no data for the locale "+fault.Quoted(locale)).
			DoInstead("use one of " + strings.Join(known, ", "))
	}
	made := newMaker(locale)
	if err := made.body(entityName(order.Operation.Path), record); err != nil {
		return Draft{}, err
	}
	draft := Draft{Entity: made.tables[0].name, Tables: len(made.tables), LeftOut: made.leftOut(),
		Unmet: made.unmet, List: list, Send: sendOf(order)}
	if !strings.HasPrefix(strings.ToLower(body.Media), "application/json") && !strings.Contains(body.Media, "*") {
		draft.Media = fault.Named(body.Media)
	}
	for _, table := range made.tables {
		draft.Fields += len(table.columns)
	}
	draft.Text = page(order, locale, made.tables, false)
	if readsBack(draft.Text) != nil {
		draft.Text = page(order, locale, made.tables, true)
	}
	return draft, readsBack(draft.Text)
}

// recordOf is the object one request carries, and whether the API takes a list
// of them.
func recordOf(order Order, body *openapi.Schema) (*openapi.Schema, bool, error) {
	name := fault.Named(order.Operation.Name())
	list := false
	if body.Stop == openapi.NotStopped && body.Kind == openapi.List && body.Items != nil {
		body, list = body.Items, true
	}
	switch {
	case body.Stop != openapi.NotStopped:
		return nil, false, fault.New(fault.Config, "the body of "+name+" "+stopped[body.Stop]).
			DoInstead(stoppedInstead(body.Stop))
	case body.Kind != openapi.Object:
		return nil, false, fault.New(fault.Config, "the body of "+name+" is not an object, and a recipe describes records with fields").
			DoInstead("choose an operation that takes an object, or write the recipe by hand")
	}
	return body, list, nil
}

// stopped says why a part of a body was not read, after the name of the part.
var stopped = map[openapi.Stop]string{
	openapi.Circle:    "holds itself, so it has no end",
	openapi.Elsewhere: "is described in another file, and only this one was read",
	openapi.Missing:   "points at a part this file does not have",
	openapi.Never:     "allows no value at all",
}

func stoppedInstead(why openapi.Stop) string {
	if why == openapi.Elsewhere {
		return "join the files of the description into one first, for example with redocly bundle, and read that one"
	}
	return "correct the description, or write the recipe by hand"
}

// localServer is where a server started on a developer's own computer often
// listens, and the address the rest of the program gives as an example.
const localServer = "http://localhost:8080"

// longestAddress is the longest address put into a command, in bytes.
const longestAddress = 2000

func sendOf(order Order) Send {
	target := order.Document.Target(order.Operation)
	send := Send{Method: order.Operation.Method, Auth: target.Auth, Scheme: fault.Named(target.Scheme)}
	// A server the requests cannot use is no reason to lose the path as well.
	for at, address := range []string{target.Address, localServer + order.Operation.Path} {
		if address == "" || len(address) > longestAddress {
			continue
		}
		address, names := filled(address)
		if requests.CheckAddress(address) == nil {
			send.Address, send.Filled, send.Guessed = address, names, at > 0
			return send
		}
	}
	// A path with characters an address cannot hold is not one to copy.
	send.Address, send.Guessed = requests.ExampleAddress, true
	return send
}

// filled is an address with every part in braces replaced by 1, and the names
// that stood there.
func filled(address string) (string, []string) {
	var whole strings.Builder
	var names []string
	for {
		before, rest, open := strings.Cut(address, "{")
		name, after, closed := strings.Cut(rest, "}")
		if !open || !closed {
			whole.WriteString(address)
			return whole.String(), names
		}
		whole.WriteString(before + "1")
		names = append(names, fault.Named(name))
		address = after
	}
}

// readsBack holds the recipe to the reader every recipe goes through. A failure
// here is a fault of this package and not of the description.
func readsBack(text string) error {
	if len(text) > recipeyaml.MaxSize {
		return fault.New(fault.Config, "the body has so many properties that its recipe would be larger than this build reads").
			DoInstead("cut the description down to the part you test")
	}
	read := recipeyaml.Decode([]byte(text)).ReadBy(values.New("", ""))
	if len(read.Problems) == 0 {
		return nil
	}
	return fault.New(fault.Runtime, "the recipe made from the description does not read back: "+
		read.Problems[0].Where+": "+read.Problems[0].What).
		DoInstead("report this with the description, because it is a fault of this program")
}
