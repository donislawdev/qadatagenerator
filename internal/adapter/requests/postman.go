package requests

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
)

// postmanFile is one collection, for Postman and for Newman, which runs it from
// the command line.
const postmanFile = "requests.postman_collection.json"

const postmanSchema = "https://schema.getpostman.com/json/collection/v2.1.0/collection.json"

// The parts of a collection, version 2.1.0.
type (
	postmanItem struct {
		Name    string         `json:"name"`
		Event   []postmanEvent `json:"event"`
		Request postmanRequest `json:"request"`
	}
	postmanEvent struct {
		Listen string        `json:"listen"`
		Script postmanScript `json:"script"`
	}
	postmanScript struct {
		Type string   `json:"type"`
		Exec []string `json:"exec"`
	}
	postmanRequest struct {
		Method      string          `json:"method"`
		Header      []postmanHeader `json:"header"`
		Body        postmanBody     `json:"body"`
		URL         string          `json:"url"`
		Description string          `json:"description"`
	}
	postmanHeader struct {
		Key   string `json:"key"`
		Value string `json:"value"`
	}
	postmanBody struct {
		Mode string `json:"mode"`
		Raw  string `json:"raw"`
	}
)

type postman struct {
	kit
	page *file
	some bool
}

func openPostman(of kit) (writer, error) {
	page, err := create(of.files, postmanFile)
	if err != nil {
		return nil, err
	}
	made := &postman{kit: of, page: page}
	return made, made.begin()
}

func (p *postman) begin() error {
	about := madeBy + " Every request checks its own answer. Run them all with the collection runner, or with " +
		"newman run " + postmanFile + " in the folder this file is in."
	if p.Bearer {
		about += " The token is the variable " + TokenVariable + ", which has to be given a value before the " +
			"requests are sent."
	}
	info := map[string]string{"name": p.title, "description": about, "schema": postmanSchema}
	variables := make([]map[string]string, 0, len(p.To))
	for _, address := range p.To {
		variables = append(variables, map[string]string{"key": p.variables[address.Entity], "value": address.URL})
	}
	check := []postmanEvent{{Listen: "test", Script: script(postmanCheck(p.Statuses))}}
	return p.page.put("{\"info\":", marshal(info), ",\n\"variable\":", marshal(variables),
		",\n\"event\":", marshal(check),
		// A redirect followed is answered by the page it leads to, which is
		// often one for signing in and answers 200.
		",\n\"protocolProfileBehavior\":{\"followRedirects\":false},\n\"item\":[")
}

func script(text string) postmanScript {
	return postmanScript{Type: "text/javascript", Exec: strings.Split(strings.TrimSuffix(text, "\n"), "\n")}
}

func (p *postman) add(made request.Request) error {
	headers := []postmanHeader{{Key: "Content-Type", Value: made.Type}}
	if p.Bearer {
		headers = append(headers, postmanHeader{Key: "Authorization", Value: "Bearer {{" + TokenVariable + "}}"})
	}
	item := postmanItem{
		Name: made.Name(),
		Event: []postmanEvent{{Listen: "prerequest",
			Script: script("pm.variables.set('" + wantVariable + "', '" + wanted(made) + "')")}},
		Request: postmanRequest{Method: p.Method, Header: headers, URL: "{{" + p.variables[made.Records[0].Entity] + "}}",
			Body: postmanBody{Mode: "raw", Raw: unbraced(made.Body)}, Description: said(made)},
	}
	before := ",\n"
	if !p.some {
		before, p.some = "\n", true
	}
	return p.page.put(before, marshal(item))
}

func (p *postman) end() error {
	if err := p.page.put("\n]}\n"); err != nil {
		return err
	}
	return p.page.close()
}

// The variables the requests of a collection hand on to the check after them, and
// from one check to the next.
const (
	wantVariable = "qadg_want"
	lastVariable = "qadg_last"
)

// wantOriginal is what the check of a record sent again as it was is told, since
// that one depends on the answer to the request before it.
const wantOriginal = "original"

func wanted(made request.Request) string {
	if made.Original {
		return wantOriginal
	}
	return string(made.Want())
}

// postmanCheck is the check the collection runs after every request.
//
// A request nobody made here has no word about what to expect, and is left alone:
// a person adds one of their own to a collection, for signing in for example.
func postmanCheck(statuses response.Reading) string {
	return strings.NewReplacer("@WANT@", wantVariable, "@LAST@", lastVariable, "@MEANINGS@", meaningsInJS(),
		"@ACCEPT@", spans(statuses.Accept), "@REJECT@", spans(statuses.Reject)).Replace(postmanScriptText)
}

// postmanScriptText tells what came back from what should have.
//
// A damaged record that was accepted is in the application already, and the check
// after it has failed for that. The same record without its damage is then not
// judged, or one fault would be counted twice.
const postmanScriptText = `const want = pm.variables.get('@WANT@')
pm.variables.unset('@WANT@')
const within = (code, spans) => spans.some(([from, to]) => code >= from && code <= to)
const code = pm.response.code
const accepted = within(code, @ACCEPT@)
const rejected = within(code, @REJECT@)
const meanings = @MEANINGS@
const meaning = accepted || rejected ? undefined : meanings.find(([from, to]) => code >= from && code <= to)
const does = accepted ? 'accepts it' : rejected ? 'rejects it' : 'does neither'
const got = 'the answer is ' + code + ', which ' + does + (meaning ? '. ' + meaning[2] : '')
const check = (name, right) => pm.test(name, () => pm.expect(right, got).to.equal(true))
if (want === 'accepted') check('the application accepts it', accepted)
if (want === 'rejected') check('the application rejects it', rejected)
if (want === 'either') check('the application accepts or rejects it', accepted || rejected)
if (want === 'original' && pm.variables.get('@LAST@') !== 'accepted') {
  check('the application accepts the record without the damage, so the damage is what it rejected', accepted)
}
if (want) pm.variables.set('@LAST@', accepted ? 'accepted' : 'other')
`

// meaningsInJS is what an answer that neither accepts nor rejects usually means.
func meaningsInJS() string {
	var rows [][3]any
	for _, meaning := range response.Meanings() {
		rows = append(rows, [3]any{meaning.From, meaning.To, meaning.Said})
	}
	return marshal(rows)
}
