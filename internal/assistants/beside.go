package assistants

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/commandline"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// translocated is in the path of a program macOS runs from a copy.
//
// A downloaded app that is opened where it was unpacked, rather than moved
// first, runs from a folder made for that one run. An assistant app told to
// start a program there finds nothing the next day.
const translocated = "/AppTranslocation/"

// Beside is the full path of the command line that ships in one folder with the
// window. window is the full path of the program running, and windows says
// whether this is Windows, where a program has an ending.
//
// An app starts the command line and never the window: the window has nothing
// that answers an assistant.
func Beside(window string, windows bool) (string, error) {
	if window == "" {
		return "", fault.New(fault.IO, "this window cannot tell where it is installed, so there is nothing to give the app").
			DoInstead("run qadg mcp config in a terminal, which gives the same text")
	}
	if strings.Contains(filepath.ToSlash(window), translocated) {
		return "", fault.New(fault.IO, "macOS is running this app from a temporary copy, so its place would be gone the next time").
			DoInstead("move the app to the Applications folder and open it from there")
	}
	name := commandline.Tool
	if windows {
		name += ".exe"
	}
	program := filepath.Join(filepath.Dir(window), name)
	if info, err := os.Stat(program); err != nil || !info.Mode().IsRegular() {
		return "", fault.New(fault.IO, "the program an assistant app starts, "+name+", is not in the folder this window runs from, "+
			fault.Named(filepath.Dir(window))).
			DoInstead("download QA Data Generator again and keep the files of the archive together")
	}
	return program, nil
}
