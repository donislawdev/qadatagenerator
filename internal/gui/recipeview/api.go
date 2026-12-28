package recipeview

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"fyne.io/fyne/v2"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/openapi"
	"github.com/donislawdev/qadatagenerator/internal/adapter/recipefile"
	"github.com/donislawdev/qadatagenerator/internal/adapter/values"
	"github.com/donislawdev/qadatagenerator/internal/draft"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// A recipe made from the description of an API (DEC-405).
//
// # Three ways in and one way on
//
// The button on the empty screen is how a person finds out that this can be
// done. Open and a file dropped on the window take a description as well. All
// three end in one question: which operation, and where the data comes from.
//
// # Why the recipe arrives as one never saved
//
// The file that was opened is somebody's description, and Save must not write a
// recipe into it.

// API is a description that was read, with the operations a recipe can be made
// for. They are worked out where the file is read, because a large API has
// hundreds and the thread that draws must not wait for them.
type API struct {
	document *openapi.Document
	usable   []openapi.Operation
}

// Describes is the API a document describes.
func Describes(document *openapi.Document) API {
	usable := document.Usable()
	// The list shows a heading where the group changes, so a group stands in one
	// piece, and the groups in the order the file begins them.
	first := map[string]int{}
	for at, one := range usable {
		if _, met := first[groupOf(one.Path)]; !met {
			first[groupOf(one.Path)] = at
		}
	}
	slices.SortStableFunc(usable, func(a, b openapi.Operation) int {
		return first[groupOf(a.Path)] - first[groupOf(b.Path)]
	})
	return API{document: document, usable: usable}
}

// findAPI reads a file that may be the description of an API.
func findAPI(path string) (API, bool, error) {
	document, found, err := openapi.Find(path)
	if !found || err != nil {
		return API{}, found, err
	}
	return Describes(document), true, nil
}

// apiQuestion is what is asked about a description before a recipe is made.
type apiQuestion struct {
	about             API
	operation, locale *parts.Select
	form              fyne.CanvasObject
}

// askAbout builds the question. The first operation is chosen, so that the main
// answer works at once.
func askAbout(text i18n.Catalogue, about API) *apiQuestion {
	q := &apiQuestion{about: about, operation: parts.NewSelect(nil, nil), locale: parts.NewSelect(values.Locales(), nil)}
	choices := choicesOf(about.usable)
	// Named by whoever described the API, so the question decides how wide it is.
	q.operation.AtMost(palette.QuestionWidth)
	q.operation.SetChoices(choices, parts.PanelWords{
		Prompt: text.T(i18n.APISearch), Counted: text.T(i18n.APICounted), Matches: text.T(i18n.QuickPickMatches),
		Enter: text.T(i18n.QuickPickEnter), Nothing: text.T(i18n.APINothing),
	})
	if len(choices) > 0 {
		q.operation.SetSelected(choices[0].Value)
	}
	q.locale.SetSelected(draft.DefaultLocale)
	q.form = paint.Column(palette.NameStepRelated,
		paint.FieldLabel(text.T(i18n.APIOperation), q.operation.OnScreen()),
		paint.FieldLabel(text.T(i18n.TakeSettingLocale), q.locale.OnScreen()))
	return q
}

// choicesOf is the operations as the list shows them: the identifier with the
// address beside it, or the address alone. The list goes by what it shows, so a
// name that is there already gives way to the address, and then to a number.
func choicesOf(usable []openapi.Operation) []parts.Choice {
	choices := make([]parts.Choice, 0, len(usable))
	taken := map[string]bool{}
	for at, one := range usable {
		name, address := fault.Named(one.Name()), fault.Named(one.Address())
		if taken[name] {
			name = address
		}
		if taken[name] {
			name = fmt.Sprintf("%s (%d)", address, at+1)
		}
		taken[name] = true
		choice := parts.Choice{Value: name, Group: groupOf(one.Path)}
		if name != address {
			choice.Detail = address
		}
		choices = append(choices, choice)
	}
	return choices
}

// groupOf is the heading an operation stands under: the first word of its path
// that is not a version or a part a request fills in.
func groupOf(path string) string {
	for part := range strings.SplitSeq(path, "/") {
		version := len(part) > 1 && part[0] == 'v' && part[1] >= '0' && part[1] <= '9'
		if part != "" && part != "api" && !version && !strings.Contains(part, "{") {
			return fault.Named(part)
		}
	}
	return "/"
}

