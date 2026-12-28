package guard

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	slashed "path"
	"sort"
)

// The register of which refusals carry which kind of failure.
//
// # Why this exists
//
// Two exit codes sit next to each other and mean different things. Code 3 says
// a document handed to the run is not valid. Code 5 says a document was read
// without trouble and what it asks for cannot be done. The difference decides
// what a person does next, and somebody else's pipeline branches on it.
//
// 🔴 The boundary was drawn on 2026-08-17 by walking the call sites once, by
// hand, and it was written into docs/09 as prose. Nothing held it. The bridge
// in the audit script compares the numbers and the names of the codes between
// the document and the table in the code, so it answers whether a code exists
// and never which ending gets which one. That is exactly how eight endings of
// one verb came to return the code for a recipe that cannot be satisfied while
// meaning that a file could not be read, with every guard green.
//
// So the sites are read from the tree, and every one of them has to be in the
// register below with the reason it carries the kind it carries. A new refusal
// is red until somebody says which side of the boundary it is on, and moving an
// existing one from one kind to the other is a visible edit rather than a
// character.

// RefusalKinds says, for every refusal either side of the boundary, why it
// carries the kind it does.
//
// 🔴 The reason is the whole entry. A register holding only the kind would say
// what the code already says, and would go on agreeing with it after somebody
// changed both. What it has to hold is the ARGUMENT, so that the next reader
// can tell a decision from a habit.
var RefusalKinds = map[string]string{
	// --- Config: a document handed to the run is not valid --------------------
	"internal/adapter/format.parentColumn Config":            "the recipe gives one entity a field and a relation of the same name, so the recipe is what has to change",
	"internal/adapter/format.objectFits Config":              "the recipe gives two things one name inside one object: two fields, one of them a dot deeper, or a field and an entity written in the same object. It also refuses a name leading through more objects than readers of JSON take. A name in the recipe or the form asked for is what has to change",
	"internal/adapter/format.SQLFits Config":                 "the recipe asks the sql form for a database this build does not write for, which is a setting. The reader of recipes and the command line refuse it first, so this side is reached by a recipe a screen built rather than a file",
	"internal/adapter/format.parentsHaveOneKey Config":       "the recipe asks the sql form for a relation whose parent has no primary key or one of several fields, which a statement cannot point at, so the key in the recipe or the form asked for is what has to change",
	"internal/adapter/format.nameFits Config":                "the recipe names a table or a column in a way the database it asks for refuses: a control character, or a name too long or ending in a space there. The name or the database asked for is what has to change",
	"internal/adapter/format.tablesFit Config":               "the recipe asks the sql form to create tables the database it names would not create: a key or a row longer than it holds, a name it would give a constraint longer than it takes, or numbers of more digits than its type. The lengths in the recipe, the database or the setting asking for tables is what has to change",
	"internal/adapter/format.oneName Config":                 "the recipe gives two names the database keeps as one, cut to the same 63 bytes in PostgreSQL or turned into the same capitals in Oracle, so the names in the recipe are what has to change",
	"internal/adapter/format.usableDelimiter Config":         "the recipe gives a delimiter the format cannot be split on: not one character, or a quote or a line end. Since 2026-10-26 the reader of recipes refuses the same value first, so this side is reached by a recipe a screen built rather than a file. Measured 2026-08-17: the same value given as a FLAG never gets here, because the command line refuses it earlier as a wrong invocation, so this side of the boundary is the recipe alone",
	"internal/adapter/format.usableEncoding Config":          "the recipe asks for an encoding this build does not write, which is a setting rather than a limit of the data",
	"internal/adapter/format.FileCollision Config":           "the recipe gives each of two tables a file of its own under names that differ only in the case of their letters, which Windows and macOS keep as one file, so one of the two names is what has to change",
	"internal/adapter/manifestjson.decode Config":            "the manifest is not a manifest, is one this build would not have written, or names a major version it cannot read. All three are the document being wrong",
	"internal/adapter/recipefile.Read Config":                "the recipe file is larger than a recipe this build reads or is not UTF-8 text, the same two refusals the reader of recipes gives as a problem with the document, so the file is what has to change",
	"internal/adapter/openapi.Operation.Refused Config":      "the operation asked for takes no body, or one in another form than JSON, so the description or the choice is what has to change",
	"internal/adapter/openapi.Document.schema Config":        "the body is described by more parts than this build puts together. The description is a document telling this tool what to make, so what it says is what has to change",
	"internal/adapter/openapi.readable Config":               "the description says it is written in UTF-16 or UTF-32, or is not UTF-8. It is a document telling this tool what to make, the same side as a recipe saved that way",
	"internal/adapter/openapi.tooMuch Config":                "the description is larger, deeper or wider than this build reads, the same side as a recipe past its limit",
	"internal/adapter/openapi.treeOf Config":                 "the description begins as JSON and is not complete JSON, so the document is broken",
	"internal/adapter/openapi.versioned Config":              "the file is not a description of an API in a version this build knows, so it is another document than the one asked for",
	"internal/adapter/openapi.yamlTree Config":               "the description cannot be read as YAML, so the document is broken",
	"internal/draft.maker.body Config":                       "the body has no property a recipe could fill, or more than a recipe should have. Nothing has been drawn yet, and the description or the choice of operation is what has to change",
	"internal/draft.only Config":                             "the description has no operation that takes data, so it is the wrong document for this question",
	"internal/draft.readsBack Config":                        "the recipe of the body would be larger than a recipe may be, so the description has to be cut down",
	"internal/draft.recordOf Config":                         "the body is not an object, or its description stops before saying what is in it, so the description or the choice of operation is what has to change",
	"internal/adapter/requests.Settings.Fits Config":         "the recipe or the file gives the entity that is sent no records, or more than the tool asked for can hold, so the number of records or the tool is what has to change",
	"internal/adapter/requests.Settings.tooMany Config":      "the same refusal as in Fits, asked once more when the damage is known, because the records sent again without it are counted too",
	"internal/adapter/requests.printable Config":             "the recipe or the file names an entity in a way curl cannot write in its table of answers, so the name or the tool is what has to change",
	"internal/adapter/responsefile.textOf Config":            "the response record is saved in an encoding this build does not read, so the file is what has to be saved again",
	"internal/adapter/responsefile.usable Config":            "the response record fails the model or names a major version this build does not speak, asked once whether it came as JSON or as a table",
	"internal/adapter/responsefile.tableOf Config":           "the table of results is empty, so the file is what has to change",
	"internal/adapter/responsefile.addLines Config":          "the table of results has cells that say nothing this build can compare, so the file is what has to change",
	"internal/adapter/responsefile.twoRuns Config":           "the table of results holds the answers of two runs one after the other, because the tool that wrote it added to a file that was there. The file is what has to be made again",
	"internal/adapter/responsefile.columnsOf Config":         "the header of the table of results names a column twice, or leaves out the row or both of the columns saying what happened to it, so the header is what has to change",
	"internal/adapter/responsefile.unparsed Config":          "the table of results is not comma separated text a reader can take apart, such as a quote left open. It is a document written for this command rather than the data being worked on, which is why sourcecsv gives the same fault the other kind",
	"internal/adapter/responsefile.misread.within Config":    "the response record is not JSON of the shape the format describes, names a member this build does not know in a version whose every member it knows, or carries two documents. Split out of decode on 2026-10-27, when a newer minor version started being read without the rule about member names (DEC-266)",
	"internal/adapter/responsefile.unreadableVersion Config": "the response record names a major version this build does not speak, so what its fields mean is not something this build can claim to know. One sentence for the two places that find it: before the record is read by the model and when a member nobody knows made the strict reading fail first",
	"internal/app/verify.dataset.place Config":               "a row of the response record names no entity in a dataset of several, an entity the manifest does not list, a row past the end of its table, or a place another row already answered. The record is the document in error, since the manifest was written by this tool and checked on the way back in (DEC-266)",
	"internal/adapter/store.usableName Config":               "the name comes from the recipe, and a name that cannot become a file is the recipe asking for something impossible before any data exists",
	"internal/adapter/store.Set.ownName Config":              "an entity is named after a file the run itself leaves, so the recipe asks for two things under one name. The names this tool reserves are fixed, which makes the recipe the only end anybody can move",
	"internal/adapter/store.Set.Commit Config":               "two names out of one recipe are one file on this system, found by asking the system once the first stands. Letters of two cases are refused before the run, and this is for the names only the file system knows to be one, such as an accent written two ways on macOS. The names in the recipe are what has to change",
	"internal/adapter/values.Source.Produce Config":          "the recipe names a generator this build does not have, which is a spelling in a document rather than a limit of the data",
	"internal/adapter/values.Source.entriesOf Config":        "the recipe asks for a list this build carries for no locale, so the pair of locale and field is what has to change. Called draw until 2026-10-26, when the draw and the domain of a unique column began reading the entries through one function",
	"internal/adapter/values.Source.entriesEither Config":    "the same as entriesOf, for a field drawing from two lists at once",
	"internal/adapter/values.Source.entriesDerived Config":   "the same as entriesOf, for a list this build makes out of two it carries, such as the surnames a Polish woman can bear",
	"internal/adapter/values.Source.fromType Config":         "the recipe declares a type this build produces no values for, or a length and bounds that do not hold together. Both are the declaration being wrong, the answer the plan gives about the same field, and this side is reached by a request that did not come through a plan",
	"internal/adapter/values.fitAddress Config":              "the recipe limits an email address to fewer characters than a letter, the at sign and a reserved domain need, so max_length in the declaration is what has to change",
	"internal/adapter/values.Source.password Config":         "the recipe limits a password to fewer characters than one of each of its four kinds needs, so max_length in the declaration is what has to change",
	"internal/adapter/values.spanOf Config":                  "the recipe gives a field described by type alone a length too short for its type, or bounds on a type that draws no number, so the declaration is what has to change",
	"internal/adapter/values.truthFits Config":               "the recipe limits a field declared as boolean to fewer characters than the word false has, so max_length in the declaration is what has to change",
	"internal/adapter/values.span.bound Config":              "the bounds the recipe gives are the wrong way round or leave the other end outside them. Either is the recipe asking for a range the column could not follow",
	"internal/adapter/values.span.within Config":             "the bounds the recipe gives make a number longer than the field accepts, so max_length or the bounds in the declaration is what has to change",
	"internal/adapter/values.span.units Config":              "a bound the recipe gives has more places than its type, more digits than a draw holds, or is no number at all, so the bound as written is what has to change",
	"internal/adapter/values.Source.postalCode Config":       "the recipe asks for postal codes in a locale this build has no register for, which is a setting of the recipe",
	"internal/adapter/values.Source.bic Config":              "the command asks for a bank code in a locale that names no country, so the locale as written is what has to change",
	"internal/adapter/values.Source.CheckSetting Config":     "the recipe or the command gives a generator a setting it does not declare, so the name of the setting as written is what has to change",
	"internal/adapter/values.checkPattern Config":            "the pattern the recipe or the command gives has nothing to draw, a character a pattern does not take, or a beginning a spreadsheet reads as a formula, so the pattern as written is what has to change",
	"internal/adapter/values.patternFits Config":             "the recipe limits a field to fewer characters than every value of its pattern has, so max_length or the pattern in the declaration is what has to change",
	"internal/adapter/values.setting.checkWhole Config":      "the recipe or the command gives a setting that takes a whole number something that is not one, or one outside its bounds, so the value as written is what has to change",
	"internal/adapter/values.setting.checkChoice Config":     "the recipe or the command gives a setting that takes one of a list a word that is not on it, so the value as written is what has to change",
	"internal/adapter/values.bcryptFits Config":              "the recipe limits a bcrypt hash to fewer characters than every hash has, so max_length in the declaration is what has to change",
	"internal/adapter/values.cardCVCFits Config":             "the recipe limits a card security code to fewer characters than the code of its card has, so max_length or the brand of the cards in the declaration is what has to change",
	"internal/adapter/values.disordered Config":              "the recipe or the command gives a first year, day or time after the last one, so one of the two as written is what has to change. Called expiryYearsInOrder until 2026-12-23, when dates and times began to be bounded the same way",
	"internal/adapter/values.momentSetting Config":           "the recipe or the command gives a day, a time of day or an offset that is not written the one way the setting takes, so the value as written is what has to change",
	"internal/adapter/values.moments.speak Config":           "the command asks for the name of a month or a day in a locale whose language this build has no names in, so the format or the locale is what has to change",
	"internal/adapter/values.moments.offsetOf Config":        "the recipe or the command gives an offset from UTC and a format that writes none, so one of the two is what has to change",
	"internal/adapter/values.hoursOf Config":                 "the same as disordered, for two times of a day, with the way to ask for hours that run past midnight",
	"internal/adapter/values.dated.short Config":             "the recipe limits a date or a time to fewer characters than the longest value of its range, so max_length or the format in the declaration is what has to change",
	"internal/adapter/values.expiry.fits Config":             "the recipe limits an expiry date to fewer characters than every date has, so max_length or the digits of the year in the declaration is what has to change",
	"internal/adapter/values.Source.bcryptPassword Config":   "the password a bcrypt hash is made from is longer than bcrypt reads. The generator of passwords never draws one, so it came from a list the recipe wrote under values, and that list is what has to change",
	"internal/domain/dateform.readable Config":               "the format the recipe or the command gives for a date or a time is empty or longer than a format may be, so the format as written is what has to change",
	"internal/domain/dateform.refused Config":                "the format the recipe or the command gives for a date or a time holds a letter that stands for nothing, a part its kind has none of, a part twice, or parts that cannot be told apart, so the format as written is what has to change. One function starts every one of these sentences, because each quotes the format",
	"internal/app/corrupt.somethingToDamage Config":          "the policy excludes every field there is, so the policy asks for damage it has itself made impossible",
	"internal/app/corrupt.UsablePerRow Config":               "per_row names something the engine does not know, which is a value in the policy",
	"internal/app/corrupt.shareOf Config":                    "policy.rows is not a share this build can read, or is outside nought to a hundred. Both are the policy being wrong",
	"internal/app/generate.inACircle Config":                 "the consistency rules of a table wait on each other in a circle, so the recipe describes an order of drawing that cannot exist (DEC-283)",
	"internal/app/generate.checkGenerators Config":           "the recipe names a generator this build does not have",
	"internal/app/generate.checkTyped Config":                "the value source refuses a field described by type alone whose length and bounds do not hold together, so the recipe declares a column no value can fill",
	"internal/app/generate.checkListed Config":               "an entry the recipe wrote under values is not of the type beside it or is longer than the field accepts, so the entry or the declaration is what has to change",
	"internal/app/generate.inDependencyOrder Config":         "the relations form a loop, so the recipe describes an order that cannot exist",
	"internal/app/generate.planEntity Config":                "an entity belongs to one this run does not produce, so the recipe names something that is not there",
	"internal/app/generate.refuseSecondParent Config":        "an entity belongs to more than one, and this build produces one relation per entity",
	"internal/app/generate.tooManyRows Config":               "the counts add up to more rows than this build can count, which is arithmetic in the recipe rather than a limit met while producing",
	"internal/app/validate.Run Config":                       "this is the verb whose whole answer is whether the recipe is valid",
	"internal/cli.recipeAt Config":                           "the recipe carries problems, and this verb was asked to produce data rather than to report on them",
	"internal/adapter/format.For Config":                     "the recipe asks for a format this build does not write",
	"internal/cli.usableFormat Config":                       "the run asks for a format this build does not write, from the recipe or from the flag that overrides it, and either way it is a document that cannot be acted on rather than one that cannot be met",
	"internal/take.Open Config":                              "the field separator is not one character. It is a setting somebody gave rather than data, and it is answered here a second time because a screen puts it under a cursor, where the empty value between two keystrokes would otherwise be a panic",

	// --- Data: a valid document asks for something that cannot be done --------
	"internal/adapter/manifestjson.bytesOf Data":             "the manifest is larger than this build reads back at once. The document is valid and this build cannot hold it, which is the other side of the boundary",
	"internal/adapter/provider/pl.outOfRange Data":           "a date of birth the request bound is a real day the PESEL scheme has no century for, so the request was read without trouble and cannot be met. Reached by quick with a date of birth typed by hand, which is checked for its shape and not against the scheme. Given its kind on 2026-11-02, when it reached the surface as a defect of the tool (B-345)",
	"internal/adapter/responsefile.bytesOf Data":             "the response record is larger than this build reads at once, or grew past that while being read, for the same reason as the manifest above",
	"internal/adapter/responsefile.addLines Data":            "the table of results has more rows than this build reads at once. The table is valid and this build cannot hold it, as with a record that is too large",
	"internal/adapter/sourcecsv.File.changedUnderneath Data": "the source file changed while it was being read. 🔴 The file is the DATA being worked on rather than a document telling this tool what to do, which is where DEC-172 draws the line",
	"internal/adapter/sourcecsv.File.openAndReadHeader Data": "the source file is empty, and an empty file is data this mode cannot work with rather than an invalid instruction",
	"internal/adapter/sourcecsv.File.readFailure Data":       "the source file cannot be read as comma separated data. Still the payload rather than a document of ours, so it stays on this side",
	"internal/adapter/sourcecsv.File.regular Data":           "the source is a directory, a device or a pipe rather than a file. It is still the payload this mode was pointed at, and the refusal says what it would have to be instead",
	"internal/adapter/sourcecsv.File.tooLong Data":           "a record of the source file runs past the longest this mode reads. The file is the payload, and the usual cause is a quote broken in it rather than an instruction somebody wrote",
	"internal/adapter/sourcecsv.File.tooWide Data":           "the source file has more columns than this mode reads. A property of the payload rather than of any setting, the same side as an empty file",
	"internal/adapter/sourcecsv.File.notText Data":           "the source file holds a zero byte, so it is a picture, an archive or a program chosen by mistake. A property of the payload, the same side as a file that cannot be read as comma separated data",
	"internal/adapter/sourcecsv.File.notUTF8 Data":           "a field of the source file holds bytes UTF-8 text cannot, so the file is in an encoding this build does not read. A property of the payload, the same side as the one that announces its encoding",
	"internal/adapter/sourcecsv.File.saved Data":             "the source file says it is written in UTF-16 or UTF-32, which this build does not read. A property of the payload, the same side as a file that is not comma separated text",
	"internal/adapter/sourcecsv.File.survey Data":            "the source file has a header and no records, so there is nothing to damage",
	"internal/adapter/sourcecsv.usableHeader Data":           "a column of the source file has no name or repeats one, which the manifest could not then point at",
	"internal/cli.valuesFromInput Data":                      "the text on standard input says it is written in UTF-16 or UTF-32, which this build does not read. The values are what inspect is asked about, so they are the payload rather than a document telling it what to do",
	"internal/adapter/values.Source.Produce Data":            "the value a generator produced is longer than the field accepts. The recipe is valid and cannot be satisfied by what this generator draws",
	"internal/adapter/values.Source.pick Data":               "no entry of the list is short enough for the length this field accepts",
	"internal/app/generate.reachable Data":                   "the count of a child cannot be reached by any deal of its parents, so the recipe is valid and its arithmetic does not work out",
	"internal/app/generate.withinReach Data":                 "the relation reads correctly and asks for more rows than this build can hold a plan for, which is the engine answering whether a run can be carried out rather than the reader answering whether a recipe is well formed",
	"internal/cli.alsoAskTheEngine Config":                   "the engine found something wrong with the recipe that the reader of the document could not see, and it is counted with the rest of the problems because it is one of them. A refusal saying instead that a correct recipe cannot be carried out never reaches here and leaves as a warning beside an answer of yes",
	"internal/app/generate.checkDomains Data":                "the values of a field are known and are fewer than its rows need, a unique one or none at all, so the recipe is valid and asks for more than it can have. The plan says it before a row is written since 2026-10-26",
	"internal/app/generate.checkKey Data":                    "the fields of the primary key can make fewer different keys than the table has rows, which is the same answer as checkDomains for the key held whole",
	"internal/app/generate.tableRun.walkUnique Data":         "a unique field ran out of values while drawing, which is the definition of a valid recipe that cannot be satisfied. Called uniqueValue until 2026-10-26, when running out of luck began to walk to a free value where the values are known",
	"internal/app/generate.keySet.walk Data":                 "the primary key ran out of keys while building rows again, the same answer as walkUnique for the key held whole",
	"internal/cli.inspectTooMuch Data":                       "the text or the values handed to inspect are more than one request reads. They are the payload being checked rather than an instruction somebody wrote, so they stay on the side a source file past its limits is on (DEC-172, DEC-379)",
}

