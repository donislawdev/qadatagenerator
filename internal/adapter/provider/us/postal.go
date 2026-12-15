package us

import (
	"fmt"
	"sort"
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/provider/corpus"
	"github.com/donislawdev/qadatagenerator/internal/domain/capability"
	"github.com/donislawdev/qadatagenerator/internal/domain/provider"
	"github.com/donislawdev/qadatagenerator/internal/domain/seed"
)

// ZIP is the United States postal code together with the place it belongs to.
//
// # What the reference data actually is, stated before anything is built on it
//
// The registry was built from two files of the United States census, a
// relationship file pairing ZIP Code Tabulation Areas with places and a
// gazetteer giving those places their names and states.
//
// 🔴 A tabulation area is not a ZIP Code and this file will not pretend
// otherwise. The census calls them "generalized areal representations of the
// geographic extent and distribution of the point-based ZIP Codes" and states
// that "Not all valid ZIP Codes are represented by a 2020 ZCTA". ZIP Code is a
// trademark of the postal service, which publishes no list this project may
// take. So the codes here are a statistical approximation of the postal
// scheme, close enough to make a coherent record and not a postal register.
//
// The consequence is in Validate: this provider checks the shape of a code and
// deliberately does not rule that a code absent from the registry is wrong.
// A real ZIP Code can be absent, so refusing it would report a defect in data
// that has none, which is the failure this project has already avoided
// carefully once and would be reintroducing here for the sake of a stricter
// looking check.
//
// # Which place a code belongs to is our arithmetic, not the source's
//
// The relationship file lists every intersection, and one area can cross
// seventy-seven places. The census does not say which of them is the place of
// the code, because it is not answering that question. The extraction picks the
// one sharing the largest land area, breaking a tie on the lower identifier so
// that the answer cannot depend on the order of rows. That choice is ours and
// the file header says so, so that nobody later quotes it as a federal fact.
//
// # Ethics, and this scheme is the easy case for once
//
// Every code here is real and belongs to the place beside it, which is the whole
// point: the capability exists so pillar one can put a coherent pair in a record
// and pillar two can break it on purpose. Unlike a personal number a postal code
// identifies an area rather than a person, so there is no harbour to generate
// inside and nothing here can be traced to anybody.
type Postal struct{}

// Contract checks, so that a mismatch between what this provider claims and
// what it implements fails to compile rather than at run time.
var (
	_ provider.Provider     = Postal{}
	_ provider.PostalLinked = Postal{}
)

const (
	// postalCodeLength is the digits of the code itself, and postalPlusFourLength is the
	// longer written form, five digits, a hyphen and four more.
	postalCodeLength     = 5
	postalPlusFourLength = postalCodeLength + 1 + 4
	// postalFields is how many fields a registry line carries: code, place,
	// region.
	postalFields = 3
)

const (
	postalLocale = "en-US"
	postalList   = "postal-places"
)

// postalEntry is one line of the registry, already split.
type postalEntry struct {
	code  string
	place provider.Place
}

// postalData is the registry together with everything looked up in it.
//
// Every slice and map here is shared by every caller and must not be changed.
type postalData struct {
	// registry is the whole registry, in the order the file holds it, which
	// is sorted by code.
	registry []postalEntry
	// byCode indexes the registry for lookup by code.
	byCode map[string]provider.Place
	// placeNames and regions are the place and the region of every code, one
	// per code (DEC-278), and regionsByPlace the regions of every code under
	// the name of its place.
	placeNames     []string
	regions        []string
	regionsByPlace map[string][]string
	// The codes gathered for a code that follows the place of its row
	// (DEC-282): every code in the order of the registry, which is the order a
	// row with no place has always drawn from, then by the place, by the name
	// of the place whatever its region, and by the region. Each list is in the
	// order of the codes, so the answer is the same on every run whatever
	// order a map is walked in.
	codesOfRegistry []string
	codesByPlace    map[provider.Place][]string
	codesByName     map[string][]string
	codesByRegion   map[string][]string
}

// postal is the registry, built the first time anything asks for it.
//
// Built while the package was loaded, it cost every start of the program 41 ms
// and 25 MB, the run that prints the version included (DEC-371). corpus.Once
// builds it once whichever goroutine asks first, and a damaged list panics
// where a run asked for a code rather than before the program started.
var postal = corpus.Once(buildPostal)

func buildPostal() *postalData {
	registry := loadPostalRegistry()
	return &postalData{
		registry:        registry,
		byCode:          indexPostalByCode(registry),
		placeNames:      placeNamesOf(registry),
		regions:         regionsOf(registry),
		regionsByPlace:  regionsByPlace(registry),
		codesOfRegistry: codesBy(registry, func(postalEntry) bool { return true })[true],
		codesByPlace:    codesBy(registry, func(e postalEntry) provider.Place { return e.place }),
		codesByName:     codesBy(registry, func(e postalEntry) string { return e.place.Name }),
		codesByRegion:   codesBy(registry, func(e postalEntry) string { return e.place.Region }),
	}
}

