package values

import (
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

var update = flag.Bool("update", false, "rewrite the golden files after a deliberate change to a generator")

// bcryptRequest asks for the hash of one row, of the password given, or of one
// drawn when the password is empty, at the cost given, or at the default when
// the cost is empty.
func bcryptRequest(row int64, password, cost string) generate.Request {
	req := generate.Request{Generator: Bcrypt,
		At: seed.Coordinate{Entity: "user", Row: row, Field: "password_hash", Purpose: "value"}}
	if password != "" {
		req.Agrees = provider.NewAgreement(map[string]string{provider.RolePassword: password})
	}
	if cost != "" {
		req.Settings = []recipe.Parameter{{Name: SettingCost, Value: cost}}
	}
	return req
}

// The promise of the kind: the hash in a row verifies against the password in
// the same row, read by the implementation everybody else uses rather than by
// the one that made it, and at the cost asked for.
func TestABcryptHashVerifiesAgainstThePasswordOfItsRow(t *testing.T) {
	source := New("en-US", "for-the-test")
	for _, test := range []struct{ password, cost string }{
		{"Tr0ub4dor&3", ""},
		{"Tr0ub4dor&3", "5"},
		{"zażółć gęślą jaźń", "4"},
		{"x", "6"},
		{strings.Repeat("7", bcryptLongestPassword), "4"},
	} {
		hash, err := source.Produce(bcryptRequest(3, test.password, test.cost))
		if err != nil {
			t.Fatalf("password %q at cost %q: %v", test.password, test.cost, err)
		}
		want := test.cost
		if want == "" {
			want = strconv.Itoa(bcryptLeastCost)
		}
		if len(hash) != bcryptLength || !strings.HasPrefix(hash, "$2a$0"+want+"$") {
			t.Errorf("password %q at cost %q gave %q, not 60 characters starting $2a$0%s$", test.password, test.cost, hash, want)
		}
		if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(test.password)); err != nil {
			t.Errorf("%q does not verify against %q: %v", hash, test.password, err)
		}
		// The canary: the same check has to fail for another password, or it
		// would pass whatever this generator wrote. The other password differs
		// at its start, because bcrypt reads 72 bytes and no more: one character
		// added after 72 changes nothing, and the check of x/crypto accepted it
		// without a word when it was tried (2026-12-14). That is why a longer
		// password is refused rather than hashed.
		other := "~" + test.password
		if bcrypt.CompareHashAndPassword([]byte(hash), []byte(other)) == nil {
			t.Errorf("%q verifies against %q as well, so the check above proves nothing", hash, other)
		}
	}
}

// A row with no password gets the hash of a password drawn at its own address,
// which is the password the generator of passwords draws there.
func TestABcryptHashWithNoPasswordInItsRowHashesOneDrawnForIt(t *testing.T) {
	source := New("pl-PL", "for-the-test")
	req := bcryptRequest(7, "", "")
	hash, err := source.Produce(req)
	if err != nil {
		t.Fatal(err)
	}
	drawn := generate.Request{At: req.At}
	drawn.At.Purpose += ":password"
	password, err := source.password(drawn)
	if err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		t.Errorf("%q does not verify against the password drawn at its address, %q: %v", hash, password, err)
	}
}

// The same seed gives the same hash, which is what lets a hash stand in a
// dataset in CI. Another row gets another salt, so two equal passwords in a
// table do not give two equal hashes, as they would not in an application.
func TestTheSameSeedGivesTheSameHashAndEveryRowItsOwnSalt(t *testing.T) {
	first, _ := New("en-US", "same").Produce(bcryptRequest(1, "secret", ""))
	again, _ := New("en-US", "same").Produce(bcryptRequest(1, "secret", ""))
	other, _ := New("en-US", "same").Produce(bcryptRequest(2, "secret", ""))
	if first != again {
		t.Errorf("one seed gave %q and then %q", first, again)
	}
	if first[:29] == other[:29] {
		t.Errorf("rows 1 and 2 share the salt %q", first[7:29])
	}
}

// What bcrypt cannot write is refused with a reason before anything is hashed:
// a cost outside the format, a field shorter than a hash and a password longer
// than the algorithm reads.
func TestBcryptRefusesWhatItCannotWrite(t *testing.T) {
	source := New("en-US", "for-the-test")
	for _, test := range []struct {
		name     string
		req      generate.Request
		sentence string
	}{
		{"cost below the format", bcryptRequest(0, "a", "3"), "from 4 to 31"},
		{"cost above the format", bcryptRequest(0, "a", "32"), "from 4 to 31"},
		{"cost that is no number", bcryptRequest(0, "a", "twelve"), "from 4 to 31"},
		{"password longer than bcrypt reads", bcryptRequest(0, strings.Repeat("7", bcryptLongestPassword+1), ""),
			"73 bytes long"},
		{"field shorter than a hash", func() generate.Request {
			req := bcryptRequest(0, "a", "")
			req.MaxLength, req.HasMaxLength = bcryptLength-1, true
			return req
		}(), "60 characters long"},
	} {
		_, err := source.Produce(test.req)
		if err == nil || !strings.Contains(err.Error(), test.sentence) {
			t.Errorf("%s: got %v, want a refusal saying %q", test.name, err, test.sentence)
		}
	}
	short := bcryptRequest(0, "a", "")
	short.MaxLength, short.HasMaxLength = bcryptLength-1, true
	if domain, known := source.DomainOf(short); !known || domain.Size != 0 {
		t.Errorf("a field of %d characters has the domain %+v, %v, so the plan would not refuse it first",
			short.MaxLength, domain, known)
	}
	fits := bcryptRequest(0, "a", "")
	fits.MaxLength, fits.HasMaxLength = bcryptLength, true
	if _, err := source.Produce(fits); err != nil {
		t.Errorf("a field of exactly 60 characters was refused: %v", err)
	}
}

