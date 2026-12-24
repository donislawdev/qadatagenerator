package manifestexport

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
	"github.com/donislawdev/qadatagenerator/internal/domain/manifest"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// Markdown writes the entries of a run as a table for a bug report.
//
// # Why this one drops what the CSV keeps
//
// The three forms differ by who opens them, and that decides what belongs in
// each. The spreadsheet form is a review of the whole run, so it carries every
// ordered entry and filters. This one is pasted into a report about damage
// that happened, and fifty three lines saying nothing happened would bury the
// seven that did. So the table holds what was applied and a sentence under it
// carries the rest, which is the shape the Gherkin form already proved: the
// count of what is missing is stated rather than left as a gap.
type Markdown struct {
	to      *bufio.Writer
	err     error
	written int
	// unapplied counts entries that did not happen, and skipped the kinds of
	// damage that were ordered in no row.
	unapplied int
	skipped   int
	// requestsOnly counts the rows whose damage the dataset does not show.
	requestsOnly int
	widths       [4]int
}

// NewMarkdown starts the document and writes what is known before the first
// entry.
func NewMarkdown(to io.Writer, described catalog.Catalog, rows int) *Markdown {
	m := &Markdown{to: bufio.NewWriter(to)}
	m.widths[0] = widthOf(len(strconv.Itoa(max(rows, 1))), gherkinColumns[0])
	m.widths[1] = len(gherkinColumns[1])
	m.widths[2] = widthOf(widestIdentifier(described), gherkinColumns[2])
	m.widths[3] = widthOf(widestExpectation(), gherkinColumns[3])

	m.write("Expectation manifest. One row per defect that was applied.\n\n")
	m.writeRow([4]string{gherkinColumns[0], gherkinColumns[1], gherkinColumns[2], gherkinColumns[3]})
	// The rule under the heading is what makes these lines a table rather than
	// four lines of text, and it is the same class of missing keyword that the
	// Gherkin form was shipped without. A renderer given the rows alone shows
	// them as a paragraph full of pipes.
	var rule [4]string
	for at := range rule {
		rule[at] = strings.Repeat("-", max(m.widths[at], 3))
	}
	m.writeRow(rule)
	return m
}

// Add takes one entry and writes it when it is one the report is about.
func (m *Markdown) Add(defect manifest.Defect) error {
	if m.err != nil {
		return m.err
	}
	if !defect.Applied {
		m.unapplied++
		return nil
	}
	if defect.OnlyIn != "" {
		m.requestsOnly++
	}
	m.written++
	m.writeRow(cellsOf(defect))
	return m.err
}

// Skip counts one kind of damage nothing in the data could carry.
func (m *Markdown) Skip(manifest.Skipped) error {
	m.skipped++
	return m.err
}

// Finish closes the document with what the table left out.
func (m *Markdown) Finish() error {
	if m.err != nil {
		return m.err
	}
	if m.written == 0 {
		m.write("\nNo damage was applied in this run, so this table has no rows.\n")
		if m.unapplied > 0 {
			m.write(fmt.Sprintf("%d were ordered and none of them happened. "+
				"The canonical manifest beside this file carries the reason for each.\n", m.unapplied))
		}
	} else {
		m.write(fmt.Sprintf("\n%d applied, %d ordered and not applied. "+
			"The canonical manifest beside this file carries the reason for each.\n",
			m.written, m.unapplied))
	}
	if said := skippedKinds(m.skipped); said != "" {
		m.write("\n" + said + "\n")
	}
	if m.requestsOnly > 0 {
		m.write(fmt.Sprintf("\nOf the rows above, %d are damaged only in the requests. In the "+
			"dataset those records are whole. The canonical manifest marks them with only_in.\n",
			m.requestsOnly))
	}
	return flushed(m.to, &m.err, FileFor(FormMarkdown))
}

// Written is how many rows the table carries.
func (m *Markdown) Written() int { return m.written }

// writeRow writes one line of the table, padding the bounded columns.
func (m *Markdown) writeRow(cells [4]string) { m.write(paddedRow(cells, m.widths)) }

func (m *Markdown) write(text string) {
	if m.err != nil {
		return
	}
	if _, err := m.to.WriteString(text); err != nil {
		m.err = fault.Wrap(fault.IO, err, "cannot write "+FileFor(FormMarkdown))
	}
}