// FaultSite is one place in the product that refuses with a kind, named the way
// a register can name it.
type FaultSite struct {
	// Package is the directory relative to the module root.
	Package string
	// Function is where the refusal is, with the receiver type when it is a
	// method, so that two functions of one package stay apart.
	Function string
	// Kind is Config or Data, spelled as it is in the source.
	Kind string
}

// Key is how the register names this site. It leaves the line number out on
// purpose: a line moves whenever anything above it changes, and a register
// keyed by line would need editing for reasons that have nothing to do with
// refusals.
func (s FaultSite) Key() string {
	return s.Package + "." + s.Function + " " + s.Kind
}

// BoundaryKinds are the two kinds this guard is about. The others are left
// alone deliberately: nobody confuses a read that failed with a recipe that
// cannot be satisfied, and a register covering everything would be a register
// nobody keeps.
var BoundaryKinds = map[string]bool{"Config": true, "Data": true}

// FaultSites reads the tree and returns every refusal carrying one of the two
// kinds either side of the boundary.
//
// # What it does not cover
//
// A kind held in a variable or handed in as a parameter, and a refusal built
// outside a function. Both are possible, neither is how any refusal in this
// tree is written today, and a guard that quietly covered less than it looks
// like is worse than one that says where it stops.
func FaultSites(root string) ([]FaultSite, error) {
	var sites []FaultSite
	walkErr := eachProductFile(root, "internal", func(path, name string) error {
		found, err := faultSitesIn(path, slashed.Dir(name))
		sites = append(sites, found...)
		return err
	})
	if walkErr != nil {
		return nil, walkErr
	}

	sort.Slice(sites, func(i, j int) bool { return sites[i].Key() < sites[j].Key() })
	return unique(sites), nil
}

