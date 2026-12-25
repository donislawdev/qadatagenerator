package requests_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"

	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
)

// sent is one request as the file of a tool says it. Each reader below takes it
// out of the file by the rules of that tool, and by none of the code that wrote
// it.
type sent struct {
	name, address, method, contentType, token, body string
}

var readers = map[string]func(t *testing.T, dir string) []sent{
	requests.Postman: readPostman, requests.Bruno: readBruno, requests.Curl: readCurl,
	requests.K6: readK6, requests.JMeter: readJMeter,
}

func fileOf(t *testing.T, elements ...string) string {
	t.Helper()
	held, err := os.ReadFile(filepath.Join(elements...))
	if err != nil {
		t.Fatal(err)
	}
	return string(held)
}

func decoded(t *testing.T, what, text string, into any) {
	t.Helper()
	reader := json.NewDecoder(strings.NewReader(text))
	reader.UseNumber()
	if err := reader.Decode(into); err != nil {
		t.Fatalf("%s is not JSON: %v\n%.300s", what, err, text)
	}
}

// filled puts the values of the variables where the tool puts them: whatever
// stands between two pairs of braces is a name. Nothing is put for a name nobody
// gave a value, because a tool that keeps such a name today may have a function
// under it tomorrow.
func filled(text string, variables map[string]string) string {
	var built strings.Builder
	for {
		before, after, open := strings.Cut(text, "{{")
		built.WriteString(before)
		if !open {
			return built.String()
		}
		name, rest, closed := strings.Cut(after, "}}")
		if !closed {
			built.WriteString("{{" + after)
			return built.String()
		}
		built.WriteString(variables[strings.TrimSpace(name)])
		text = rest
	}
}

func readPostman(t *testing.T, dir string) []sent {
	t.Helper()
	var held struct {
		Info     struct{ Name, Schema string }
		Variable []struct{ Key, Value string }
		Item     []struct {
			Name    string
			Request struct {
				Method, URL string
				Header      []struct{ Key, Value string }
				Body        struct{ Mode, Raw string }
			}
		}
	}
	decoded(t, "the collection", fileOf(t, dir, "requests.postman_collection.json"), &held)
	if held.Info.Name == "" || !strings.HasSuffix(held.Info.Schema, "/v2.1.0/collection.json") {
		t.Errorf("the collection calls itself %+v", held.Info)
	}
	variables := map[string]string{requests.TokenVariable: "the token"}
	for _, one := range held.Variable {
		variables[one.Key] = one.Value
	}
	var all []sent
	for _, item := range held.Item {
		one := sent{name: item.Name, address: filled(item.Request.URL, variables), method: item.Request.Method,
			body: filled(item.Request.Body.Raw, variables)}
		for _, header := range item.Request.Header {
			one.take(header.Key, filled(header.Value, variables))
		}
		all = append(all, one)
	}
	return all
}

func (s *sent) take(header, value string) {
	switch header {
	case "Content-Type":
		s.contentType = value
	case "Authorization":
		s.token = value
	}
}

type brunoVariables []struct{ Name, Value string }

func readBruno(t *testing.T, dir string) []sent {
	t.Helper()
	folder := filepath.Join(dir, "requests-bruno")
	var collection struct {
		Request struct {
			Auth      struct{ Type, Token string }
			Variables brunoVariables
		}
	}
	yamlOf(t, fileOf(t, folder, "opencollection.yml"), &collection)
	variables := map[string]string{"process.env." + requests.TokenVariable: "the token"}
	for _, one := range collection.Request.Variables {
		variables[one.Name] = one.Value
	}
	names, err := filepath.Glob(filepath.Join(folder, "0*.yml"))
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(names)
	var all []sent
	for _, name := range names {
		var held struct {
			Info struct{ Name string }
			HTTP struct {
				Method, URL, Auth string
				Headers           brunoVariables
				Body              struct {
					Type string
					Data any
				}
			}
		}
		yamlOf(t, fileOf(t, name), &held)
		one := sent{name: held.Info.Name, address: filled(held.HTTP.URL, variables), method: held.HTTP.Method}
		for _, header := range held.HTTP.Headers {
			one.take(header.Name, header.Value)
		}
		switch body := held.HTTP.Body.Data.(type) {
		case string:
			one.body = filled(body, variables)
			if one.contentType == "application/json" && !json.Valid([]byte(one.body)) {
				// Bruno takes such a text for a value and sends it in quotes.
				one.body = strconv.Quote(one.body)
			}
		case []any:
			beside, _ := body[0].(map[string]any)["filePath"].(string)
			one.body = fileOf(t, folder, beside)
		default:
			t.Fatalf("%s has the body %#v", name, held.HTTP.Body)
		}
		if held.HTTP.Auth == "inherit" && collection.Request.Auth.Type == "bearer" {
			one.token = "Bearer " + filled(collection.Request.Auth.Token, variables)
		}
		all = append(all, one)
	}
	return all
}

func yamlOf(t *testing.T, text string, into any) {
	t.Helper()
	if err := yaml.Unmarshal([]byte(text), into); err != nil {
		t.Fatalf("not YAML: %v\n%.300s", err, text)
	}
}

