// Package responsefile reads what the application under test did, from a JSON
// record or from a table of results.
//
// This is the only reader in this project pointed at a file the project did
// not write, so it is the only one where every rule about untrusted input
// applies at once: a bounded read, a refusal that names what was wrong, and a
// model that gets the chance to refuse before anything is compared.
//
// # Why there are two shapes
//
// The record in JSON can say everything the comparison reads, and somebody has
// to write a program to produce it. A table with a row number and a status is
// what a loop in a shell already leaves behind, and asking for the first where
// the second would do is what kept an API out of reach of this command
// (DEC-397). Both become the same record here, and nothing past this package
// knows which one it was.
package responsefile

import (
	"bytes"
	"errors"
	"os"
	"strconv"

	"github.com/donislawdev/qadatagenerator/internal/adapter/boundedfile"
	"github.com/donislawdev/qadatagenerator/internal/adapter/textmark"
	"github.com/donislawdev/qadatagenerator/internal/domain/response"
	"github.com/donislawdev/qadatagenerator/internal/fault"
	"github.com/donislawdev/qadatagenerator/internal/version"
)

// MaxSize is how large a response record this build reads.
//
// # Why there is a limit, and why it is this one
//
// The record is held as a value while the comparison runs, so its size is the
// memory the run costs. It also arrives from outside, which makes an unbounded
// read a way to end a run by handing it a large file.
//
// The number comes from a measurement rather than from a feeling: a record
// carrying a verdict, a code and a message for one row runs about 120 bytes,
// so this holds a run of roughly four hundred thousand rows.
//
// # What was measured about reading a row at a time, and why it is not done
//
// This comment used to say that beyond the limit the answer was to read the
// file a row at a time. That was written without a measurement and it is
// wrong. Measured on a 38.6 MB document, five runs each with the first
// discarded: reading it whole peaks at 46.6 MB, a json.Decoder walking the
// same file peaks at 136.6 MB, and walking it token by token to skip what is
// not wanted peaks at the same 136.6 MB. The decoder buffers the value it is
// working through, so streaming this shape of file costs three times what
// holding it costs. Raising the limit is therefore a question about memory,
// not a question waiting on a streaming reader.
const MaxSize = 48 * 1024 * 1024

// splitTheRun is what to do about a record of more than this build holds.
const splitTheRun = "split the run into smaller datasets, or report the rows that matter " +
	"rather than every row"

// Load reads a response record and refuses one that cannot be compared.
func Load(path string) (response.Record, error) {
	handle, err := os.Open(path)
	if err != nil {
		return response.Record{}, fault.Wrap(fault.IO, err, "cannot read the response record "+path)
	}
	defer func() { _ = handle.Close() }()
	return read(handle, path)
}

func read(from *os.File, path string) (response.Record, error) {
	raw, err := bytesOf(from, path)
	if err != nil {
		return response.Record{}, err
	}
	return decode(raw, path)
}

// bytesOf reads the record whole, within the limit this build reads at once.
//
// Split out of read for the same reason the manifest reader split its own: read
// says what a response record has to be, and this says how much of a file is
// taken in. Two subjects in one function is also what pushed it past the hard
// length limit the day each of its refusals gained a next move of its own.
func bytesOf(from *os.File, path string) ([]byte, error) {
	raw, err := boundedfile.Read(from, MaxSize)
	switch {
	case errors.Is(err, boundedfile.ErrTooLarge):
		// # Why the next move left the message
		//
		// It used to be the second sentence of the message, which put two next
		// moves in front of the reader: this one, and the one the command line
		// adds for a Data failure, telling them to change the file or the flags
		// describing it. The second contradicts the first, and no flag decides
		// how large a record somebody else's application writes. One move, in
		// the place the surfaces already look for it.
		return nil, fault.New(fault.Data, path+" is larger than "+
			strconv.Itoa(MaxSize/(1024*1024))+" MB, which is as much of a response record as this "+
			"build reads at once").
			DoInstead(splitTheRun)
	case errors.Is(err, boundedfile.ErrChangedWhileRead):
		return nil, fault.New(fault.Data, path+" grew past "+
			strconv.Itoa(MaxSize/(1024*1024))+" MB while it was being read, so something else is "+
			"writing it").
			DoInstead("compare against a record the application has finished writing")
	case err != nil:
		return nil, fault.Wrap(fault.IO, err, "cannot read the response record "+path)
	}
	return raw, nil
}

// decode turns the bytes into a record this build can compare, or refuses them.
//
// The shape is told by what the file holds rather than by its name, because a
// JSON object begins with a brace and the first line of a table cannot, and
// somebody's script calls its output whatever it likes.
func decode(raw []byte, path string) (response.Record, error) {
	raw, err := textOf(raw, path)
	if err != nil {
		return response.Record{}, err
	}
	reading := tableOf
	if start := bytes.TrimSpace(raw); len(start) > 0 && (start[0] == '{' || start[0] == '[') {
		reading = recordOf
	}
	built, err := reading(raw, path)
	if err != nil {
		return response.Record{}, err
	}
	return comparable(built, path)
}

// textOf is the file as text in the one encoding this build reads, without the
// mark some editors put in front of it.
func textOf(raw []byte, path string) ([]byte, error) {
	if encoding, wrong := textmark.Foreign(raw); wrong {
		return nil, fault.New(fault.Config, textmark.SavedAs(path, encoding)).
			DoInstead(textmark.Fix)
	}
	// The decoder would put a replacement character in place of every letter it
	// cannot read and say nothing.
	if line, broken := textmark.Broken(raw); broken {
		return nil, fault.New(fault.Config, textmark.NotUTF8(path, line)).
			DoInstead(textmark.FixUnnamed)
	}
	return textmark.Strip(raw), nil
}

// mostProblems is how many different problems one refusal names. The same
// problem on many rows is one of them already, so a record past this has a
// different thing wrong with every row and naming each helps nobody.
const mostProblems = 20

// comparable is the record when the model takes it and this build speaks its
// version, and a refusal otherwise.
func comparable(built response.Record, path string) (response.Record, error) {
	if problems := built.Problems(); len(problems) > 0 {
		if more := len(problems) - mostProblems; more > 0 {
			problems = append(problems[:mostProblems:mostProblems],
				"there is more wrong with it than is listed here, "+strconv.Itoa(more)+" more of the same kind")
		}
		return response.Record{}, fault.New(fault.Config, path+" cannot be compared: "+
			fault.Sentences(problems))
	}
	if version.Compatibility(version.Response, built.SpecVersion) == version.Unreadable {
		return response.Record{}, unreadableVersion(path, built.SpecVersion)
	}
	return built, nil
}

func unreadableVersion(path, claimed string) error {
	return fault.New(fault.Config, path+" is written to version "+
		fault.Shorten(claimed)+" of the response format, and this build speaks "+
		version.Response+". A different major version is one where what a field means has "+
		"changed, so a comparison against it would be a verdict on your application drawn "+
		"from a document this build cannot read").
		DoInstead("write the record to a version this build speaks, or use a build that " +
			"speaks the one it is written to")
}
