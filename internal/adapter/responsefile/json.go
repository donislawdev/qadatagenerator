package responsefile

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"

	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

// document is the shape on disk, kept apart from the model so that a change to
// one is a decision about the other rather than a side effect of it.
type document struct {
	SpecVersion string `json:"spec_version"`
	Dataset     *struct {
		RowsTotal *int `json:"rows_total"`
	} `json:"dataset"`
	// A pointer, because an empty list and no list are different answers: the
	// first says the application reacted to nothing, the second says nothing.
	// Written as null it is no list either.
	Rows *[]rowDocument `json:"rows"`
}

type rowDocument struct {
	Entity   string       `json:"entity"`
	Row      *int         `json:"row"`
	Verdict  string       `json:"verdict"`
	Code     scalar       `json:"code"`
	Message  string       `json:"message"`
	Stored   storedValues `json:"stored"`
	Warnings []string     `json:"warnings"`
	Request  scalar       `json:"request"`
	Sent     sentAs       `json:"sent"`
}

// sentAs says whether the record was sent as it was before its damage.
type sentAs bool

// UnmarshalJSON refuses any other word, for the reason an unknown member is
// refused: read as nothing, it would put the answer to the original in the place
// of the answer to the damaged record.
func (s *sentAs) UnmarshalJSON(raw []byte) error {
	var written *string
	if err := json.Unmarshal(raw, &written); err != nil {
		return errors.New("sent holds the text " + sentOriginal + " or is left out")
	}
	if written == nil {
		return nil
	}
	original, known := originalOf(*written)
	if !known {
		return errors.New("sent holds the text " + sentOriginal + " or is left out")
	}
	*s = sentAs(original)
	return nil
}

// storedValues is what an application holds, by column.
type storedValues map[string]scalar

// scalar is a value somebody's code wrote the way that code holds it: as text,
// as a number, as true or false, or as null.
//
// 🔴 Until version 0.3 of the format only text was read, and a test copying the
// answer of an interface over HTTP into the record writes its numbers as
// numbers. The whole record was refused for that, over a value that says
// exactly what it is asked to say.
type scalar response.Held

// UnmarshalJSON keeps a number as it stands in the file, because reading it as
// a binary number would round it.
func (s *scalar) UnmarshalJSON(raw []byte) error {
	switch raw[0] {
	case '"':
		*s = scalar{}
		return json.Unmarshal(raw, &s.Text)
	case '{', '[':
		return errors.New("a value of a row is text, a number, true, false or null, and this one holds " +
			"others inside it. Name the value inside it with a dot, as in address.city")
	case 'n':
		*s = scalar{}
		return nil
	}
	*s = scalar{Text: string(raw), Number: raw[0] != 't' && raw[0] != 'f'}
	return nil
}

// held are the values as the comparison takes them, and nil for a producer that
// wrote none.
func (s storedValues) held() map[string]response.Held {
	if s == nil {
		return nil
	}
	values := make(map[string]response.Held, len(s))
	for column, value := range s {
		values[column] = response.Held(value)
	}
	return values
}

// recordOf reads a record written as JSON.
//
// # Why an unknown member is refused in one version and skipped in another
//
// The file is written by hand or by somebody's script, so a misspelled member
// is the likely mistake, and silently ignoring it would mean comparing against
// evidence the producer believes they supplied. That holds for a record written
// to a version this build knows, where every member has a name it knows too.
// A record written to a newer minor version may carry members this build has
// never heard of, and the format tells a reader to skip those so that the
// record stays readable (DEC-266). Refusing them would make every newer record
// unreadable before its version was even looked at.
//
// So the record is read strictly first, and only a strict reading that failed
// is tried again without the rule. The two readings differ in that rule alone,
// so the second one succeeding means the first failed on a member it did not
// know, and whether that is allowed is the version's to decide.
func recordOf(raw []byte, path string) (response.Record, error) {
	read, err := documentOf(raw, true)
	if err != nil {
		if lenient, again := documentOf(raw, false); again == nil {
			switch version.Compatibility(version.Response, lenient.SpecVersion) {
			case version.Unreadable:
				return response.Record{}, unreadableVersion(path, lenient.SpecVersion)
			case version.Later:
				read, err = lenient, nil
			case version.AsWritten, version.Earlier:
				// The strict reading stands: a member this build does not
				// know, in a version whose every member it knows, is a typo.
			}
		}
	}
	if err != nil {
		return response.Record{}, err.within(path)
	}
	return asRecord(read), nil
}

// misread is a reading of the bytes that failed, kept apart from the path so
// that only the reading whose failure is reported has to name the file.
type misread struct {
	err      error
	trailing bool
}

func (m *misread) within(path string) error {
	if m.trailing {
		return fault.Wrap(fault.Config, m.err, path+
			" carries more than one document, and a run is one record")
	}
	return fault.Wrap(fault.Config, m.err, path+
		" is not a response record this build can read. See spec/application-response.md "+
		"for the shape, and check the member names")
}

// documentOf reads the bytes once, strictly about member names or not.
func documentOf(raw []byte, strict bool) (document, *misread) {
	var read document
	// Read straight from the bytes. Turning them into a string and the string
	// back into a reader copied the whole record twice, which at the size this
	// build accepts is ninety six megabytes of work with no answer attached.
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if strict {
		decoder.DisallowUnknownFields()
	}
	if err := decoder.Decode(&read); err != nil {
		return document{}, &misread{err: err}
	}
	if err := trailing(decoder); err != nil {
		return document{}, &misread{err: err, trailing: true}
	}
	return read, nil
}

// trailing reports anything after the document, because a file holding two
// records is a file whose second half would go unread.
func trailing(decoder *json.Decoder) error {
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("there is more than one document in the file")
		}
		return err
	}
	return nil
}

func asRecord(read document) response.Record {
	built := response.Record{SpecVersion: read.SpecVersion}
	if read.Dataset != nil && read.Dataset.RowsTotal != nil {
		built.RowsTotal, built.HasRowsTotal = *read.Dataset.RowsTotal, true
	}
	if read.Rows == nil {
		return built
	}
	built.HasRows = true
	for _, row := range *read.Rows {
		made := response.Row{
			// An entity written as an empty string or as null is the same
			// answer as one left out, because none of the three names a table.
			Entity:  row.Entity,
			Verdict: response.Verdict(row.Verdict),
			Code:    row.Code.Text,
			Message: row.Message,
			// 🔴 Present rather than non-empty. A producer that read the row
			// back and found it unchanged writes an empty object, and a
			// producer that read nothing writes no member at all. Those are
			// different answers and the whole value of the member is telling
			// them apart, which a nil check does and an emptiness check
			// does not.
			Stored:      row.Stored.held(),
			HasStored:   row.Stored != nil,
			Warnings:    row.Warnings,
			HasWarnings: row.Warnings != nil,
			Request:     row.Request.Text,
		}
		if row.Row != nil {
			made.Number = *row.Row
		}
		if row.Sent {
			built.Originals = append(built.Originals, made)
			continue
		}
		built.Rows = append(built.Rows, made)
	}
	return built
}