func codesBy[K comparable](entries []postalEntry, keyOf func(postalEntry) K) map[K][]string {
	codes := map[K][]string{}
	for _, entry := range entries {
		key := keyOf(entry)
		codes[key] = append(codes[key], entry.code)
	}
	return codes
}

// PlacesLocale is the locale whose places this registry describes.
const PlacesLocale = postalLocale

// PlaceNames is the name of the place of every code, one per code and in the
// order of the codes.
//
// # Why a place stands in it as often as it has codes
//
// That repetition is the weighting DEC-278 chose: drawing one entry draws a
// place as often as the registry gives it a code, so Houston turns up more often
// than a village with one. The slice is shared and must not be changed.
func PlaceNames() []string { return postal().placeNames }

// Regions is the region of every code, one per code and in the order of the
// codes, weighted the way PlaceNames is. The slice is shared and must not be
// changed.
func Regions() []string { return postal().regions }

// RegionsOf is the region of every code whose place has that name, one per
// code, so that a region holding more of that place stands in it more often.
// Nil for a name the registry does not hold. The slice is shared and must not
// be changed.
func RegionsOf(place string) []string { return postal().regionsByPlace[place] }

func placeNamesOf(entries []postalEntry) []string {
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.place.Name
	}
	return names
}

func regionsOf(entries []postalEntry) []string {
	regions := make([]string, len(entries))
	for i, entry := range entries {
		regions[i] = entry.place.Region
	}
	return regions
}

// regionsByPlace gathers the regions of the codes under the name of their place,
// in the order of the codes, so that the answer for a name is the same on every
// run whatever order a map is walked in.
func regionsByPlace(entries []postalEntry) map[string][]string {
	byPlace := map[string][]string{}
	for _, entry := range entries {
		byPlace[entry.place.Name] = append(byPlace[entry.place.Name], entry.place.Region)
	}
	return byPlace
}

// loadPostalRegistry turns the embedded list into entries, once, the first time
// the registry is asked for.
//
// The two panics below happen inside a run, since the registry is built on
// first use, so the recover in the command line reports them as a fault of this
// program with the exit code for one. Built while the package was loaded, they
// came before main and Go ended the process with code 2, which here means a
// command typed wrong (B-222). They stay panics rather than errors: the list
// arrives through go:embed, so a missing directory is a build failure, and a
// damaged file puts out every test in this package at the first run.
func loadPostalRegistry() []postalEntry {
	lines, ok := corpus.Load(postalLocale, postalList)
	if !ok {
		// The list is embedded in this binary, so it is either there or the
		// build is broken. Carrying on with an empty registry would answer
		// every lookup with "no such code", which reads exactly like a
		// legitimate answer and would be wrong every time.
		panic("us: the postal registry is missing from the binary")
	}
	entries := make([]postalEntry, 0, len(lines))
	for _, line := range lines {
		parts := strings.Split(line, "|")
		if len(parts) != postalFields {
			panic("us: the postal registry has a line that is not code, place and region: " + line)
		}
		entries = append(entries, postalEntry{
			code:  parts[0],
			place: provider.Place{Name: parts[1], Region: parts[2]},
		})
	}
	return entries
}

func indexPostalByCode(entries []postalEntry) map[string]provider.Place {
	byCode := make(map[string]provider.Place, len(entries))
	for _, entry := range entries {
		byCode[entry.code] = entry.place
	}
	return byCode
}

// ID names this provider. The country prefix is ISO 3166-1 alpha-2, because a
// provider belongs to a country rather than to a language.
func (Postal) ID() string { return "US.postal" }

// Capabilities are what this provider brings.
//
// One. It carries no check digit, encodes neither a date nor a gender, and has
// no block that is never assigned, so declaring anything else would be claiming
// a question this scheme cannot answer.
// Masks are five digits, the short form and the only one this build produces.
// The nine digit form with a hyphen is accepted by Validate, which is a
// different question from what a person gets from Generate.
func (Postal) Masks() []string {
	return []string{strings.Repeat(string(provider.MaskDigit), postalCodeLength)}
}

func (Postal) Capabilities() []capability.Name {
	return []capability.Name{capability.ReferencePostalToPlace}
}