func faultSitesIn(path, pkg string) ([]FaultSite, error) {
	parsed, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}

	var sites []FaultSite
	for _, declaration := range parsed.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok {
			continue
		}
		name := functionName(function)
		ast.Inspect(function.Body, func(node ast.Node) bool {
			if kind, found := boundaryKindOf(node); found {
				sites = append(sites, FaultSite{Package: pkg, Function: name, Kind: kind})
			}
			return true
		})
	}
	return sites, nil
}

// boundaryKindOf answers whether this node is a refusal carrying one of the two
// kinds, and which one.
func boundaryKindOf(node ast.Node) (string, bool) {
	call, ok := node.(*ast.CallExpr)
	if !ok || len(call.Args) == 0 {
		return "", false
	}
	called, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || called.Sel.Name != "New" && called.Sel.Name != "Wrap" {
		return "", false
	}
	if pkg, ok := called.X.(*ast.Ident); !ok || pkg.Name != "fault" {
		return "", false
	}
	kind, ok := call.Args[0].(*ast.SelectorExpr)
	if !ok || !BoundaryKinds[kind.Sel.Name] {
		return "", false
	}
	return kind.Sel.Name, true
}

func functionName(function *ast.FuncDecl) string {
	if function.Recv == nil || len(function.Recv.List) == 0 {
		return function.Name.Name
	}
	return receiverName(function.Recv.List[0].Type) + "." + function.Name.Name
}

