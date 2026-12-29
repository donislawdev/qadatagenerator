package assistants

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// The text an app is given names the command line beside the window, and there
// is no text when there is no such program: an app set up with a path to nothing
// says only that its server did not start.
func TestTheWindowNamesTheCommandLineBesideIt(t *testing.T) {
	folder := t.TempDir()
	window := filepath.Join(folder, "qadg-gui")
	for name, windows := range map[string]bool{"qadg": false, "qadg.exe": true} {
		if program, err := Beside(window, windows); err == nil {
			t.Errorf("%s is not there and the window named %s", name, program)
		} else if !strings.Contains(err.Error(), name) || fault.InsteadOf(err) == "" {
			t.Errorf("the refusal does not name %s and say what to do: %v", name, err)
		}
		if err := os.WriteFile(filepath.Join(folder, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if program, err := Beside(window, windows); err != nil || program != filepath.Join(folder, name) {
			t.Errorf("Beside = %q, %v, want %s in %s", program, err, name, folder)
		}
	}
}

func TestAPlaceThatWillNotLastIsNotGivenToAnApp(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "AppTranslocation", "0A1B", "d")
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "qadg"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if program, err := Beside(filepath.Join(folder, "qadg-gui"), false); err == nil {
		t.Errorf("a copy macOS made for one run was named: %s", program)
	}
	if program, err := Beside("", false); err == nil {
		t.Errorf("a window that does not know where it is named %s", program)
	}
}

// A folder with the name of the program is not the program.
func TestAFolderNamedAsTheCommandLineIsNotIt(t *testing.T) {
	folder := t.TempDir()
	if err := os.Mkdir(filepath.Join(folder, "qadg"), 0o700); err != nil {
		t.Fatal(err)
	}
	if program, err := Beside(filepath.Join(folder, "qadg-gui"), false); err == nil {
		t.Errorf("a folder was named as the program: %s", program)
	}
}
