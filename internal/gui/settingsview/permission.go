package settingsview

import (
	"github.com/donislawdev/qadatagenerator/internal/assistants"
)

// Permission is the file that keeps what assistants may do. assistants.Store is
// the one of the person using the window.
type Permission interface {
	Load() (assistants.Settings, error)
	Change(edit func(set assistants.Settings, unusable error) (assistants.Settings, error)) (assistants.Settings, error)
	// Folder is the full path of a folder that may be opened, or why it may not.
	Folder(named string) (string, error)
	Path() string
}

// Computer is what this screen asks of the computer it runs on. Every answer
// comes from the disk, so each is asked for off the thread that draws.
type Computer struct {
	// Permission is where the permission is kept. It fails for an account with
	// no home folder.
	Permission func() (Permission, error)
	// Program is the full path of the command line an assistant app starts.
	Program func() (string, error)
	// Windows says whether the line for a terminal is written for Windows.
	Windows bool
}

// found is what the computer answered: what is allowed now, and what an app can
// be given.
type found struct {
	// read says the file was looked at. Until it has been, the screen knows
	// nothing and says so.
	read bool

	set  assistants.Settings
	path string
	// unusable is a file of permissions that cannot be relied on, while which
	// nothing is allowed.
	unusable error
	// refused is why what was just asked for was not done.
	refused error

	program   string
	noProgram error
}

// change is one thing a person asked for on this screen.
type change func(kept Permission) error

// look makes the change, when there is one, and then reads what is allowed.
//
// Read again rather than taken from the change, because the file is what an
// assistant is held to, and a screen that showed anything else would be wrong
// about the one thing it is for.
func (c Computer) look(asked change) found {
	answer := found{read: true}
	answer.program, answer.noProgram = c.Program()
	kept, err := c.Permission()
	if err != nil {
		answer.unusable = err
		return answer
	}
	if asked != nil {
		answer.refused = asked(kept)
	}
	answer.path = kept.Path()
	answer.set, answer.unusable = kept.Load()
	return answer
}

// The four things a person can change. In each a file that cannot be used
// counts as nothing allowed, and giving the permission again writes it anew,
// which is what its own message says to do.

// mayRead lets assistants ask, plan and read, or takes everything back but the
// folders: writing never stands without reading.
func mayRead(on bool) change {
	return edited(func(set *assistants.Settings) {
		set.Read, set.Act = on, on && set.Act
	})
}

// mayWrite lets them make files as well, which includes reading.
func mayWrite(on bool) change {
	return edited(func(set *assistants.Settings) {
		set.Read, set.Act = on || set.Read, on
	})
}

func opening(folder string) change {
	return func(kept Permission) error {
		full, err := kept.Folder(folder)
		if err != nil {
			return err
		}
		return edited(func(set *assistants.Settings) { *set = set.With(full) })(kept)
	}
}

func closing(folder string) change {
	return edited(func(set *assistants.Settings) { *set, _ = set.Without(folder) })
}

func edited(edit func(set *assistants.Settings)) change {
	return func(kept Permission) error {
		_, err := kept.Change(func(set assistants.Settings, _ error) (assistants.Settings, error) {
			edit(&set)
			return set, nil
		})
		return err
	}
}