func receiverName(expr ast.Expr) string {
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return "?"
}

// unique collapses the several refusals one function may carry of one kind into
// a single entry, because the register answers about a decision and one
// function makes that decision once.
func unique(sites []FaultSite) []FaultSite {
	var kept []FaultSite
	seen := map[string]bool{}
	for _, site := range sites {
		if seen[site.Key()] {
			continue
		}
		seen[site.Key()] = true
		kept = append(kept, site)
	}
	return kept
}

// FaultBoundary holds the sites found in the tree against the register and
// reports what does not line up, in both directions.
func FaultBoundary(sites []FaultSite) []string {
	var findings []string
	present := map[string]bool{}
	for _, site := range sites {
		present[site.Key()] = true
		if _, listed := RefusalKinds[site.Key()]; !listed {
			findings = append(findings, fmt.Sprintf(
				"%s refuses with fault.%s and the register does not say why. Exit code 3 says a "+
					"document is not valid and code 5 says a valid one cannot be satisfied, so this "+
					"needs an entry saying which of the two it is",
				site.Package+"."+site.Function, site.Kind))
		}
	}
	for key := range RefusalKinds {
		if !present[key] {
			findings = append(findings, fmt.Sprintf(
				"the register describes %q, which no longer refuses that way. Remove it rather "+
					"than leaving an answer about something that is not there", key))
		}
	}
	sort.Strings(findings)
	return findings
}
