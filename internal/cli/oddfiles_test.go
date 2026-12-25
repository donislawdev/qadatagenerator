package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/donislawdev/qadatagenerator/internal/domain/catalog"
)

// oddFiles are files somebody hands over by mistake or finds broken, made out
// of a sound one, by what is wrong with each.
func oddFiles(sound []byte) map[string][]byte {
	units := utf16.Encode([]rune(string(sound)))
	wide := []byte{0xff, 0xfe}
	for _, unit := range units {
		wide = append(wide, byte(unit), byte(unit>>8))
	}
	odd := map[string][]byte{
		"empty":                         {},
		"only a mark of UTF-8":          []byte("\xef\xbb\xbf"),
		"only line breaks":              []byte("\r\n\r\n\n"),
		"saved as UTF-16":               wide,
		"a picture":                     []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00"),
		"an archive":                    append([]byte("PK\x03\x04\x14\x00\x00\x00"), bytes.Repeat([]byte{0, 0xff}, 300)...),
		"nothing but zeros":             make([]byte, 4096),
		"one line of a million signs":   bytes.Repeat([]byte("a"), 1_000_000),
		"brackets nested in each other": bytes.Repeat([]byte("["), 100_000),
		"a zero in the middle":          append(append(bytes.Clone(sound[:len(sound)/2]), 0), sound[len(sound)/2:]...),
		"a byte that is not text":       append(append(bytes.Clone(sound[:len(sound)/2]), 0xc3), sound[len(sound)/2:]...),
		"itself twice":                  append(bytes.Clone(sound), sound...),
		"old line ends":                 bytes.ReplaceAll(sound, []byte("\n"), []byte("\r")),
	}
	for _, part := range []int{1, 3, 5, 7} {
		odd["cut after "+string(rune('0'+part))+" eighths"] = bytes.Clone(sound[:len(sound)*part/8])
	}
	return odd
}

// reader is one command given one document, the others being sound.
type reader struct {
	name  string
	sound []byte
	// args are the arguments of the command, given where the document is and
	// where the run may write.
	args func(document, out string) []string
}

// everyReader is each command with each document it opens.
func everyReader(t *testing.T) []reader {
	t.Helper()
	recipe, err := os.ReadFile(policyRecipe(t))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	manifest := manifestFor(t, dir, catalog.Rejection, catalog.Hard)
	soundManifest, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	answered := `{"spec_version":"0.2","rows":[{"entity":"customer","row":1,"verdict":"rejected"}]}`
	response := responseFor(t, dir, answered)
	people := "id,name,card\n" + strings.Repeat("1,Zofia,4111111111111111\n", 40)
	return []reader{
		{commandRecipe + " <openapi>", []byte(shopAPI), func(document, _ string) []string {
			return []string{commandRecipe, document, "--operation", "updatePet"}
		}},
		{commandValidate + " <recipe>", recipe, func(document, _ string) []string { return []string{commandValidate, document} }},
		{commandGenerate + " <recipe>", recipe, func(document, out string) []string {
			return []string{commandGenerate, "--out", out, document}
		}},
		{commandCorrupt + " <file>", []byte(people), func(document, out string) []string {
			return []string{commandCorrupt, "--layers", "L2,L3", "--rows", "100%", "--out", out, document}
		}},
		{commandVerify + " <manifest>", soundManifest, func(document, _ string) []string {
			return []string{commandVerify, document, response}
		}},
		{commandVerify + " <response>", []byte(answered), func(document, _ string) []string {
			return []string{commandVerify, manifest, document}
		}},
	}
}

// 🔴 A file that is broken, cut short or something else altogether is read or
// refused in words by every command that opens one. It is never changed, and a
// refused run leaves nothing where it would have written.
func TestADamagedFileIsAnsweredByEveryCommandThatOpensOne(t *testing.T) {
	for _, command := range everyReader(t) {
		dir := t.TempDir()
		sound := documentIn(t, dir, "sound", command.sound)
		if got := run(command.args(sound, filepath.Join(dir, "sound-out"))...); got.code != int(codeOK) {
			t.Fatalf("%s: the file the others are made from ended with %d: %s", command.name, got.code, got.log)
		}
		refused := 0
		for what, content := range oddFiles(command.sound) {
			if refusedOddFile(t, command, dir, what, content) {
				refused++
			}
		}
		if refused < 5 {
			t.Errorf("%s refused %d of these files, so either it takes a picture or nothing was asked", command.name, refused)
		}
	}
}

// refusedOddFile gives one command one odd file, checks what it did with it, and
// reports whether it was refused.
func refusedOddFile(t *testing.T, command reader, dir, what string, content []byte) bool {
	t.Helper()
	path, out := documentIn(t, dir, "odd", content), filepath.Join(t.TempDir(), "out")
	got := run(command.args(path, out)...)
	for _, found := range endingFaults(got, codeOK, codeConfig, codeData, codeIO, codeExpectation) {
		t.Errorf("%s given a file that is %s: %s", command.name, what, found)
	}
	if held, err := os.ReadFile(path); err != nil || !bytes.Equal(held, content) {
		t.Errorf("%s changed a file that is %s", command.name, what)
	}
	if got.code == int(codeOK) {
		return false
	}
	if left, _ := os.ReadDir(out); len(left) != 0 {
		t.Errorf("%s refused a file that is %s and left %v behind", command.name, what, left)
	}
	return true
}

// A directory where a file belongs and a file that is not there are answered by
// each of them with the code of a read that failed. For the source of corrupt a
// directory is the wrong data instead, which is decided in the reader of it.
func TestADocumentThatIsNoFileIsRefused(t *testing.T) {
	for _, command := range everyReader(t) {
		dir := t.TempDir()
		for what, path := range map[string]string{"a directory": dir, "missing": filepath.Join(dir, "nothing")} {
			got := run(command.args(path, filepath.Join(t.TempDir(), "out"))...)
			allowed := []exitCode{codeIO}
			if what == "a directory" && command.name == commandCorrupt+" <file>" {
				allowed = []exitCode{codeData}
			}
			for _, found := range endingFaults(got, allowed...) {
				t.Errorf("%s given what is %s: %s", command.name, what, found)
			}
		}
	}
}
