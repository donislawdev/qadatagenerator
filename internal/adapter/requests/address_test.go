package requests_test

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/donislawdev/qadatagenerator/internal/adapter/requests"
	"github.com/donislawdev/qadatagenerator/internal/domain/recipe"
	"github.com/donislawdev/qadatagenerator/internal/fault"
)

func entityOf(name, parent string, fields ...string) recipe.Entity {
	made := recipe.Entity{Name: name}
	for _, field := range fields {
		made.Fields = append(made.Fields, recipe.Field{Name: field, Type: "string"})
	}
	if parent != "" {
		made.Parents = []recipe.Parent{{Entity: parent}}
	}
	return made
}

// shop is orders with their lines, and a table that belongs to nobody.
func shop() recipe.Recipe {
	return recipe.Recipe{Locale: "en-US", Seed: "s", Entities: []recipe.Entity{
		entityOf("order", "", "id"), entityOf("line", "order", "id"), entityOf("shop=1", "", "id")}}
}

// onlyOrders is orders with their lines and nothing else.
func onlyOrders() recipe.Recipe {
	rec := shop()
	rec.Entities = rec.Entities[:2]
	return rec
}

func askFor(addresses ...string) requests.Wanted {
	return requests.Wanted{Tool: requests.Curl, Addresses: addresses}
}

