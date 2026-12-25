package requests

import (
	"strconv"
	"strings"
	"unicode"

	"github.com/donislawdev/qadatagenerator/internal/domain/request"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// curlFile is a configuration file of curl with every request in it.
const curlFile = "requests.curl"

// The header of the table of answers, which verify reads.
const resultsHeader = "entity,row,status,request,sent"

type curl struct {
	kit
	page *file
	some bool
}

func openCurl(of kit) (writer, error) {
	page, err := create(of.files, curlFile)
	if err != nil {
		return nil, err
	}
	made := &curl{kit: of, page: page}
	return made, made.begin()
}

// printable refuses an entity whose name curl cannot put in the table of answers.
//
// curl reads a backslash with a letter after it in what it is told to print as a
// line end or a tab, and has no way to say a backslash.
func printable(entity string) error {
	if !strings.ContainsFunc(entity, func(symbol rune) bool { return symbol == '\\' || unicode.IsControl(symbol) }) {
		return nil
	}
	return fault.New(fault.Config, "the entity "+fault.Quoted(entity)+" has a backslash or a control character in its "+
		"name, and curl cannot write that in the table of answers").
		DoInstead("rename the entity, or write the requests for another tool")
}

func (c *curl) begin() error {
	lines := []string{"# " + madeBy + "\n",
		"# Send the requests with curl 8.3 or newer, in the folder this file is in: " + c.command() + "\n",
		"# The answers go to " + Results + ", which every run writes again from the beginning. Compare that\n",
		"# file with the manifest. What the application sends back is printed.\n"}
	if c.Bearer {
		lines = append(lines, "# The token is read from the environment variable "+TokenVariable+".\n",
			"variable = \"%"+TokenVariable+"\"\n")
	}
	for _, address := range c.To {
		lines = append(lines, "variable = "+inConfig(c.variables[address.Entity]+"="+address.URL)+"\n")
	}
	return c.page.put(lines...)
}

func (c *curl) add(made request.Request) error {
	before, results := "\nnext\n", "%output{>>"+Results+"}"
	if !c.some {
		before, c.some = "\n", true
		// The first request starts the table again and writes its header.
		results = "%output{" + Results + "}" + resultsHeader + "\n%output{>>" + Results + "}"
	}
	lines := []string{before, "# ", made.Name(), "\n",
		"silent\nshow-error\ngloboff\n",
		"expand-url = \"{{", c.variables[made.Records[0].Entity], "}}\"\n",
		"request = \"", c.Method, "\"\n",
		"header = \"Content-Type: ", made.Type, "\"\n"}
	if c.Bearer {
		lines = append(lines, "expand-header = \"Authorization: Bearer {{", TokenVariable, "}}\"\n")
	}
	lines = append(lines, "data-raw = ", inConfig(string(made.Body)), "\n",
		"write-out = ", inConfig(results+c.answers(made)), "\n")
	return c.page.put(lines...)
}

// answers is the lines curl adds to the table once a request is answered, one for
// every record it carried.
func (c *curl) answers(made request.Request) string {
	sent := ""
	if made.Original {
		sent = wantOriginal
	}
	var built strings.Builder
	for _, rows := range made.Records {
		// The one character with a meaning in what curl prints is doubled.
		entity := strings.ReplaceAll(inCSV(rows.Entity), "%", "%%")
		for row := rows.From; row <= rows.To; row++ {
			built.WriteString(entity + "," + strconv.Itoa(row) + ",%{http_code}," + strconv.Itoa(made.Number) +
				"," + sent + "\n")
		}
	}
	return built.String()
}

func (c *curl) end() error { return c.page.close() }

// inConfig is a text in double quotes in a configuration file of curl.
var configEscapes = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`)

func inConfig(text string) string { return `"` + configEscapes.Replace(text) + `"` }
