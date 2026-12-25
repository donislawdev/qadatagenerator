package cli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/openapi"
	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/draft"
)

// recipeWith writes a recipe for the body of one operation of an API, once its
// arguments have been read (DEC-405).
//
// # What goes where
//
// The recipe is the data of this verb, so it goes to standard output and
// nothing else does: qadg recipe openapi.yaml > recipe.yaml leaves a recipe
// and no word about it. What the API would refuse, what was left out and the
// command to run next go to the log.
func recipeWith(out *streams, given parsed[*recipeFlags]) int {
	if len(given.rest) != 1 {
		return usage(out, problem{
			what: problemRecipeArguments, why: problemRecipeArgumentsWhy,
			allowed: problemRecipeArgumentsAllowed, instead: problemRecipeArgumentsDo,
		})
	}
	document, code, stop := describedAPI(out, given.rest[0])
	if stop {
		return code
	}
	operation, err := draft.Choose(document, *given.own.operation)
	if err != nil {
		return fail(out, err)
	}
	made, err := draft.Write(draft.Order{Document: document, Operation: operation, Locale: *given.own.locale})
	if err != nil {
		return fail(out, err)
	}
	out.emit(strings.TrimSuffix(made.Text, "\n"))
	sayDrafted(out, made)
	return finish(out, codeOK)
}

// recipeFlags are the flags recipe takes beside the flags of the tool.
type recipeFlags struct {
	operation, locale *string
}

func declareRecipe(set *flag.FlagSet) *recipeFlags {
	return &recipeFlags{operation: set.String("operation", "", ""), locale: set.String("locale", "", "")}
}

// describedAPI reads the description from a file, or from standard input when
// the argument is -. stop says the run already ended, with the code beside it.
func describedAPI(out *streams, path string) (*openapi.Document, int, bool) {
	if path == standardInput && out.in != nil {
		document, err := openapi.ReadFrom(problemRecipeInputNamed, out.in)
		return readOr(out, document, err)
	}
	if isAddress(path) {
		return nil, usage(out, problem{
			what: problemRecipeFromNetwork, why: problemRecipeFromNetworkWhy,
			allowed: problemRecipeArgumentsAllowed, instead: problemRecipeFromNetworkDo,
		}), true
	}
	document, err := openapi.ReadFile(path)
	return readOr(out, document, err)
}

func readOr(out *streams, document *openapi.Document, err error) (*openapi.Document, int, bool) {
	if err != nil {
		return nil, fail(out, err), true
	}
	return document, 0, false
}

// isAddress reports an argument that is an address on the web. The description
// of an API is most often found under one, so this is the first thing a person
// tries, and the message of the system about it speaks of a file name.
func isAddress(path string) bool {
	path = strings.ToLower(path)
	return strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "http://")
}

// sayDrafted says what to know about the recipe and what to do with it.
func sayDrafted(out *streams, made draft.Draft) {
	for _, warning := range made.Warnings() {
		out.warn(warning)
	}
	for _, note := range made.Notes() {
		out.note(note)
	}
	next := noteDrafted
	if made.List {
		next = noteDraftedList
	}
	out.note(fmt.Sprintf(next, made.Size()))
	out.note("  " + commandFor(made))
}

// commandFor is the line that turns the recipe into data and into requests to
// the API it was made for.
func commandFor(made draft.Draft) string {
	line := commandline.New(commandline.Generate).Argument(noteDraftedFile).Flag(commandline.Out, noteDraftedFolder)
	if made.List {
		return line.String()
	}
	line.Flag(commandline.Requests, requests.Curl).Flag(commandline.URL, made.Send.Address)
	if made.Send.Method != requests.Methods()[0] {
		line.Flag(commandline.Method, made.Send.Method)
	}
	if made.Send.Auth == openapi.Bearer {
		line.Flag(commandline.Auth, requests.Bearer)
	}
	return line.String()
}

const (
	noteDrafted       = "a recipe with %s. Save it to a file, look it over, and make the data and the requests with"
	noteDraftedList   = "a recipe with %s. Save it to a file, look it over, and make the data with"
	noteDraftedFile   = "recipe.yaml"
	noteDraftedFolder = "data"

	problemRecipeArguments        = "recipe needs exactly one description of an API to read"
	problemRecipeArgumentsWhy     = "it makes the recipe from that file, for one operation at a time"
	problemRecipeArgumentsAllowed = "one path to a file in OpenAPI 3, or - to read it from standard input"
	problemRecipeArgumentsDo      = "qadg recipe openapi.yaml --operation createCustomer"

	problemRecipeFromNetwork    = "recipe reads a file, and this is an address on the web"
	problemRecipeFromNetworkWhy = "qadg makes no connections, so it cannot fetch the description"
	problemRecipeFromNetworkDo  = "save the description to a file first and give the path to it"

	problemRecipeInputNamed = "standard input"
)
