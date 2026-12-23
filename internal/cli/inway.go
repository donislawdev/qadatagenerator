package cli

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// sayWhatIsInTheWay is the end of a dry run of either verb that writes files:
// which of the files a real run writes already stand in its directory, and what
// that run would do about them (B-444).
//
// The disk is asked the question the writer asks when it takes each name
// (store.FilesThere), so this line and the refusal a real run would end with
// cannot disagree about what is there. The files are named as paths, joined the
// way the refusal joins them, so the two read as one statement about one file.
//
// # Why the exit code stays nought
//
// A dry run ends with nought when the recipe and the flags can be carried out.
// What stands in a directory belongs to the moment the question is asked rather
// than to the command, and ending with another code would change what an
// existing pipeline sees, which is a change to the contract in docs/09. So it
// is said rather than refused.
//
// # Why one case is a warning and the other a note
//
// Without --overwrite the run that follows would stop, so the line is a warning
// and --quiet does not hide it. With the flag the run does what it was asked
// to, and the line is a note: it names files somebody chose to replace.
func sayWhatIsInTheWay(out *streams, dir string, names []string, overwrite bool) {
	there := store.FilesThere(dir, names)
	if len(there) == 0 {
		return
	}
	paths := make([]string, 0, len(there))
	for _, name := range there {
		paths = append(paths, filepath.Join(dir, name))
	}
	if overwrite {
		out.note(fmt.Sprintf(noteInTheWayReplaced, fault.Listed(paths)))
		return
	}
	out.warn(fmt.Sprintf(warnInTheWay, fault.Listed(paths)))
}

// takenMove is the next move of a refusal because a file is already there, in
// the words of this surface, or empty for any other failure.
//
// The writer says what to do in words both surfaces share, and the window ends
// the same refusal with the name of its own tick box. Here the move names the
// two flags that make it (B-444), which for verify are the two of its report.
func takenMove(err error, verb string) string {
	switch {
	case !errors.Is(err, store.ErrTaken):
		return ""
	case verb == commandVerify:
		return doAboutTakenReport
	}
	return doAboutTaken
}
