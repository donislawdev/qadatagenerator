package quickview

import "github.com/donislawdev/qadatagenerator/internal/gui/parts"

// copied is the clipboard of this screen and the control saying that it filled
// it.
type copied struct {
	// clipboard is where a value goes when somebody presses Copy, or nil for a
	// screen that is drawn rather than used.
	clipboard parts.Clipboard
	// by is the control saying it filled the clipboard, nil for none.
	by confirmer
}

// confirmer is a control that can say for a while that it filled the
// clipboard, and stop saying it.
type confirmer interface {
	Confirm()
	Settle()
}

// put puts these words in the clipboard, and lets the control that asked for it
// say so.
//
// Saying so is not decoration. A clipboard cannot be seen, so a button that
// silently succeeded and a button that silently did nothing look the same.
func (c *copied) put(words string, by confirmer) {
	if c.clipboard == nil {
		return
	}
	c.clipboard.SetContent(words)
	c.saysSo(by)
}

// saysSo lets the control that filled the clipboard say so, and stops the
// one that said it before.
//
// 🔴 One at a time, as it was when the words stood beside the buttons: the
// values and the command line are different things, and two controls saying
// they filled the clipboard would say it holds both, when it holds whichever
// was copied last.
func (c *copied) saysSo(next confirmer) {
	if c.by != nil && c.by != next {
		c.by.Settle()
	}
	next.Confirm()
	c.by = next
}

// forget stops whichever control is saying it filled the clipboard, which
// is what a new set of values means: the clipboard no longer holds what is on
// screen.
func (c *copied) forget() {
	if c.by != nil {
		c.by.Settle()
		c.by = nil
	}
}

// putInClipboard copies every value on the screen, which is what Copy all does.
func (v *View) putInClipboard() {
	if len(v.values) > 0 {
		v.copied.put(v.Value(), v.copy)
	}
}