// readCurl reads a configuration file by the rules in the manual of curl: a line
// is a name and a value, a value in quotes knows six escapes, and next begins
// another request.
func readCurl(t *testing.T, dir string) []sent {
	t.Helper()
	variables := map[string]string{}
	all := []sent{{}}
	named := []string{""}
	for _, line := range strings.Split(fileOf(t, dir, "requests.curl"), "\n") {
		if said, comment := strings.CutPrefix(line, "# "); comment {
			named = append(named, said)
			continue
		}
		option, written, _ := strings.Cut(line, " = ")
		value := curlValue(t, written)
		at := &all[len(all)-1]
		switch option {
		case "next":
			all = append(all, sent{})
		case "variable":
			if name, imported := strings.CutPrefix(value, "%"); imported {
				variables[name] = "the token"
				continue
			}
			name, address, _ := strings.Cut(value, "=")
			variables[name] = address
		case "expand-url":
			at.address, at.name = filled(value, variables), named[len(named)-1]
		case "request":
			at.method = value
		case "header", "expand-header":
			if option == "expand-header" {
				value = filled(value, variables)
			}
			name, said, _ := strings.Cut(value, ": ")
			at.take(name, said)
		case "data-raw":
			at.body = value
		case "write-out", "silent", "show-error", "globoff", "":
		default:
			t.Fatalf("curl has no option %q", option)
		}
	}
	return all
}

func curlValue(t *testing.T, written string) string {
	t.Helper()
	if written == "" {
		return ""
	}
	if len(written) < 2 || written[0] != '"' || written[len(written)-1] != '"' {
		t.Fatalf("a value of curl is not in quotes: %.200s", written)
	}
	var built strings.Builder
	inside := written[1 : len(written)-1]
	for at := 0; at < len(inside); at++ {
		if inside[at] == '"' {
			t.Fatalf("a value of curl ends early: %.200s", written)
		}
		if inside[at] != '\\' {
			built.WriteByte(inside[at])
			continue
		}
		at++
		if known := strings.IndexByte("tnrv", inside[at]); known >= 0 {
			built.WriteByte("\t\n\r\v"[known])
			continue
		}
		built.WriteByte(inside[at])
	}
	return built.String()
}

// readK6 reads the lists of the script, which are JavaScript and JSON at once.
func readK6(t *testing.T, dir string) []sent {
	t.Helper()
	script := fileOf(t, dir, "requests.k6.js")
	_, listed, _ := strings.Cut(script, "const addresses = new Map(")
	listed, _, _ = strings.Cut(listed, ")\n")
	var pairs [][2]string
	decoded(t, "the list of addresses", listed, &pairs)
	addresses := map[string]string{}
	for _, pair := range pairs {
		addresses[pair[0]] = pair[1]
	}
	_, method, _ := strings.Cut(script, "http.request('")
	method, _, _ = strings.Cut(method, "'")
	token := ""
	if strings.Contains(script, "Authorization: 'Bearer ' + __ENV."+requests.TokenVariable) {
		token = "Bearer the token"
	}
	_, body, _ := strings.Cut(script, "const requests = [\n")
	body, _, _ = strings.Cut(body, "\n]\n")
	var all []sent
	for _, line := range strings.Split(body, "\n") {
		var row []any
		decoded(t, "a request of k6", strings.TrimSuffix(strings.TrimSpace(line), ","), &row)
		entity := row[0].([]any)[0].([]any)[0].(string)
		all = append(all, sent{address: addresses[entity], method: method, contentType: row[1].(string), token: token,
			body: row[3].(string)})
	}
	return all
}

func readJMeter(t *testing.T, dir string) []sent {
	t.Helper()
	plan := fileOf(t, dir, "requests.jmx")
	texts := map[string][]string{}
	reader, open := xml.NewDecoder(strings.NewReader(plan)), ""
	for {
		token, err := reader.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("the plan is not XML: %v", err)
		}
		switch part := token.(type) {
		case xml.StartElement:
			open = ""
			for _, attribute := range part.Attr {
				if attribute.Name.Local == "name" {
					open = attribute.Value
				}
			}
		case xml.CharData:
			texts[open] = append(texts[open], strings.TrimSpace(string(part)))
			open = ""
		}
	}
	variables := map[string]string{}
	for at, name := range texts["Argument.name"] {
		variables[name] = texts["Argument.value"][at]
	}
	token := ""
	if slices.Contains(texts["Header.value"], "Bearer ${__groovy(System.getenv('"+requests.TokenVariable+"'))}") {
		token = "Bearer the token"
	}
	list := csv.NewReader(strings.NewReader(strings.ReplaceAll(fileOf(t, dir, "requests.jmeter.tsv"), `"`, "\x01")))
	list.Comma = '\t'
	list.FieldsPerRecord = len(strings.Split(texts["variableNames"][0], ","))
	rows, err := list.ReadAll()
	if err != nil {
		t.Fatalf("the list is not a table: %v", err)
	}
	var all []sent
	for _, row := range rows {
		for at := range row {
			row[at] = strings.ReplaceAll(row[at], "\x01", `"`)
		}
		all = append(all, sent{name: row[0], address: variables[row[1]], contentType: row[2], token: token, body: row[4],
			method: texts["HTTPSampler.method"][0]})
	}
	return all
}

// meaning is a body the way an application understands it: the value, when it is
// JSON, and otherwise the bytes. Two tools may write one text with different
// escapes.
func meaning(body string) string {
	var held any
	reader := json.NewDecoder(strings.NewReader(body))
	reader.UseNumber()
	if err := reader.Decode(&held); err != nil {
		return "not JSON: " + strings.ReplaceAll(body, `{\`+"u007b", "{{")
	}
	var page bytes.Buffer
	_ = json.NewEncoder(&page).Encode(held)
	return page.String()
}