// order is what was chosen, by where it stands in the list.
func (q *apiQuestion) order() (draft.Order, bool) {
	at := q.operation.SelectedIndex()
	if at < 0 || at >= len(q.about.usable) {
		return draft.Order{}, false
	}
	return draft.Order{Document: q.about.document, Operation: q.about.usable[at], Locale: q.locale.Selected}, true
}

// APIQuestion is the question asked about a description, built without a
// window, which is how the catalogue of controls shows it.
func APIQuestion(text i18n.Catalogue, about API) *parts.Question {
	return parts.NewQuestionAbout(apiSentence(text, about), askAbout(text, about).form, apiReplies(text, nil)...)
}

func apiSentence(text i18n.Catalogue, about API) string {
	return fmt.Sprintf(text.T(i18n.APIWhich), fault.Named(filepath.Base(about.document.Name())))
}

func apiReplies(text i18n.Catalogue, agreed func()) []parts.Reply {
	return []parts.Reply{{Words: text.T(i18n.ToolkitCancel)}, {Words: text.T(i18n.APIMake), Do: agreed}}
}

// buildAPI makes the button of the empty screen, once, for the reason the
// buttons of the examples are.
func (v *View) buildAPI() {
	v.fromAPI = parts.NewButton(v.text.T(i18n.APIOpen), v.file.chooseAPI)
	v.fromAPI.ShowIcon(paint.IconCode)
}

// apiOffer is what the empty screen says about it: what it does, and the button.
func (v *View) apiOffer() fyne.CanvasObject {
	return paint.Column(palette.NameStepTight,
		paint.Caption(v.text.T(i18n.APIHeading)),
		paint.Paragraph(v.text.T(i18n.APISays)),
		paint.Lead(v.fromAPI.OnScreen(), paint.Spacer()))
}

// chooseAPI asks for the file of a description. A file chosen here that is
// something else is refused rather than opened as a recipe.
func (f *recipeFile) chooseAPI() {
	if f.busy() {
		return
	}
	f.picker.Pick(pick.Ask{Kind: pick.File, Title: f.text.T(i18n.PickAPITitle),
		Sorts: []pick.Sort{pick.Descriptions(f.text)}, In: f.besideTheFile()}, func(path string, err error) {
		switch {
		case err != nil:
			f.tell(i18n.RecipeNotOpened, fault.Says(err))
		case path != "":
			f.openAPI(path)
		}
	})
}

func (f *recipeFile) openAPI(path string) {
	f.away(path, i18n.RecipeNotOpened, func() (func(), error) {
		document, err := openapi.ReadFile(path)
		if err != nil {
			return nil, err
		}
		about := Describes(document)
		return func() { f.askOperation(about, f.orKeep) }, nil
	})
}

// askOperation asks which operation the recipe is for. place puts the recipe in
// the field once whatever is there may go.
func (f *recipeFile) askOperation(about API, place func(put func())) {
	if f.busy() {
		return
	}
	if len(about.usable) == 0 {
		// The refusal the command line gives, which names what the API takes.
		_, err := draft.Choose(about.document, "")
		f.tell(i18n.APINotMade, fault.Says(err))
		return
	}
	question := askAbout(f.text, about)
	f.choosing = question
	f.asking.AskAbout(f.text.T(i18n.APITitle), apiSentence(f.text, about), question.form,
		apiReplies(f.text, func() {
			if order, chosen := question.order(); chosen {
				f.makeFrom(order, place)
			}
		})...)
}

// makeFrom writes the recipe off the thread that draws, because a body may
// unfold into thousands of properties and values are tried for each of them.
func (f *recipeFile) makeFrom(order draft.Order, place func(put func())) {
	f.away(order.Document.Name(), i18n.APINotMade, func() (func(), error) {
		made, err := draft.Write(order)
		return func() { place(func() { f.drafted(made) }) }, err
	})
}

// drafted puts a recipe made from a description in the field, as one that is in
// no file, and says what to know about it.
func (f *recipeFile) drafted(made draft.Draft) {
	f.put(recipefile.Opened{}, made.Text)
	f.sends(made)
	if advice := append(made.Warnings(), made.Notes()...); len(advice) > 0 {
		for at := range advice {
			advice[at] = fault.Sentence(advice[at])
		}
		f.tell(i18n.APIAdvice, strings.Join(advice, "\n\n"))
	}
}

// sendTo fills in where the records go and how, which the description says. The
// tool stays as it was, so nothing is written that nobody asked for.
func (v *View) sendTo(made draft.Draft) {
	if !made.List {
		v.goes.sends.Fill(made.Entity, made.Send.Address, made.Send.Method, made.Send.Auth == openapi.Bearer)
	}
}
