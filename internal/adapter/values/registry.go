package values

// The registry: every generator this build has, gathered from the files that
// declare them.
//
// # Why it is spread over files and gathered here
//
// A kind of value is one entry. Until 2026-12-15 every entry stood in one
// literal, beside a second map saying what type each one produces, and the
// shelves were a closed list of constants repeated in four files
// (docs/ANALIZA-SKALA.md, P3 and P4, DEC-372). At the size this tool is heading
// for, hundreds of kinds, that is one file too long to read and six lists to
// extend in step. So each shelf of kinds with no scheme is a file of its own
// (shelf_*.go), the kinds behind a scheme are a file per country of their
// provider (scheme_*.go), and this file is the only list of those files.
//
// # What keeps a file from being left out
//
// A map of kinds that is not named below is used by nothing, and the linter
// this repository runs refuses a variable nothing uses (unused, enabled in
// .golangci.yml). A name declared in two files is refused by
// TestNoKindIsDeclaredTwice.

// shelf is one heading a list of every kind puts the kinds with no scheme
// under.
type shelf struct {
	// topic names the shelf. The window words it through the catalogue, under
	// a key built from it (i18n.ShelfKey).
	topic string
	// kinds are the generators that stand on it.
	kinds map[string]generator
}

// The shelves a generator without a scheme can stand on. Constants, so that a
// typo in another package fails to build rather than naming a shelf nobody has.
const (
	TopicPeople   = "people"
	TopicPlaces   = "places"
	TopicAccounts = "accounts"
	// TopicCommerce is what a shop or an invoice holds that is not a person,
	// a place or an account, such as the code of a product.
	TopicCommerce = "commerce"
	// TopicDates is the dates and the times of day that belong to nobody and
	// to nothing in particular, such as the day an order was placed.
	TopicDates = "dates"
)

// shelves are the shelves in the order a list of every kind shows them. A new
// shelf is a constant above, one line here, a file of its kinds and its word in
// the catalogue.
var shelves = []shelf{
	{TopicPeople, people},
	{TopicPlaces, places},
	{TopicAccounts, accounts},
	{TopicDates, dates},
	{TopicCommerce, commerce},
}

// schemeKinds are the generators behind a scheme. They stand on no topic,
// because the scheme says where they belong (quick.Group), so they are split
// into files by the country of their provider only for whoever reads them.
var schemeKinds = []map[string]generator{polishSchemes, americanSchemes, internationalSchemes}

// registered is one entry of the registry together with the shelf it stands
// on, which is empty for a generator behind a scheme.
//
// The shelf is not a field an entry writes, because the file the entry stands
// in already says it, and a field would be a second answer that could differ.
type registered struct {
	generator
	topic string
}

// producers is the registry. It is a map rather than a switch so that the list
// of names and the list of implementations cannot drift apart.
//
// It is gathered when the package starts. That is a copy of a few dozen
// entries and nothing more: no file is read and nothing is computed, which is
// the line DEC-371 draws between this and a register of reference data. A name
// declared in two files keeps its first entry here and is refused by a test,
// rather than stopping the program before main.
var producers = gathered()

func gathered() map[string]registered {
	all := map[string]registered{}
	for _, on := range shelves {
		for name, kind := range on.kinds {
			if _, taken := all[name]; !taken {
				all[name] = registered{generator: kind, topic: on.topic}
			}
		}
	}
	for _, kinds := range schemeKinds {
		for name, kind := range kinds {
			if _, taken := all[name]; !taken {
				all[name] = registered{generator: kind}
			}
		}
	}
	return all
}

// Topics are the shelves of the kinds with no scheme, in the order a list of
// every kind shows them.
func Topics() []string {
	topics := make([]string, len(shelves))
	for i, on := range shelves {
		topics[i] = on.topic
	}
	return topics
}