// stopAfter answers that the run has stopped once it has been asked a number
// of times.
type stopAfter struct {
	asked, after int
}

var errStoppedForTheTest = errors.New("stopped for the test")

func (s *stopAfter) Stopped() error {
	s.asked++
	if s.asked > s.after {
		return errStoppedForTheTest
	}
	return nil
}

// One value at a high cost takes hours, so a hash asks the run whether it has
// stopped once a round and gives up the moment it has, with the failure the run
// answered.
func TestABcryptHashStopsInTheMiddleWhenTheRunStops(t *testing.T) {
	halt := &stopAfter{after: 5}
	req := bcryptRequest(0, "a", strconv.Itoa(bcryptMostCost))
	req.Halt = halt
	_, err := New("en-US", "for-the-test").Produce(req)
	if !errors.Is(err, errStoppedForTheTest) || halt.asked != 6 {
		t.Fatalf("a hash at cost 31 stopped after 5 rounds gave %v after %d questions, "+
			"want the failure of the run after 6", err, halt.asked)
	}
	never := &stopAfter{after: 1 << 20}
	req = bcryptRequest(0, "a", "")
	req.Halt = never
	if _, err := New("en-US", "for-the-test").Produce(req); err != nil || never.asked != 1<<bcryptLeastCost {
		t.Errorf("a hash at the lowest cost asked %d times and gave %v, want once for each of its %d rounds",
			never.asked, err, 1<<bcryptLeastCost)
	}
}

// bcryptSample is one hash in the golden file, with what made it, so that
// tools/wyrocznia_bcrypt.py can check it by an implementation that shares no
// code with this one.
type bcryptSample struct {
	Seed     string `json:"seed"`
	Row      int64  `json:"row"`
	Cost     string `json:"cost"`
	Password string `json:"password"`
	Hash     string `json:"hash"`
}

// The hashes are a promise to everybody holding a dataset made with a seed, and
// the salt is ours, so nothing outside this file would notice it moving.
func TestTheGeneratedBcryptHashesHaveNotMoved(t *testing.T) {
	cases := []struct {
		seed     string
		row      int64
		password string
		cost     string
	}{
		{"release-2026-12", 0, "Tr0ub4dor&3", ""},
		{"release-2026-12", 1, "Tr0ub4dor&3", ""},
		{"release-2026-12", 2, "zażółć gęślą jaźń", "5"},
		{"release-2026-12", 3, strings.Repeat("7", bcryptLongestPassword), "4"},
		{"release-2026-12", 4, "", ""},
		{"release-2026-12", 5, "", "6"},
		{"another-seed", 0, "Tr0ub4dor&3", ""},
		{"another-seed", 1000000, "", ""},
	}
	produced := make([]bcryptSample, 0, len(cases))
	for _, test := range cases {
		source := New("en-US", test.seed)
		req := bcryptRequest(test.row, test.password, test.cost)
		hash, err := source.Produce(req)
		if err != nil {
			t.Fatalf("seed %q row %d: %v", test.seed, test.row, err)
		}
		password := test.password
		if password == "" {
			drawn := generate.Request{At: req.At}
			drawn.At.Purpose += ":password"
			if password, err = source.password(drawn); err != nil {
				t.Fatal(err)
			}
		}
		produced = append(produced, bcryptSample{Seed: test.seed, Row: test.row, Cost: test.cost,
			Password: password, Hash: hash})
	}
	encoded, err := json.MarshalIndent(produced, "", "  ")
	if err != nil {
		t.Fatalf("cannot encode: %v", err)
	}
	encoded = append(encoded, '\n')
	path := filepath.Join("testdata", "bcrypt.json")
	if *update {
		if err := os.MkdirAll("testdata", 0o755); err != nil {
			t.Fatalf("cannot create testdata: %v", err)
		}
		if err := os.WriteFile(path, encoded, 0o644); err != nil {
			t.Fatalf("cannot write the golden file: %v", err)
		}
		t.Log("golden file rewritten. Run tools/wyrocznia_bcrypt.py before trusting it.")
		return
	}
	stored, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("cannot read the golden file, run with -update to create it: %v", err)
	}
	if string(stored) != string(encoded) {
		t.Fatal("the generated bcrypt hashes have moved.\n" +
			"Every dataset made with these seeds now differs from the one somebody has on disk.\n" +
			"If that was not meant, this is a defect. If it was meant, it is a changelog entry,\n" +
			"and the file is rewritten with -update and checked by tools/wyrocznia_bcrypt.py.")
	}
}
