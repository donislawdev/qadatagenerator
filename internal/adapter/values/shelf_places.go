package values

// The kinds that describe a place and are behind no scheme. A postal code has
// a scheme, so it stands with the other American schemes (scheme_us.go).
const (
	City   = "city"
	Region = "region"
)

// places are the kinds on the shelf TopicPlaces.
var places = map[string]generator{
	City: {entries: Source.cities, list: "cities", needs: placesOr("cities"),
		byLocale: true, fieldType: TypeString},
	Region: {entries: Source.regions, list: "regions", needs: placesOr("regions"),
		reads: whereRegionsFollowCities, byLocale: true, fieldType: TypeString},
}