// An address goes with the entity it was written for, and one written alone goes
// with the only entity it can be for.
func TestAnAddressGoesWithTheEntityItWasWrittenFor(t *testing.T) {
	for _, c := range []struct {
		name    string
		rec     recipe.Recipe
		written []string
		want    []requests.Address
	}{
		{"alone", onlyOrders(), []string{" http://h/o?a=b&c=d "}, []requests.Address{{Entity: "order", URL: "http://h/o?a=b&c=d"}}},
		{"named", shop(), []string{"order = HTTPS://h:1/o"}, []requests.Address{{Entity: "order", URL: "HTTPS://h:1/o"}}},
		{"in numbers", onlyOrders(), []string{"http://[::ffff:10.0.0.1]:8080/%C5%82"},
			[]requests.Address{{Entity: "order", URL: "http://[::ffff:10.0.0.1]:8080/%C5%82"}}},
		{"a name of a container", onlyOrders(), []string{"http://my_api-1.local?a[]=1"},
			[]requests.Address{{Entity: "order", URL: "http://my_api-1.local?a[]=1"}}},
		{"for a name with an equals sign in it", shop(), []string{"shop=1=http://h/s"},
			[]requests.Address{{Entity: "shop=1", URL: "http://h/s"}}},
		{"two, in the order of the recipe", shop(), []string{"line=http://h/l", "order=http://h/o"},
			[]requests.Address{{Entity: "order", URL: "http://h/o"}, {Entity: "line", URL: "http://h/l"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := settled(t, c.rec, askFor(c.written...)); !slices.Equal(got.To, c.want) {
				t.Errorf("the addresses are %v, want %v", got.To, c.want)
			}
		})
	}
	if left := settled(t, shop(), askFor("order=http://h/o")).NotSent(shop()); !slices.Equal(left, []string{"shop=1"}) {
		t.Errorf("%v would not be sent, want the table that belongs to nobody", left)
	}
}

// 🔴 What cannot be carried out is refused before anything is written, in words
// that name what was wrong, and a password in an address is refused without
// being repeated.
func TestAnAddressNothingCanBeSentToIsRefused(t *testing.T) {
	for _, c := range []struct {
		written string
		says    string
	}{
		{"", "empty address"}, {"localhost:8080/o", "does not begin with http:// or https://"},
		{"ftp://h/o", "does not begin with"}, {"//h/o", "does not begin with"}, {"http://", "does not name a server"},
		{"http:///o", "does not name a server"}, {"http://h:0/o", "does not name a server"},
		{"http://h:70000/o", "does not name a server"}, {"http://h:/o", "does not name a server"},
		{"http://h:x/o", "does not name a server"}, {"http://[::1/o", "does not name a server"},
		{"http://h:+80/o", "does not name a server"}, {"http://a,b/o", "does not name a server"},
		{"http://-/o", "does not name a server"}, {"http://[::1]80/o", "does not name a server"},
		{"http://[a]/o", "does not name a server"}, {"http://[::1]:0", "does not name a server"},
		{"http://h/100%", "% without two digits"}, {"http://h/?a=%zz", "% without two digits"},
		{"http://h/o#top", "after #"}, {"http://h/a b", "holds ' '"}, {"http://h/{{id}}", "holds '{'"},
		{"http://h/${id}", "holds '{'"}, {"http://h/za\U0000017c", "holds '\U0000017c'"}, {"http://h/\"x", "holds '\"'"},
		{"http://h/a\nb", `holds '\n'`}, {`http://h\o`, `holds '\\'`}, {"http://ann:hunter2@h/o", "user name or a password"},
		{"ann:hunter2@h/o", "user name or a password"}, {"http://ann@h", "user name or a password"},
		{"http:/ann:hunter2@h/o", `"...@h/o" does not begin with`}, {"http:/ann:hunter2@h/{", `"...@h/{" holds '{'`},
		{"http://h/o?token=hunter2#top", `"http://h/o?..." has a part after #`},
		{"http://h/o?mail=a@b&api_key=hunter2#x", "after #"}, {"h/o?key=hunter2", `"h/o?..." does not begin with`},
	} {
		_, err := askFor("order=" + c.written).For(shop())
		if fault.KindOf(err) != fault.Usage || !strings.Contains(fault.Says(err), c.says) || fault.InsteadOf(err) == "" {
			t.Errorf("%q was answered with %v, want it to say %q", c.written, err, c.says)
		}
		if err != nil && strings.Contains(err.Error()+fault.InsteadOf(err), "hunter2") {
			t.Errorf("%q: the refusal repeats the password: %v", c.written, err)
		}
		if alone := requests.CheckAddress(" " + c.written); fault.Says(alone) != fault.Says(err) {
			t.Errorf("%q alone was answered with %v, and with its entity with %v", c.written, alone, err)
		}
	}
	if err := requests.CheckAddress(requests.ExampleAddress); err != nil {
		t.Errorf("the address shown as an example is refused: %v", err)
	}
}

func TestAddressesThatDoNotSayWhoseTheyAreAreRefused(t *testing.T) {
	for _, c := range []struct {
		name    string
		rec     recipe.Recipe
		written []string
		says    string
	}{
		{"none", shop(), nil, "nowhere to go"},
		{"alone with several to choose from", shop(), []string{"http://h/o"}, "more than one entity to choose from: order and shop=1"},
		{"for nobody", shop(), []string{"customer=http://h/o"}, `"customer"`},
		{"twice", shop(), []string{"order=http://h/a", "order=http://h/b"}, `two addresses were given for "order"`},
		{"without its scheme", onlyOrders(), []string{"h:80/o?a=b"}, "does not begin with"},
	} {
		_, err := askFor(c.written...).For(c.rec)
		if fault.KindOf(err) != fault.Usage || !strings.Contains(fault.Says(err), c.says) || fault.InsteadOf(err) == "" {
			t.Errorf("%s: answered with %v, want it to say %q", c.name, err, c.says)
		}
	}
}

// Every other word that is chosen from a list is refused with the list.
func TestAWordOutsideItsListIsRefusedWithTheList(t *testing.T) {
	for _, c := range []struct {
		wanted  requests.Wanted
		instead string
	}{
		{requests.Wanted{Tool: "soap"}, "postman, bruno, curl, k6 and jmeter"},
		{requests.Wanted{Tool: "Postman"}, "small and capital letters"},
		{requests.Wanted{Tool: requests.Curl, Method: "GET", Addresses: []string{"order=http://h"}}, "POST, PUT and PATCH"},
		{requests.Wanted{Tool: requests.Curl, Method: "post", Addresses: []string{"order=http://h"}}, "POST, PUT and PATCH"},
		{requests.Wanted{Tool: requests.Curl, Auth: "basic", Addresses: []string{"order=http://h"}}, requests.TokenVariable},
	} {
		_, err := c.wanted.For(shop())
		if fault.KindOf(err) != fault.Usage || !strings.Contains(fault.InsteadOf(err), c.instead) {
			t.Errorf("%+v was answered with %v, %s", c.wanted, err, fault.InsteadOf(err))
		}
	}
	if asked, err := (requests.Wanted{Addresses: []string{"nonsense"}}).For(shop()); err != nil || asked.Asked() {
		t.Errorf("nobody asked for requests, and the answer was %+v, %v", asked, err)
	}
}

// A name curl cannot write is refused before the run, and only where it would be
// written: another tool takes it, and so does curl when the entity is not sent.
func TestANameCurlCannotWriteIsRefusedBeforeTheRun(t *testing.T) {
	rec := onlyOrders()
	rec.Entities = append(rec.Entities, entityOf("a\\b", "", "id"))
	if _, err := askFor("order=http://h/o").For(rec); err != nil {
		t.Errorf("an entity nobody sends stopped the run: %v", err)
	}
	rec.Entities[1].Name = "li\\ne"
	if _, err := askFor("order=http://h/o").For(rec); fault.KindOf(err) != fault.Config ||
		!strings.Contains(err.Error(), `li\\ne`) {
		t.Errorf("an entity inside the ones that are sent was answered with %v", err)
	}
	for _, tool := range requests.Names() {
		if _, err := (requests.Wanted{Tool: tool, Addresses: []string{"order=http://h/o"}}).For(rec); (err != nil) != (tool == requests.Curl) {
			t.Errorf("%s was answered with %v", tool, err)
		}
	}
}

// An address that hands somebody a key is found by the name of the part it is in.
func TestAPartOfAnAddressThatLooksLikeASecretIsNamed(t *testing.T) {
	for address, want := range map[string]string{
		"http://h/o": "", "http://h/o?page=1&size=2": "", "http://h/token/o": "", "http://h/o?API_KEY=1": "API_KEY",
		"http://h/o?page=1&accessToken=x": "accessToken", "http://h/o?key=x": "key", "http://h/o?monkey=x": "",
		"http://h/o?token=": "", "http://h/o?X-Amz-Signature=1": "X-Amz-Signature",
	} {
		if got := (requests.Address{URL: address}).SecretIn(); got != want {
			t.Errorf("%s: %q was named, want %q", address, got, want)
		}
	}
}

// numbers is a server given as an address of IPv6.
var numbers = regexp.MustCompile(`//\[[^\]/]*\]`)

// FuzzAnAddressIsSentAsWrittenOrRefused holds that an address is either refused,
// with something to do, or goes into the files as it was written and names a
// server.
func FuzzAnAddressIsSentAsWrittenOrRefused(f *testing.F) {
	for _, written := range []string{"http://localhost:8080/o", "order=https://h/?a=b", "", "=", "order=", "a=b=c",
		"http://u:p@h", "http://[::1]:1/", "https://h/%zz", "http://h/%", "HTTP://H", "http://h?@", "x:y"} {
		f.Add(written)
	}
	f.Fuzz(func(t *testing.T, written string) {
		for _, rec := range []recipe.Recipe{shop(), onlyOrders()} {
			settings, err := askFor(written).For(rec)
			if err != nil {
				if fault.KindOf(err) != fault.Usage || fault.InsteadOf(err) == "" {
					t.Fatalf("%q was refused as %v", written, err)
				}
				continue
			}
			address := settings.To[0].URL
			// Numbers inside the brackets are not counted here, only by whoever sends.
			read, err := url.Parse(numbers.ReplaceAllString(address, "//[::1]"))
			if err != nil || read.Hostname() == "" || read.User != nil || !strings.HasSuffix(strings.TrimSpace(written), address) {
				t.Fatalf("%q was taken as %q, read %v, %v", written, address, read, err)
			}
			if strings.ContainsAny(address, "\"\\{}`<> \n\r\t#") {
				t.Fatalf("%q was taken with a character a tool reads as its own", address)
			}
		}
	})
}
