package openapi

import (
	"slices"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// methods are the methods a path may answer, in the order they are listed in.
var methods = []string{"post", "put", "patch", "get", "delete", "head", "options", "trace", "query"}

// sending are the methods whose body this tool writes requests for.
var sending = []string{"POST", "PUT", "PATCH"}

// Operation is one thing the API does: a method on a path.
type Operation struct {
	// ID is the operationId, and empty when the file gives none.
	ID     string
	Method string
	Path   string

	written, path *node
	takes         *taken
}

// taken are the types of body an operation takes, and the one of them this
// build writes with its description. Operations that point at one body share
// it, so its types are looked through once and not once an operation.
type taken struct {
	content, body *node
	media         string
}

// Address is the method and the path, which every operation has.
func (o Operation) Address() string { return o.Method + " " + o.Path }

// Name is what a person calls the operation by: its identifier when it has one.
func (o Operation) Name() string {
	if o.ID != "" {
		return o.ID
	}
	return o.Address()
}

// inText is the name as a sentence carries it. It comes from the file, so it may
// hold anything.
func (o Operation) inText() string { return fault.Named(o.Name()) }

// Operations are all the operations of the file, in the order it writes them.
func (d *Document) Operations() []Operation { return d.operations }

// findOperations lists the operations, and says false for a file with more of
// them than this build reads.
func (d *Document) findOperations() bool {
	paths := d.root.at("paths")
	if !paths.is(object) {
		return true
	}
	bodies := map[*node]*taken{}
	for _, path := range paths.keys {
		item := d.follow(paths.at(path))
		for _, method := range methods {
			d.add(bodies, item, path, method, item.at(method))
		}
		if more := item.at("additionalOperations"); more.is(object) {
			for _, method := range more.keys {
				d.add(bodies, item, path, method, more.at(method))
			}
		}
		if len(d.operations) > maxOperations {
			return false
		}
	}
	return true
}

func (d *Document) add(bodies map[*node]*taken, item *node, path, method string, written *node) {
	if !written.is(object) {
		return
	}
	content := d.follow(written.at("requestBody")).at("content")
	takes, known := bodies[content]
	if !known {
		takes = d.taken(content)
		bodies[content] = takes
	}
	d.operations = append(d.operations, Operation{ID: written.at("operationId").said(),
		Method: strings.ToUpper(method), Path: path, written: written, path: item, takes: takes})
}

// taken finds the type of body this build can write.
//
// The type named application/json wins, then one built on JSON, such as
// application/merge-patch+json, then one that takes anything.
func (d *Document) taken(content *node) *taken {
	takes := &taken{content: content}
	if !content.is(object) {
		return takes
	}
	best := 0
	for _, each := range content.keys {
		if rank := rankOf(each); rank > best {
			best, takes.media = rank, each
		}
	}
	takes.body = d.follow(content.at(takes.media))
	return takes
}

func rankOf(media string) int {
	media, _, _ = strings.Cut(strings.ToLower(media), ";") // punctuation: test data
	switch media = strings.TrimSpace(media); {
	case media == "application/json":
		return 3
	case strings.HasSuffix(media, "+json"), strings.HasSuffix(media, "/json"):
		return 2
	case media == "*/*", media == "application/*":
		return 1
	}
	return 0
}

// Refused says why no recipe can be made of an operation, and is nil when one
// can. It looks at the method and the type of the body, and not at the schema.
func (o Operation) Refused() error {
	if !slices.Contains(sending, o.Method) {
		return fault.New(fault.Usage, o.inText()+" is a "+fault.Named(o.Method)+", which sends no body to make data for").
			DoInstead("choose an operation that sends one with POST, PUT or PATCH")
	}
	if o.takes.media == "" {
		if !o.takes.content.is(object) || len(o.takes.content.keys) == 0 {
			return fault.New(fault.Config, o.inText()+" sends no body, or its description does not say what is in it").
				DoInstead("choose an operation that takes data")
		}
		return fault.New(fault.Config, o.inText()+" takes its body as "+fault.Listed(inWords(o.takes.content.keys))+
			", and a recipe describes a body in JSON").
			DoInstead("choose an operation that takes JSON")
	}
	if o.takes.body.at("schema") == nil {
		return fault.New(fault.Config, "the description of "+o.inText()+" does not say what its body holds").
			DoInstead("add a schema to the body in the description, or write the recipe by hand")
	}
	return nil
}

// mostListed is how many types of body a refusal names.
const mostListed = 5

func inWords(names []string) []string {
	said := make([]string, 0, mostListed+1)
	for _, name := range names[:min(len(names), mostListed)] {
		said = append(said, fault.Named(name))
	}
	if len(names) > mostListed {
		said = append(said, "others")
	}
	return said
}

// Usable are the operations a recipe can be made of.
func (d *Document) Usable() []Operation {
	var usable []Operation
	for _, each := range d.operations {
		if each.Refused() == nil {
			usable = append(usable, each)
		}
	}
	return usable
}

// Body is what one request of an operation carries.
type Body struct {
	// Media is the type the file gives the body.
	Media  string
	Schema *Schema
}

// Body is the body of an operation, with everything it points at in its place.
func (d *Document) Body(from Operation) (Body, error) {
	if err := from.Refused(); err != nil {
		return Body{}, err
	}
	schema, err := d.schema(from.takes.body.at("schema"))
	if err != nil {
		return Body{}, err
	}
	return Body{Media: from.takes.media, Schema: schema}, nil
}

// Auth is what an operation asks a request to prove who sends it with.
type Auth uint8

const (
	// Open means the file asks for nothing, or lets a request come without it.
	Open Auth = iota
	// Bearer means a token in the Authorization header.
	Bearer
	// OtherAuth means something else, such as a key in a header of its own.
	OtherAuth
)

// Target is where the requests of an operation go.
type Target struct {
	// Address is the whole address, and empty when the file does not name a
	// server or names one only by its path.
	Address string
	// Auth is what the requests have to carry, and Scheme the name the file
	// gives it.
	Auth   Auth
	Scheme string
}

// Target is where the requests of an operation go, as far as the file says.
func (d *Document) Target(from Operation) Target {
	target := Target{}
	target.Auth, target.Scheme = d.auth(from)
	if server := d.server(from); strings.HasPrefix(server, "http://") || strings.HasPrefix(server, "https://") {
		target.Address = strings.TrimRight(server, "/") + from.Path
	}
	return target
}

// server is the first server named nearest to the operation, with the default
// of every variable in it.
func (d *Document) server(from Operation) string {
	for _, holder := range []*node{from.written, from.path, d.root} {
		servers := holder.at("servers").each()
		if len(servers) == 0 {
			continue
		}
		return withDefaults(servers[0].at("url").said(), servers[0].at("variables"))
	}
	return ""
}

// longestAddress is the longest address of a server taken, in bytes.
const longestAddress = 2000

// withDefaults is an address with the default of every variable in its place,
// and empty when it is longer than any address is.
//
// The text is walked once and a default is never looked into, because defaults
// that name each other would double the address with every one of them.
func withDefaults(address string, variables *node) string {
	var whole strings.Builder
	for whole.Len()+len(address) <= longestAddress {
		before, rest, open := strings.Cut(address, "{")
		name, after, closed := strings.Cut(rest, "}")
		if !open || !closed {
			whole.WriteString(address)
			return whole.String()
		}
		whole.WriteString(before)
		if known := variables.at(name); known != nil {
			whole.WriteString(known.at("default").said())
		} else {
			whole.WriteString("{" + name + "}")
		}
		address = after
	}
	return ""
}

// auth is the first thing the file asks for, unless it also lets a request come
// with nothing, which it writes as an empty entry of the same list.
func (d *Document) auth(from Operation) (Auth, string) {
	asked := from.written.at("security")
	if asked == nil {
		asked = d.root.at("security")
	}
	first := ""
	for _, each := range asked.each() {
		if len(each.keys) == 0 {
			return Open, ""
		}
		if first == "" {
			first = each.keys[0]
		}
	}
	if first == "" {
		return Open, ""
	}
	scheme := d.follow(d.root.at("components").at("securitySchemes").at(first))
	switch strings.ToLower(scheme.at("type").said()) {
	case "oauth2", "openidconnect":
		return Bearer, first
	case "http":
		if strings.EqualFold(scheme.at("scheme").said(), "bearer") {
			return Bearer, first
		}
	}
	return OtherAuth, first
}
