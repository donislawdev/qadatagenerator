package values

import (
	"encoding/base64"
	"fmt"
	"strconv"

	"golang.org/x/crypto/blowfish" //nolint:staticcheck // kept for "compatibility with legacy systems", which bcrypt is (DEC-368)

	"github.com/donislawdev/qadatagenerator/internal/app/generate"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// A bcrypt hash of a password, for a test that seeds a table of users the way
// the application under test stores them (DEC-363 step 5, DEC-368).
//
// # Whose password it hashes
//
// The password in the same row, when the recipe has a column of the password
// generator beside it: the two bind by themselves, as an email address binds to
// the names in its row, so a test can log in with the password and the
// application finds the hash it expects. A row with no password, or with an
// empty one, gets a password drawn here, at an address of its own, which
// nobody sees.
//
// # Why it is computed here and not by golang.org/x/crypto/bcrypt
//
// That package draws the salt from crypto/rand and gives no way to hand it one,
// so the same seed would give another hash every run. Here the salt is the
// first sixteen bytes the seed gives at the address of the cell, and the rest is
// the published construction, on the Blowfish cipher of the same module. A salt
// is no secret in any bcrypt, so one that follows from the seed weakens nothing
// this kind promises: like every value here, a hash is for tests and never for
// an account somebody uses.
//
// The Blowfish package is marked deprecated for new designs, with an exception
// for compatibility with systems that use it, which is what a bcrypt hash is.
//
// # Why $2a$
//
// For a password of at most 72 bytes, $2a$ and $2b$ compute the same hash. $2b$
// fixes a fault in one implementation with passwords longer than 255 bytes, and
// golang.org/x/crypto/bcrypt writes $2a$ too.

// The bounds of bcrypt, which are those of the format itself.
const (
	// bcryptLeastCost and bcryptMostCost are the costs the format can write.
	// Each step doubles the time a hash takes.
	bcryptLeastCost = 4
	bcryptMostCost  = 31
	// bcryptLength is the length of every hash: the prefix, two digits of
	// cost, a separator, 22 characters of salt and 31 of hash.
	bcryptLength = 60
	// bcryptLongestPassword is how many bytes of a password the algorithm
	// reads. It ignores the rest without a word, which is why a longer one is
	// refused rather than hashed.
	bcryptLongestPassword = 72
	bcryptSaltSize        = 16
	// bcryptHashSize is the bytes of the encrypted text the format keeps, one
	// short of the 24 encrypted, as every implementation does.
	bcryptHashSize = 23
)

// bcryptCost is the cost a recipe or the command line may give. The lowest is
// the default, because a test table of a thousand users at the cost an
// application uses in production would take minutes to write.
var bcryptCost = setting{name: SettingCost, kind: SettingWhole,
	fallback: strconv.Itoa(bcryptLeastCost), least: bcryptLeastCost, most: bcryptMostCost}

// bcryptMagic is the text bcrypt encrypts, 24 bytes.
const bcryptMagic = "OrpheanBeholderScryDoubt"

// bcryptEncoding is the base64 of bcrypt, with its own alphabet and no padding.
var bcryptEncoding = base64.NewEncoding(
	"./ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789").WithPadding(base64.NoPadding)

// bcrypt hashes the password of the row, or one drawn here.
func (s Source) bcrypt(req generate.Request) (string, error) {
	if err := bcryptFits(req); err != nil {
		return "", err
	}
	written, err := bcryptCost.valueIn(req)
	if err != nil {
		return "", err
	}
	cost, err := strconv.Atoi(written)
	if err != nil {
		// valueIn has checked it already. Reaching here is a defect.
		return "", fmt.Errorf("cost %q passed its check and is not a number: %w", written, err)
	}
	password, err := s.bcryptPassword(req)
	if err != nil {
		return "", err
	}
	digest := s.seed.Bytes(coordinate(req, ":salt"))
	salt := digest[:bcryptSaltSize]
	hash, err := bcryptHash([]byte(password), salt, cost, req)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("$2a$%02d$%s%s", cost, bcryptEncoding.EncodeToString(salt),
		bcryptEncoding.EncodeToString(hash)), nil
}

// bcryptPassword is the password bound from the row, or one drawn at the
// address of this cell when the row has none.
func (s Source) bcryptPassword(req generate.Request) (string, error) {
	bound, given := req.Agrees.Value(provider.RolePassword)
	if !given {
		drawn := generate.Request{At: req.At}
		drawn.At.Purpose += ":password"
		return s.password(drawn)
	}
	if len(bound) > bcryptLongestPassword {
		return "", fault.New(fault.Config, fmt.Sprintf(
			"the password bcrypt hashes in %s, row %d, is %d bytes long, and bcrypt reads only the first %d of them",
			req.At.Field, req.At.Row+1, len(bound), bcryptLongestPassword)).
			DoInstead("keep the passwords in that table to " + strconv.Itoa(bcryptLongestPassword) + " bytes or fewer")
	}
	return bound, nil
}

// bcryptFits refuses a field shorter than a hash, which is always as long.
func bcryptFits(req generate.Request) error {
	if !req.HasMaxLength || req.MaxLength >= bcryptLength {
		return nil
	}
	return fault.New(fault.Config, fmt.Sprintf(
		"every bcrypt hash is %d characters long, and %s accepts %d",
		bcryptLength, req.At.Field, req.MaxLength)).
		DoInstead("raise max_length to " + strconv.Itoa(bcryptLength) + " or more")
}

// bcryptHash is the published construction: the cipher keyed by the password
// with a zero byte after it and by the salt, then expanded by each of them in
// turn for 2 to the power of the cost rounds, then the magic text encrypted 64
// times. The run is asked whether it has stopped once a round, because the
// highest costs take hours for one value.
func bcryptHash(password, salt []byte, cost int, req generate.Request) ([]byte, error) {
	key := append(password[:len(password):len(password)], 0)
	cipher, err := blowfish.NewSaltedCipher(key, salt)
	if err != nil {
		// Only an empty key is refused, and the zero byte is always there.
		return nil, fmt.Errorf("the bcrypt cipher refused its key: %w", err)
	}
	rounds := uint64(1) << uint(cost)
	for round := uint64(0); round < rounds; round++ {
		if stopped := req.Stopped(); stopped != nil {
			return nil, stopped
		}
		blowfish.ExpandKey(key, cipher)
		blowfish.ExpandKey(salt, cipher)
	}
	text := []byte(bcryptMagic)
	for block := 0; block < len(text); block += blowfish.BlockSize {
		for range 64 {
			cipher.Encrypt(text[block:block+blowfish.BlockSize], text[block:block+blowfish.BlockSize])
		}
	}
	return text[:bcryptHashSize], nil
}

// bcryptDomain says a field shorter than a hash has no value to give, so the
// plan refuses it before a row is written, with the sentence the draw would
// refuse it with. Every other field leaves the domain unknown.
func bcryptDomain(req generate.Request) (generate.Domain, bool) {
	if bcryptFits(req) != nil {
		return generate.Domain{Key: Bcrypt}, true
	}
	return generate.Domain{}, false
}
