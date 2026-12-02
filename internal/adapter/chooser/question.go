package chooser

// Kind is what a question asks for.
type Kind int

const (
	// File is a file that is there, to be read.
	File Kind = iota
	// Folder is a folder that is there.
	Folder
	// NewFile is a file to write, which may be there already. The chooser
	// asks before one that is there is chosen.
	NewFile
)

// Sort is one kind of file offered, under the name a person reads for it.
type Sort struct {
	Name     string
	Patterns []string
}

// Question is one question to the chooser of the system.
type Question struct {
	Kind Kind
	// Parent is the window the chooser stands over, as the system names it:
	// an X11 window on Linux and a window handle on Windows. Nothing stands
	// it over no window, which on Linux is every window on Wayland, since the
	// toolkit names a window there to no other program. macOS is given
	// nothing, since its panel waits on the thread that draws.
	Parent uintptr
	Title  string
	// Sorts are offered first, and Everything, the name of every file, after
	// them. A folder is offered no kinds.
	Sorts      []Sort
	Everything string
	// In is the folder to start in, given only when it is there.
	In string
	// Name is the name offered for a NewFile.
	Name string
}

// Outcome is how a question ended.
type Outcome int

const (
	// Chosen is a path, or nothing when the person changed their mind.
	Chosen Outcome = iota
	// Elsewhere is an address that is not a file on a disk of this
	// computer, which a Linux portal can answer with.
	Elsewhere
	// Unanswered is no chooser shown, or one the system ended without a
	// person or answered in a way that names no path. Whoever asked asks
	// another way.
	Unanswered
)

// Answer is how a question ended, and the path or address it came with.
type Answer struct {
	Path    string
	Outcome Outcome
}
