package manifestview

import (
	"path/filepath"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/i18n"
	"github.com/donislawdev/qadatagenerator/internal/adapter/store"
	"github.com/donislawdev/qadatagenerator/internal/adapter/verifyreport"
	"github.com/donislawdev/qadatagenerator/internal/app/verify"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/gui/parts"
	"github.com/donislawdev/qadatagenerator/internal/gui/pick"
)

// The result of a comparison as a file: JUnit XML, which GitLab and Jenkins
// show as a test report, or JSON. They are the bytes qadg verify writes with
// --junit and prints with --json, because both surfaces hand the same
// comparison to the same writer (DEC-397).

// resultName is the name the chooser offers. Its ending is the form the file is
// written in, and the one a server collecting reports looks for.
const resultName = "verify.xml"

// result is what one save writes, taken where the button was pressed. The
// chooser of some systems does not hold this window still, so another file can
// be opened behind it, and the file saved has to be about the comparison the
// person was looking at.
type result struct {
	promised manifest.Manifest
	report   verify.Report
	// readFrom are the two files the comparison was made from.
	readFrom []string
}

// buildSave makes the button once, for the reason the band's other buttons are.
func (v *View) buildSave() {
	v.save = parts.NewButton(v.text.T(i18n.ManifestSave), v.chooseToSave)
	v.save.Confirmed = v.text.T(i18n.ManifestSaved)
}

// chooseToSave asks where the result goes, then writes it there.
func (v *View) chooseToSave() {
	if !v.hasResponse || v.asking.Open() != nil {
		return
	}
	saving := result{promised: v.promised, report: v.screen.report,
		readFrom: []string{v.manifestPath, v.responsePath}}
	beside := ""
	if v.responsePath != "" {
		beside = filepath.Dir(v.responsePath)
	}
	v.picker.Pick(pick.Ask{Kind: pick.NewFile, Title: v.text.T(i18n.PickResultTitle),
		Sorts: []pick.Sort{pick.JUnit(v.text), pick.JSON(v.text)}, In: beside, Name: resultName},
		func(path string, err error) {
			switch {
			case err != nil:
				v.notSaved(fault.Says(err))
			case path != "":
				v.saveInto(path, saving)
			}
		})
}

// saveInto writes the result off the thread that draws, because a comparison of
// a large dataset is tens of megabytes of report.
//
// 🔴 The two files the comparison was made from are never written over, though
// the chooser asked about replacing them and was told yes: the report would
// take the place of what it was made from (qadg verify refuses the same).
func (v *View) saveInto(path string, saving result) {
	v.reads.load(func() func() {
		for _, read := range saving.readFrom {
			if read != "" && store.SameFile(path, read) {
				return func() { v.notSaved(v.text.T(i18n.ManifestSaveOver)) }
			}
		}
		written, err := saving.written(path)
		if err == nil {
			err = v.files.Save(path, written)
		}
		if err != nil {
			return func() { v.notSaved(fault.Says(err)) }
		}
		return v.save.Confirm
	}, func(err error) func() {
		return func() { v.notSaved(fault.Says(err)) }
	})
}

// written is the result in the form the name of the file asks for: JSON when it
// ends in .json, and JUnit XML otherwise.
func (r result) written(path string) ([]byte, error) {
	if strings.EqualFold(filepath.Ext(path), ".json") {
		return verifyreport.JSON(r.promised, r.report)
	}
	return verifyreport.JUnit(r.promised, r.report)
}

// notSaved says over the window that there is no file, and why. The button says
// it when there is one.
func (v *View) notSaved(why string) {
	v.asking.Ask(v.text.T(i18n.ManifestNotSaved), why, parts.Reply{Words: v.text.T(i18n.ToolkitOK)})
}
