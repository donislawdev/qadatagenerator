package cli

import (
	"flag"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/manifestjson"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// requestFlags are the flags of the two verbs that write data, for writing the
// records as requests to an application too.
type requestFlags struct {
	tool, method, auth *string
	addresses          *several
	originals          *bool
	statuses           statusFlags
	// words is what the two flags about statuses say, once they are read.
	words response.Reading
}

// several is a flag that may be given more than once, each time with one more
// value.
type several []string

func (s *several) String() string { return strings.Join(*s, " ") }

func (s *several) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func declareRequests(set *flag.FlagSet) *requestFlags {
	made := &requestFlags{
		tool: set.String("requests", "", ""), method: set.String("method", requests.Methods()[0], ""),
		auth: set.String("auth", "", ""), addresses: &several{},
		originals: set.Bool("send-original", false, ""), statuses: declareStatuses(set),
	}
	set.Var(made.addresses, "url", "")
	return made
}

// The flags that say something about requests, the one that asks for them left
// out.
var aboutRequests = []string{"url", "method", "accept", "reject", "auth", "send-original"}

var (
	toolFlagDoc = flagDoc{"--requests <tool>", []string{"--requests"},
		"Also write every record as a request to your API, for " + strings.Join(requests.Names(), ", ") +
			". Nothing is sent, the tool does that."}
	addressFlagDoc = flagDoc{"--url <address>", []string{"--url"},
		"Where the requests go, such as http://localhost:8080/customers. Repeat it as entity=address when several " +
			"entities are sent."}
	methodFlagDoc = flagDoc{"--method <name>", []string{"--method"},
		"The method of the requests: " + strings.Join(requests.Methods(), ", ") + ". Defaults to " +
			requests.Methods()[0] + "."}
	authFlagDoc = flagDoc{"--auth <how>", []string{"--auth"},
		requests.Bearer + " sends a token the tool reads from " + requests.TokenVariable +
			" when it runs. No file holds the token."}
	originalFlagDoc = flagDoc{"--send-original", []string{"--send-original"},
		"After a record your application should reject, send the same record without the damage. When that one is " +
			"accepted, the damage is what was rejected."}
)

// requestFlagDocs is what the help says about all of them.
func requestFlagDocs() []flagDoc {
	return []flagDoc{toolFlagDoc, addressFlagDoc, methodFlagDoc, authFlagDoc, originalFlagDoc,
		inRequests(acceptFlagDoc), inRequests(rejectFlagDoc)}
}

// inRequests is a flag of verify on a verb that writes requests, where what it
// says goes into them.
func inRequests(doc flagDoc) flagDoc {
	doc.what += " Goes into the requests, which check the answers."
	return doc
}

const (
	problemNoRequests        = "is about requests, and this run writes none"
	problemNoRequestsWhy     = "the run would end with success and without the requests somebody expects"
	problemNoRequestsAllowed = "it is taken together with --requests"
)

// read holds the flags against each other, before any file is looked at.
func (f *requestFlags) read(given map[string]bool) (problem, bool) {
	if *f.tool == "" {
		for _, name := range aboutRequests {
			if given[name] {
				return problem{
					what: "--" + name + " " + problemNoRequests, why: problemNoRequestsWhy,
					allowed: problemNoRequestsAllowed,
					instead: "add --requests with one of " + strings.Join(requests.Names(), ", "),
				}, true
			}
		}
		return problem{}, false
	}
	words, refusal, refused := f.statuses.reading()
	f.words = words
	return refusal, refused
}

// wanted is what the flags ask for.
func (f *requestFlags) wanted() requests.Wanted {
	return requests.Wanted{Tool: *f.tool, Addresses: *f.addresses, Method: *f.method, Auth: *f.auth,
		Statuses: f.words, Originals: *f.originals}
}

const (
	noteRequests         = "%s for %s, to be sent with"
	noteRequestsOriginal = "%s for %s, %d of them sending a damaged record once more without the damage, to be sent with"
	noteRequestsIn       = "  in %s: %s"
	noteCopies           = "the requests carry the records of your file, so whoever is given them is given that data"
	noteToken            = "the token is read from %s when the requests are sent"
	noteCompare          = "the answers will be in %s, to be compared with qadg verify %s %s"
	noteNotSent          = "%s not sent, because no address was given for it"
	noteNotSentSeveral   = "%s are not sent, because no address was given for them"
	warnSecret           = "the address for %s holds %s, which is written into the files of the requests. " +
		"Whoever has the files has it too"
	warnFalseOriginals = "--send-original changes nothing here, because the run damages nothing"
	warnUnlike         = "%s was declared %s, and it holds %s, which is not one. Such a value stays as it is, and a " +
		"request carries it as text"
)

// sayWhatIsCopied says that the requests hold the data of somebody else's file.
func sayWhatIsCopied(out *streams, asked requests.Settings) {
	if asked.Asked() {
		out.note(noteCopies)
	}
}

// sayWhatIsSent warns about what a person would want to know before the requests
// leave their machine or are sent, and says which entities reach none. damages
// says the run orders damage.
func sayWhatIsSent(out *streams, asked requests.Settings, left []string, damages bool) {
	if !asked.Asked() {
		return
	}
	switch len(left) {
	case 0:
	case 1:
		out.note(fmt.Sprintf(noteNotSent, left[0]+" is"))
	default:
		out.note(fmt.Sprintf(noteNotSentSeveral, fault.Listed(left)))
	}
	for _, address := range asked.To {
		if secret := address.SecretIn(); secret != "" {
			out.warn(fmt.Sprintf(warnSecret, address.Entity, secret))
		}
	}
	if asked.Originals && !damages {
		out.warn(warnFalseOriginals)
	}
}

// wrote is the requests a run left behind.
type wrote struct {
	dir string
	// all is how many there are, and originals how many of them send a damaged
	// record once more as it was.
	all, originals int
	damaged        bool
}

// sayHowToSend tells what to do with the requests a run wrote.
func sayHowToSend(out *streams, asked requests.Settings, made wrote) {
	if !asked.Asked() {
		return
	}
	said := fmt.Sprintf(noteRequests, counted(made.all, "request"), asked.Tool.Name)
	if made.originals > 0 {
		said = fmt.Sprintf(noteRequestsOriginal, counted(made.all, "request"), asked.Tool.Name, made.originals)
	}
	out.note(said)
	folder, command := asked.Run()
	out.note(fmt.Sprintf(noteRequestsIn, filepath.Join(made.dir, folder), command))
	if asked.Bearer {
		out.note(fmt.Sprintf(noteToken, requests.TokenVariable))
	}
	if made.damaged && asked.Tool.Results != "" {
		out.note(fmt.Sprintf(noteCompare, asked.Tool.Results, manifestjson.Name, asked.Tool.Results))
	}
}
