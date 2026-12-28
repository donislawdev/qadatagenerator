package i18n

// The keys of a recipe made from the description of an API (DEC-405).
const (
	// The offer on the empty screen.
	APIHeading Key = "api.heading"
	APISays    Key = "api.says"
	APIOpen    Key = "api.open"

	// The question which operation the recipe is for. APIWhich takes the name of
	// the file.
	APITitle     Key = "api.title"
	APIWhich     Key = "api.which"
	APIOperation Key = "api.operation"
	APISearch    Key = "api.search"
	APICounted   Key = "api.counted"
	APINothing   Key = "api.nothing"
	APIMake      Key = "api.make"

	// What a dialog says when no recipe came of it, and over what to know about
	// one that did.
	APINotMade Key = "api.not-made"
	APIAdvice  Key = "api.advice"
)

// apiKeys is every key of this file, for the reason pickKeys is.
var apiKeys = []Key{
	APIHeading, APISays, APIOpen, APITitle, APIWhich, APIOperation, APISearch, APICounted, APINothing, APIMake,
	APINotMade, APIAdvice,
}
