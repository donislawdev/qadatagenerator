package openapi

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"regexp"

	"github.com/donislawdev/qadatagenerator/internal/adapter/boundedfile"
	"github.com/donislawdev/qadatagenerator/internal/adapter/textmark"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// ReadFile reads the description in a file.
func ReadFile(path string) (*Document, error) {
	data, err := contents(path)
	if err != nil {
		return nil, err
	}
	return Read(path, data)
}

// Find reads the description in a file that may hold something else, and says
// false for a file that is not one, whatever else is right or wrong with it.
//
// It is for a window, where any file can be dropped. A file that is too large,
// gone or out of reach is therefore not refused here: whoever asked goes on to
// read it as what they expected, and says what is wrong with it as that.
func Find(path string) (*Document, bool, error) {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > MaxSize {
		return nil, false, nil
	}
	data, err := contents(path)
	if err != nil || !Looks(data) {
		return nil, false, nil
	}
	document, err := Read(path, data)
	return document, true, err
}

func contents(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fault.Wrap(fault.IO, err, "cannot read "+path).
			DoInstead("check that the file exists and that this account may read it")
	}
	defer func() { _ = file.Close() }()
	// Opening a folder succeeds on every system and only the read fails, with a
	// message of the system that differs between them.
	if info, err := file.Stat(); err == nil && info.IsDir() {
		return nil, fault.New(fault.IO, path+" is a folder, and the description of an API is a file").
			DoInstead("give the path to the file inside it")
	}
	data, err := boundedfile.Read(file, MaxSize)
	switch {
	case errors.Is(err, boundedfile.ErrTooLarge), errors.Is(err, boundedfile.ErrChangedWhileRead):
		return nil, tooLarge(path)
	case err != nil:
		return nil, fault.Wrap(fault.IO, err, "cannot read "+path)
	}
	return data, nil
}

func tooLarge(name string) error {
	return tooMuch(name, fmt.Sprintf("is larger than the %d MB this build reads at most", MaxSize>>20))
}

// The key every description has: at the start of a line in YAML, and anywhere
// in JSON, where a tool may write the whole file on one line in any order.
var (
	yamlKey = regexp.MustCompile(`(?m)^["']?(openapi|swagger)["']?[ \t]*:`)
	jsonKey = regexp.MustCompile(`"(openapi|swagger)"\s*:`)
)

// Looks reports whether a text is meant as the description of an API. It may
// still be one this build cannot read, and Read says why.
func Looks(data []byte) bool {
	data = textmark.Strip(data)
	if bytes.HasPrefix(bytes.TrimLeft(data, " \t\r\n"), []byte("{")) {
		return jsonKey.Match(data)
	}
	return yamlKey.Match(data)
}
