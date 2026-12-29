package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/recipeyaml"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

const pipedRecipe = `version: "0.1"
seed: "7"
entities:
  customer:
    count: 3
    fields:
      last_name: { generator: last_name }
output:
  dir: %DIR%
`

// TestARecipeFromStandardInputIsTheOneFromAFile runs the same recipe both ways.
// The files have to be the same byte for byte, and only the name a message
// gives the recipe may differ.
func TestARecipeFromStandardInputIsTheOneFromAFile(t *testing.T) {
	var written [2]string
	for at, piped := range []bool{false, true} {
		dir := t.TempDir()
		text := strings.ReplaceAll(pipedRecipe, "%DIR%", "'"+filepath.Join(dir, "out")+"'")
		env, name := Environment{}, filepath.Join(dir, "recipe.yaml")
		if piped {
			env.Stdin, name = strings.NewReader(text), standardInput
		} else if err := os.WriteFile(name, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if got := invoke(env, commandGenerate, name); got.code != 0 {
			t.Fatalf("piped %t ended with %d: %s", piped, got.code, got.log)
		}
		data, err := os.ReadFile(filepath.Join(dir, "out", "customer.csv"))
		if err != nil {
			t.Fatal(err)
		}
		written[at] = string(data)
	}
	if written[0] != written[1] || strings.Count(written[0], "\n") != 4 {
		t.Errorf("from a file:\n%s\nfrom standard input:\n%s", written[0], written[1])
	}
}

func TestARecipeFromStandardInputIsRefusedByTheSameRules(t *testing.T) {
	for _, verb := range []string{commandValidate, commandGenerate} {
		for name, c := range map[string]struct {
			text string
			code exitCode
			says string
		}{
			"wrong":        {"version: \"0.1\"\nentities: 5\n", codeConfig, "in standard input"},
			"empty":        {"", codeConfig, "in standard input"},
			"in UTF-16":    {"\xff\xfev\x00", codeConfig, "UTF-8"},
			"over the top": {strings.Repeat("#", recipeyaml.MaxSize+1), codeConfig, "in standard input"},
		} {
			got := invoke(Environment{Stdin: strings.NewReader(c.text)}, verb, standardInput)
			if got.code != int(c.code) || !strings.Contains(got.log, c.says) {
				t.Errorf("%s of a recipe %s ended with %d, want %d and %q:\n%s", verb, name, got.code, c.code, c.says, got.log)
			}
		}
		broken := invoke(Environment{Stdin: brokenInput{}}, verb, standardInput)
		if broken.code != int(codeIO) || !strings.Contains(broken.log, problemRecipeInput) {
			t.Errorf("%s of an input that fails ended with %d:\n%s", verb, broken.code, broken.log)
		}
	}
}

type brokenInput struct{}

func (brokenInput) Read([]byte) (int, error) { return 0, errors.New("the pipe is gone") }

// stopAfter lets a run ask so many times and then ends it.
type stopAfter struct{ asks int }

func (s *stopAfter) Stopped() error {
	if s.asks--; s.asks < 0 {
		return fault.New(fault.Interrupted, "stopped from outside")
	}
	return nil
}

// TestValuesStoppedFromOutsideEnd asks for one password hash that takes hours,
// so only a stop heard inside the arithmetic of one value ends it.
func TestValuesStoppedFromOutsideEnd(t *testing.T) {
	got := invoke(Environment{Halt: &stopAfter{asks: 3}}, commandQuick, "bcrypt", "--cost", "31")
	if got.code != int(codeInterrupted) || got.data != "" || !strings.Contains(got.log, "stopped from outside") {
		t.Errorf("one slow hash ended with %d and %q:\n%s", got.code, got.data, got.log)
	}
	// Asked around every value, so a run told to stop at the sixth question has
	// written a few of the thousand and no more.
	got = invoke(Environment{Halt: &stopAfter{asks: 5}}, commandQuick, "city", "--count", "1000")
	if lines := strings.Count(got.data, "\n"); got.code != int(codeInterrupted) || lines == 0 || lines > 6 {
		t.Errorf("a stopped list ended with %d after %d values", got.code, lines)
	}
}

// TestARunStoppedFromOutsideLeavesNothing ends the two commands that write files
// in the middle, the way a caller inside this process does.
func TestARunStoppedFromOutsideLeavesNothing(t *testing.T) {
	source := filepath.Join(t.TempDir(), "people.csv")
	if err := os.WriteFile(source, []byte("name,town\n"+strings.Repeat("Anna,Gdynia\n", 500)), 0o600); err != nil {
		t.Fatal(err)
	}
	recipe := strings.ReplaceAll(strings.ReplaceAll(pipedRecipe, "count: 3", "count: 500"), "  dir: %DIR%", "  format: csv")
	for name, args := range map[string][]string{
		"generate": {commandGenerate, standardInput},
		"corrupt":  {commandCorrupt, "--layers", "L2", "--rows", "50%", source},
	} {
		// Let go on to the end once, or a run that never asks would pass.
		for _, asks := range []int{0, 40, 1 << 30} {
			dir := t.TempDir()
			env := Environment{Stdin: strings.NewReader(recipe), Halt: &stopAfter{asks: asks}}
			got := invoke(env, append(args, "--out", dir)...)
			entries, err := os.ReadDir(dir)
			if err != nil {
				t.Fatal(err)
			}
			stopped := asks < 1<<30
			if (got.code == int(codeInterrupted)) != stopped || (len(entries) == 0) != stopped {
				t.Errorf("%s allowed to ask %d times ended with %d and %d files:\n%s", name, asks, got.code, len(entries), got.log)
			}
			if stopped && !strings.Contains(got.log, "stopped from outside") {
				t.Errorf("%s does not say what stopped it:\n%s", name, got.log)
			}
		}
	}
}
