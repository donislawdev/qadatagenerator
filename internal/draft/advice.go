package draft

import (
	"strings"

	"github.com/donislawdev/qadatagenerator/internal/adapter/openapi"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

// What a person has to know about a recipe before using it. The words stand
// here because both surfaces say them, and a recipe that arrives with a warning
// on one of them and in silence on the other would be two answers.

// mostNamed is how many properties a sentence names before it says how many
// more there are.
const mostNamed = 5

// Warnings are the reasons the API would refuse the data of the recipe as it
// stands, one sentence each, and none when nothing is known to be wrong.
func (d Draft) Warnings() []string {
	var said []string
	var needed []string
	for _, one := range d.LeftOut {
		if one.Required {
			needed = append(needed, one.Name)
		}
	}
	if len(needed) > 0 {
		said = append(said, "the API requires "+some(needed)+", and a recipe cannot describe "+them(needed)+
			", so the API will refuse every record until you add "+them(needed)+" to the data yourself")
	}
	if len(d.Unmet) > 0 {
		said = append(said, "no value this build makes keeps the rules the description gives for "+some(d.Unmet)+
			", so write some that do under values in the recipe")
	}
	if d.List {
		said = append(said, "the API takes a list of these records in one request, and the requests this build writes "+
			"send one record each, so send the data file yourself")
	}
	return said
}

// Notes are what is worth knowing and stops nothing.
func (d Draft) Notes() []string {
	var said, extra []string
	for _, one := range d.LeftOut {
		if !one.Required {
			extra = append(extra, one.Name)
		}
	}
	if len(extra) > 0 {
		said = append(said, "the recipe leaves out "+some(extra)+", and a comment in it says why")
	}
	if d.List {
		// Everything below is about the requests.
		return said
	}
	if d.Media != "" {
		said = append(said, "the API takes "+d.Media+", and the requests say application/json, so change that header "+
			"if the API insists")
	}
	if d.Send.Guessed {
		said = append(said, "the description gives no address the requests can use, so they go to "+d.Send.Address+
			" until you put yours there")
	}
	switch names := d.Send.Filled; len(names) {
	case 0:
	case 1:
		said = append(said, "in the address of the requests the 1 stands for "+names[0]+", so replace it with one your API has")
	default:
		said = append(said, "in the address of the requests every 1 stands for a value to fill in, "+some(names)+
			", so replace them with ones your API has")
	}
	if d.Send.Auth == openapi.OtherAuth {
		said = append(said, "the API asks for "+d.Send.Scheme+", which the requests do not carry, so add it in the tool "+
			"that sends them")
	}
	return said
}

func some(names []string) string { return fault.Listed(firstFew(names)) }

// firstFew are the first names of a list, and how many more there are.
func firstFew(names []string) []string {
	if len(names) <= mostNamed {
		return names
	}
	return append(append([]string{}, names[:mostNamed]...), number(len(names)-mostNamed)+" more")
}

func them(names []string) string {
	if len(names) == 1 {
		return "it"
	}
	return "them"
}

// Size says how much the recipe describes: 12 fields in 2 tables.
func (d Draft) Size() string {
	return counted(d.Fields, "field") + " in " + counted(d.Tables, "table")
}

func counted(count int, thing string) string {
	if count == 1 {
		return "1 " + thing
	}
	return number(count) + " " + strings.TrimSpace(thing) + "s"
}
