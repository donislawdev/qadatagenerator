package assistants

import (
	"os"
	"os/exec"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
)

// HowToForTest is the sentence beside the text of an app, in English.
func HowToForTest(app App) string { return app.HowTo(i18n.English) }

// LinkForTest makes a link to a folder. Windows gives an ordinary account no
// right to a link and every account one to a junction.
func LinkForTest(link, target string) error {
	if err := os.Symlink(target, link); err == nil {
		return nil
	}
	return exec.Command("cmd", "/c", "mklink", "/J", link, target).Run()
}