// Generate produces one postal code for the place described by the request.
//
// # The place of the row, where the row has one (DEC-282)
//
// The agreement may carry the city and the region of the row, and the code is
// then drawn from the codes of that place: the codes of the pair when both are
// bound, of every place of that name when only the city is, of the region when
// only the region is. With neither, every code of the registry, which is the
// draw a row without a place always had, so a dataset with no city and no
// region is the same byte for byte.
//
// # A place the registry does not hold
//
// A pair it does not hold falls back to the region and then to the name, and
// a name or a region it does not hold to every code, the way a region falls
// back to every region for a city it does not know. The region comes first
// because a code that disagrees with its state is the mismatch an address form
// is most likely to check. Nothing in a recipe reaches the fallback today: the
// city and the region come from this same registry, and the region follows the
// city.
func (p Postal) Generate(req provider.Request) (string, error) {
	codes := codesOfPlace(req.Agrees)
	index := req.Source.IntN(seed.Coordinate{
		Entity:  req.At.Entity,
		Row:     req.At.Row,
		Field:   req.At.Field,
		Purpose: req.At.Purpose + ":postal-code",
	}, int64(len(codes)))
	return codes[index], nil
}

// codesOfPlace narrows the registry to the place an agreement describes. See
// Generate for the order it falls back in.
func codesOfPlace(agrees provider.Agreement) []string {
	data := postal()
	city, hasCity := agrees.Value(provider.RoleCity)
	region, hasRegion := agrees.Value(provider.RoleRegion)
	candidates := [][]string{}
	if hasCity && hasRegion {
		candidates = append(candidates, data.codesByPlace[provider.Place{Name: city, Region: region}])
	}
	if hasRegion {
		candidates = append(candidates, data.codesByRegion[region])
	}
	if hasCity {
		candidates = append(candidates, data.codesByName[city])
	}
	for _, codes := range candidates {
		if len(codes) > 0 {
			return codes
		}
	}
	return data.codesOfRegistry
}

// Validate answers whether a value is a correctly written postal code.
//
// It answers about shape and nothing else, and the omission is deliberate rather
// than lazy. See the type comment: the registry approximates the postal scheme,
// so a code it does not carry may still be a real one, and calling that invalid
// would fault data that is correct.
func (Postal) Validate(value string) provider.Verdict {
	if _, ok := parsePostalCode(value); !ok {
		return provider.Invalid("a postal code is five digits, written 12345 or 12345-6789")
	}
	return provider.Valid()
}

// PlaceFor returns the place a code belongs to.
//
// The longer written form is accepted and only its first five digits are looked
// up, because the four that follow narrow a delivery route within the same
// place and change nothing about which place it is.
func (Postal) PlaceFor(code string) (provider.Place, bool) {
	parsed, ok := parsePostalCode(code)
	if !ok {
		return provider.Place{}, false
	}
	place, found := postal().byCode[parsed]
	return place, found
}

// CodesFor returns the codes belonging to a place, sorted.
//
// Sorted because the answer reaches a manifest and a report, and Go randomises
// map iteration on purpose. The registry is already held in code order, so this
// walk produces that order without sorting again.
func (Postal) CodesFor(place provider.Place) []string {
	var codes []string
	for _, entry := range postal().registry {
		if entry.place == place {
			codes = append(codes, entry.code)
		}
	}
	return codes
}

// WithDifferentPlace returns a real code belonging to some other place.
//
// It walks forward from the code it was given and wraps around, returning the
// first entry whose place differs. Walking rather than drawing keeps it a pure
// function of its input, which is what lets one seed reproduce a dataset byte
// for byte, and wrapping is what stops the last code in the registry from being
// the one case that fails.
//
// It refuses a code the registry does not carry. That refusal is the
// applicability answer, and the caller has to record it in the manifest rather
// than pass the value through unchanged and silently.
func (p Postal) WithDifferentPlace(code string) (string, error) {
	parsed, ok := parsePostalCode(code)
	if !ok {
		return "", fmt.Errorf("postal: the value is not a postal code")
	}
	registry := postal().registry
	start := sort.Search(len(registry), func(i int) bool {
		return registry[i].code >= parsed
	})
	if start == len(registry) || registry[start].code != parsed {
		return "", fmt.Errorf("postal: the postal registry does not carry this code")
	}

	here := registry[start].place
	for step := 1; step < len(registry); step++ {
		candidate := registry[(start+step)%len(registry)]
		if candidate.place != here {
			return candidate.code, nil
		}
	}
	// Only reachable if every code in the registry shares one place, which
	// would mean the extraction produced something nobody intended.
	return "", fmt.Errorf("postal: the postal registry holds only one place")
}

// parsePostalCode accepts the two written forms and returns the five digits.
//
// The value is not trimmed and not case folded. A code arriving with a space
// around it is a defect in whatever produced it, and quietly accepting it here
// would hide that from the very report this tool exists to produce.
func parsePostalCode(value string) (string, bool) {
	switch len(value) {
	case postalCodeLength:
	case postalPlusFourLength:
		if value[postalCodeLength] != '-' || !allDigits(value[postalCodeLength+1:]) {
			return "", false
		}
	default:
		return "", false
	}
	head := value[:postalCodeLength]
	if !allDigits(head) {
		return "", false
	}
	return head, true
}

func allDigits(value string) bool {
	for i := 0; i < len(value); i++ {
		if value[i] < '0' || value[i] > '9' {
			return false
		}
	}
	return len(value) > 0
}
