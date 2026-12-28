package parts

import "fyne.io/fyne/v2"

// Asking is the one question a screen has open over its window, kept so that a
// test can answer it the way a person would. A screen with no window behind it
// asks without showing anything, which is how its questions are answered in a
// test and how a picture of the screen is taken without a dialog in it.
//
// # Why one type for every screen that asks
//
// Each answer lets go of the question before it is carried out, because an
// answer may ask a question of its own, and a question let go of afterwards
// would be the new one. The recipe screen and the Damage a file screen both
// ask, and written twice the letting go would one day be right in only one of
// them.
//
// # Why a value and not a constructor named New
//
// It draws nothing of its own. What it shows is a Question, which the
// catalogue of controls shows already, and the catalogue counts every New of
// this package that hands back a pointer as a control to show. A value is what
// Handover, the other type here that draws nothing, is as well.
type Asking struct {
	window fyne.Window
	open   *Question
}

// AskingOver asks over window, which may be nothing.
func AskingOver(window fyne.Window) Asking { return Asking{window: window} }

// Ask puts a question over the window under a title, the way out first and the
// main answer last, as NewQuestion takes them.
func (a *Asking) Ask(title, sentence string, replies ...Reply) {
	a.AskAbout(title, sentence, nil, replies...)
}

// AskAbout is Ask with something to choose or fill in between the sentence and
// the answers.
func (a *Asking) AskAbout(title, sentence string, body fyne.CanvasObject, replies ...Reply) {
	for at, reply := range replies {
		do := reply.Do
		replies[at].Do = func() {
			a.open = nil
			if do != nil {
				do()
			}
		}
	}
	a.open = NewQuestionAbout(sentence, body, replies...)
	if a.window != nil {
		a.open.Show(a.window, title)
	}
}

// Open is the question waiting for an answer, or nothing.
func (a *Asking) Open() *Question { return a.open }
