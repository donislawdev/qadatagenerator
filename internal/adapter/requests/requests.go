// Package requests writes the records of a run as requests to an application, in
// the format of a tool that sends them.
//
// # Why files for other tools and nothing sent from here
//
// This program opens no connection. Everybody who tests an API already has one of
// these tools, set up for the certificates and the proxy of their company, and it
// runs in their pipeline. So the records become a file that tool opens, and
// sending them stays with the person who runs it.
//
// # Why the requests are written beside the data and not from it
//
// They are fed from the same records at the same moment. Read back from the files
// of the run, a comma separated value would have lost whether it was a number, a
// missing key would be an empty text, and this program would be reading what it
// had just written.
//
// # What every tool has in common
//
// What is sent, in which order, under which name and what should come back is
// decided once, in a request.Request, and a tool only writes it down. That is what
// lets the same run be sent by any of them and compared with one manifest.
package requests

import (
	"slices"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/format"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The tools requests are written for.
const (
	Postman = "postman"
	Bruno   = "bruno"
	Curl    = "curl"
	K6      = "k6"
	JMeter  = "jmeter"
)

// Results is the file curl and k6 leave the answers in, and ResultsOfJMeter the
// one JMeter does.
const (
	Results         = "results.csv"
	ResultsOfJMeter = "results.jtl"
)

// Tool is one tool requests are written for.
type Tool struct {
	Name string
	// Title is the name as its makers write it, for a surface that offers the
	// tools rather than takes their names.
	Title string
	// Files are what it leaves beside the data. A folder ends in a slash.
	Files []string
	// Most is how many requests it can be given, or nought when there is no
	// number at which it gives up.
	Most int
	// Results is the file with the answers, to be compared with the manifest.
	// Empty when the tool leaves none and checks the answers itself.
	Results string
	// Window says the tool has a window of its own to open the first of the Files
	// in, for a person who sends requests by hand.
	Window bool

	// run is the command that sends the requests, in the folder within when there
	// is one, and token what it needs besides when they carry a token the tool
	// does not find by itself.
	run, within, token string
	// named refuses an entity whose name the tool cannot write, and is nil when it
	// writes every name.
	named func(entity string) error
	open  func(kit) (writer, error)
}

// tools is every tool, in the order a person is offered them.
//
// The three limits are about memory. Each of those tools keeps every request
// until the run ends, and k6 held 315 MB with 40 000 of them (2026-12-24, k6
// 2.4.0, a body of about 300 bytes). curl and JMeter read them as they send.
func tools() []Tool {
	return []Tool{
		{Name: Postman, Title: "Postman", Files: []string{postmanFile}, Most: 10_000, Window: true, open: openPostman,
			run: "newman run " + postmanFile, token: " --env-var " + TokenVariable + "=<token>"},
		{Name: Bruno, Title: "Bruno", Files: []string{brunoFolder + "/"}, Most: 10_000, Window: true, open: openBruno,
			run: "bru run", within: brunoFolder},
		{Name: Curl, Title: "curl", Files: []string{curlFile}, open: openCurl, named: printable, Results: Results,
			run: "curl --config " + curlFile},
		{Name: K6, Title: "k6", Files: []string{k6File}, Most: 100_000, open: openK6, Results: Results,
			run: "k6 run --log-format raw --console-output " + Results + " " + k6File},
		{Name: JMeter, Title: "JMeter", Files: []string{jmeterFile, jmeterList}, Window: true, open: openJMeter,
			Results: ResultsOfJMeter,
			run:     "jmeter -n -f -t " + jmeterFile + " -l " + ResultsOfJMeter},
	}
}

// Tools is every tool, in the order a person is offered them.
func Tools() []Tool { return tools() }

// Names is every tool by name.
func Names() []string {
	all := tools()
	said := make([]string, 0, len(all))
	for _, tool := range all {
		said = append(said, tool.Name)
	}
	return said
}

// Named is the tool of a name.
func Named(name string) (Tool, bool) {
	all := tools()
	at := slices.IndexFunc(all, func(tool Tool) bool { return tool.Name == name })
	if at < 0 {
		return Tool{}, false
	}
	return all[at], true
}

// Bearer is the one way of letting a request in that the requests know: a token
// in the header, read by the tool from TokenVariable when it sends them.
const Bearer = "bearer"

// TokenVariable is the environment variable the tools read the token from. The
// token itself is never asked for here and stands in no file.
const TokenVariable = "QADG_API_TOKEN"

// Methods is what a request can be sent with, the first one being what it is sent
// with when nobody says otherwise. A method without a body has nothing to carry a
// record in.
func Methods() []string { return []string{"POST", "PUT", "PATCH"} }

// Wanted is what a person asked for, as it was written.
type Wanted struct {
	Tool      string
	Addresses []string
	Method    string
	// Auth is Bearer or nothing.
	Auth     string
	Statuses response.Reading
	// Originals asks for every damaged record to be sent once more as it was.
	Originals bool
}

// Settings is what was asked for, read against the recipe.
type Settings struct {
	Tool      Tool
	To        []Address
	Method    string
	Bearer    bool
	Statuses  response.Reading
	Originals bool
}

// Asked reports whether the run writes requests at all.
func (s Settings) Asked() bool { return s.Tool.Name != "" }

// Run is the command that sends the requests, and the folder beside the data it
// is given in, empty when that is the one the data is in.
func (s Settings) Run() (within, command string) {
	if s.Bearer {
		return s.Tool.within, s.Tool.run + s.Tool.token
	}
	return s.Tool.within, s.Tool.run
}

// TokenInCommand reports whether the token goes into that command, in the place it
// marks, rather than into the environment variable the tool reads.
func (s Settings) TokenInCommand() bool { return s.Bearer && s.Tool.token != "" }

// For reads what was asked for against the recipe whose records are sent, and
// refuses what cannot be carried out. Nobody asking for requests is no refusal.
func (w Wanted) For(rec recipe.Recipe) (Settings, error) {
	if w.Tool == "" {
		return Settings{}, nil
	}
	tool, known := Named(w.Tool)
	if !known {
		return Settings{}, oneOf("this build writes no requests for "+fault.Quoted(w.Tool), Names())
	}
	method := w.Method
	if method == "" {
		method = Methods()[0]
	}
	if !slices.Contains(Methods(), method) {
		return Settings{}, oneOf("a record cannot be sent with the method "+fault.Quoted(method), Methods())
	}
	if w.Auth != "" && w.Auth != Bearer {
		return Settings{}, oneOf("the requests cannot be let in with "+fault.Quoted(w.Auth), []string{Bearer}).
			DoInstead("choose " + Bearer + ", which sends the token in " + TokenVariable + ", or leave it out")
	}
	to, err := addressesOf(w.Addresses, rec)
	if err != nil {
		return Settings{}, err
	}
	made := Settings{Tool: tool, To: to, Method: method, Bearer: w.Auth == Bearer,
		Statuses: w.Statuses, Originals: w.Originals}
	if len(made.Statuses.Accept.Spans()) == 0 {
		made.Statuses = response.UsualReading()
	}
	if err := made.namesFit(rec); err != nil {
		return Settings{}, err
	}
	return made, format.BodiesFit(rec, made.entities())
}

// namesFit refuses an entity in a request whose name the tool cannot write.
func (s Settings) namesFit(rec recipe.Recipe) error {
	if s.Tool.named == nil {
		return nil
	}
	for _, entity := range rec.Entities {
		if !format.Travels(rec, s.entities(), entity.Name) {
			continue
		}
		if err := s.Tool.named(entity.Name); err != nil {
			return err
		}
	}
	return nil
}

// oneOf refuses a name outside a closed list.
func oneOf(what string, list []string) *fault.Error {
	return fault.New(fault.Usage, what).
		DoInstead("choose from " + fault.Listed(list) + ", in small and capital letters as they stand here")
}

// entities is the entities with an address of their own.
func (s Settings) entities() []string {
	sent := make([]string, 0, len(s.To))
	for _, address := range s.To {
		sent = append(sent, address.Entity)
	}
	return sent
}

// Fits refuses a run that would have nothing to send, or more than the tool can
// be given. rows is how many records an entity has.
func (s Settings) Fits(rows func(entity string) int) error {
	total := 0
	for _, address := range s.To {
		total += rows(address.Entity)
	}
	if total == 0 {
		return fault.New(fault.Config, "there is nothing to send, because "+fault.Listed(s.entities())+
			" would have no records").DoInstead("ask for at least one record")
	}
	if s.Tool.Most > 0 && total > s.Tool.Most {
		return s.tooMany(total)
	}
	return nil
}

func (s Settings) tooMany(total int) error {
	return fault.New(fault.Config, "this run would make "+strconv.Itoa(total)+" requests, and "+s.Tool.Name+
		" keeps every one of them in memory, so this build writes it "+strconv.Itoa(s.Tool.Most)+" at the most").
		DoInstead("ask for fewer records, or write the requests for " + strings.Join(withoutLimit(), " or ") +
			", which has no such limit")
}

func withoutLimit() []string {
	var free []string
	for _, tool := range tools() {
		if tool.Most == 0 {
			free = append(free, tool.Name)
		}
	}
	return free
}

// writer writes the requests down for one tool, in the order they are sent.
type writer interface {
	add(made request.Request) error
	end() error
}

// kit is what a tool is told about the run besides the requests.
type kit struct {
	// title is what the requests are of, for the name a person reads in the tool.
	title string
	Settings
	files *store.Set
	// variables is what the address of each entity is called in the tool, so that
	// a person changes it in one place.
	variables map[string]string
}

// command is what sends the requests, for the comment at the top of a file.
func (k kit) command() string {
	_, command := k.Run()
	return command
}

// variablesOf names the address of each entity.
//
// Every one of the tools takes letters, digits and an underscore of ASCII in the
// name of a variable, and one of them takes nothing else.
func variablesOf(to []Address) map[string]string {
	named, taken := map[string]string{}, map[string]bool{}
	for _, address := range to {
		plain := "url_" + strings.Map(func(symbol rune) rune {
			switch {
			case symbol >= 'a' && symbol <= 'z', symbol >= 'A' && symbol <= 'Z', symbol >= '0' && symbol <= '9':
				return symbol
			}
			return '_'
		}, address.Entity)
		name := plain
		for again := 2; taken[strings.ToLower(name)]; again++ {
			name = plain + "_" + strconv.Itoa(again)
		}
		taken[strings.ToLower(name)] = true
		named[address.Entity] = name
	}
	return named
}
