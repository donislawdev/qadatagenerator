package guard

// programParts is the architecture, written from the bottom up.
//
// # Why a table of what is allowed
//
// Until 2026-12-21 this was a list of what is forbidden, one entry per part
// somebody had thought of. A new package had no entry, so it could import
// anything and be imported by anything, and nothing said so. Here a package
// that belongs to no part is a finding, so the question of where it lives is
// asked on the day it is written.
var programParts = []part{
	{
		name: "failure kinds", packages: []string{"internal/fault"}, pure: true,
		why: "the kind of a failure sits under everything else, so it can depend on nothing of ours",
	},
	{
		name: "versions", packages: []string{"internal/version"}, pure: true,
		why: "every part reads the version numbers, so they may know none of them",
	},
	{
		name: "command words", packages: []string{"internal/commandline"}, pure: true,
		why: "writing a command down for a person to copy is one rule for both surfaces, so it may know neither",
	},
	{
		name: "example recipes", packages: []string{"examples"}, pure: true,
		why: "the examples are files carried in the program and nothing more",
	},
	{
		name: "licences", packages: []string{"internal/license"}, uses: []string{"versions"},
		why: "the register of what ships is a list of facts, which may not depend on who asks for it",
	},
	{
		name: "domain", packages: []string{"internal/domain/..."}, pure: true,
		uses: []string{"failure kinds"},
		among: map[string][]string{
			"internal/domain/catalog":  {"internal/domain/capability"},
			"internal/domain/manifest": {"internal/domain/catalog"},
			"internal/domain/mutator": {"internal/domain/catalog", "internal/domain/dataset",
				"internal/domain/provider", "internal/domain/recipe", "internal/domain/seed"},
			"internal/domain/provider": {"internal/domain/capability", "internal/domain/seed"},
			"internal/domain/recipe":   {"internal/domain/capability", "internal/domain/jsontext"},
			"internal/domain/request":  {"internal/domain/catalog", "internal/domain/manifest"},
		},
		why: "the domain knows nothing about files, formats, the command line or the window",
	},
	{
		name: "use cases", packages: []string{"internal/app/..."}, pure: true,
		uses: []string{"domain", "versions", "failure kinds"},
		why: "a use case takes what it needs as a port, does not know where the data comes from, " +
			"and never runs another use case",
	},
	{
		name: "adapters", packages: []string{"internal/adapter/..."},
		uses: []string{"use cases", "domain", "versions", "failure kinds"},
		among: map[string][]string{
			"internal/adapter/i18n":         {"internal/adapter/provider/corpus"},
			"internal/adapter/manifestjson": {"internal/adapter/boundedfile", "internal/adapter/textmark"},
			"internal/adapter/provider/us":  {"internal/adapter/provider/corpus"},
			"internal/adapter/openapi": {"internal/adapter/boundedfile", "internal/adapter/textmark",
				"internal/adapter/yamlbounds"},
			"internal/adapter/recipefile": {"internal/adapter/recipeyaml", "internal/adapter/store",
				"internal/adapter/textmark"},
			"internal/adapter/recipeyaml": {"internal/adapter/textmark", "internal/adapter/yamlbounds"},
			// A request holds a record the way a file of lines does, and stands beside it.
			"internal/adapter/requests": {"internal/adapter/format", "internal/adapter/store"},
			"internal/adapter/responsefile": {"internal/adapter/boundedfile", "internal/adapter/csvfault",
				"internal/adapter/textmark"},
			"internal/adapter/sourcecsv": {"internal/adapter/csvfault", "internal/adapter/textmark"},
			"internal/adapter/values": {"internal/adapter/provider/corpus", "internal/adapter/provider/intl",
				"internal/adapter/provider/pl", "internal/adapter/provider/us"},
		},
		why: "an adapter knows one side of the outside world, and nothing of who uses it or of the adapter beside it",
	},
	{
		name: "damaging", packages: []string{"internal/damage"},
		uses: []string{"adapters", "use cases", "domain", "versions", "failure kinds"},
		why:  "breaking records is one assembly for both pillars and both surfaces, so it may know none of them",
	},
	{
		name: "take and corrupt", packages: []string{"internal/take"},
		uses: []string{"damaging", "adapters", "use cases", "domain", "versions", "failure kinds"},
		why:  "both surfaces run this one mode, which it cannot serve while knowing either",
	},
	{
		name: "producing a recipe", packages: []string{"internal/produce"},
		uses: []string{"damaging", "adapters", "use cases", "domain", "licences", "versions", "failure kinds"},
		why:  "both surfaces run this one mode, which it cannot serve while knowing either",
	},
	{
		name: "drafting a recipe", packages: []string{"internal/draft"},
		uses: []string{"adapters", "use cases", "domain", "versions", "failure kinds"},
		why:  "both surfaces make a recipe from the description of an API this one way (DEC-405)",
	},
	{
		name: "quick values", packages: []string{"internal/quick"},
		uses: []string{"adapters", "use cases", "domain", "failure kinds"},
		why:  "both surfaces run this one mode, which it cannot serve while knowing either",
	},
	{
		name: "checking values", packages: []string{"internal/inspect"},
		uses: []string{"quick values", "adapters", "domain"},
		why:  "both surfaces run this one mode, which it cannot serve while knowing either (DEC-379)",
	},
	{
		name: "words of the modes", packages: []string{"internal/quick/words", "internal/inspect/words"},
		uses: []string{"checking values", "quick values", "adapters", "domain"},
		why:  "the words both surfaces say about a value are written once, below both",
	},
	{
		name: "permission of assistants", packages: []string{"internal/assistants"},
		uses: []string{"adapters", "command words", "failure kinds"},
		why: "what an AI assistant may do is one file that both surfaces write and the server only reads, " +
			"so it may know none of the three (DEC-406)",
	},
	{
		name: "assistant protocol", packages: []string{"internal/mcp/protocol"},
		why: "a protocol is the same whatever is served over it, so it knows nothing of this program",
	},
	{
		name: "server for assistants", packages: []string{"internal/mcp"},
		uses: []string{"assistant protocol", "permission of assistants", "producing a recipe", "quick values",
			"adapters", "use cases", "domain", "command words", "example recipes", "versions", "failure kinds"},
		why: "an assistant is answered by the command line, which starts this server and hands itself over, " +
			"so the server may not import it",
	},
	{
		name: "command line", packages: []string{"internal/cli"},
		uses: []string{"server for assistants", "permission of assistants", "words of the modes", "checking values", "quick values", "drafting a recipe", "producing a recipe",
			"take and corrupt", "damaging", "adapters", "use cases", "domain", "licences",
			"command words", "versions", "failure kinds"},
		why: "the two surfaces run the same logic and never each other",
	},
	{
		name: "window values",
		packages: []string{"internal/gui/appicon", "internal/gui/assets", "internal/gui/prose",
			"internal/gui/socialcard", "internal/gui/theme"},
		why: "colours, sizes, pictures and the shape of a sentence are values, so they know nothing that is drawn with them",
	},
	{
		name: "window drawing", packages: []string{"internal/gui/paint"}, uses: []string{"window values"},
		why: "the one place that turns a value of the look into something drawn, so it may know no control and no screen",
	},
	{
		name: "window work", packages: []string{"internal/gui/background", "internal/gui/kept"},
		uses: []string{"producing a recipe", "take and corrupt", "failure kinds"},
		why:  "running work beside the window is the same for every screen, so it may know none of them",
	},
	{
		name: "window controls", packages: []string{"internal/gui/parts"},
		uses: []string{"window drawing", "window values"},
		why: "a control gets its words and its values from the screen that shows it, which is what lets " +
			"the catalogue of controls draw it alone",
	},
	{
		name: "window look", packages: []string{"internal/gui/fynetheme"},
		uses: []string{"window drawing", "window values", "adapters"},
		why:  "the look handed to the toolkit is one for the whole window, so it may know no screen",
	},
	{
		name: "window frame", packages: []string{"internal/gui/shell"},
		uses: []string{"window controls", "window drawing", "window values"},
		why:  "the frame holds any screen, so it may know none of them by name",
	},
	{
		name: "shared by screens",
		packages: []string{"internal/gui/damageparts", "internal/gui/outward", "internal/gui/pick",
			"internal/gui/requestparts", "internal/gui/running"},
		uses: []string{"window frame", "window controls", "window work", "window drawing", "window values",
			"damaging", "adapters", "domain", "command words", "failure kinds"},
		among: map[string][]string{
			"internal/gui/running": {"internal/gui/damageparts", "internal/gui/outward"},
		},
		why: "what several screens share may know none of them",
	},
	{
		name: "screens",
		packages: []string{"internal/gui/about", "internal/gui/inspectview", "internal/gui/manifestview",
			"internal/gui/quickview", "internal/gui/recipeview", "internal/gui/settingsview", "internal/gui/takeview"},
		uses: []string{"shared by screens", "window controls", "window work", "window drawing", "window values",
			"words of the modes", "checking values", "quick values", "drafting a recipe", "producing a recipe", "take and corrupt",
			"permission of assistants",
			"damaging", "adapters", "use cases", "domain", "licences", "example recipes", "command words",
			"versions", "failure kinds"},
		why: "a screen never knows another screen, so each can be rebuilt without reading the rest",
	},
	{
		name: "catalogue of controls", packages: []string{"internal/gui/catalogue"},
		uses: []string{"screens", "shared by screens", "window frame", "window controls", "window drawing",
			"window values", "adapters"},
		why: "the catalogue shows what the window is made of, so only the list of screens and the program may know it",
	},
	{
		name: "states of the screens", packages: []string{"internal/gui/screens"},
		uses: []string{"catalogue of controls", "screens", "shared by screens", "window frame", "window work",
			"window drawing", "quick values", "producing a recipe", "take and corrupt", "damaging", "adapters",
			"permission of assistants", "use cases", "domain", "versions", "failure kinds"},
		why: "the list of every state a screen can be in is above the screens it drives",
	},
	{
		name: "command line program", packages: []string{"cmd/qadg"}, uses: []string{"command line"},
		why: "the program hands its arguments to the command line and decides nothing itself, and reaching " +
			"the window would pull in the graphical toolkit, which stops it building for another system",
	},
	{
		name: "window program", packages: []string{"cmd/qadg-gui"},
		uses: []string{"states of the screens", "catalogue of controls", "screens", "shared by screens",
			"window frame", "window look", "window controls", "window work", "window drawing", "window values",
			"take and corrupt", "permission of assistants", "adapters", "versions", "failure kinds"},
		why: "the window runs the same modes as the command line and never the command line itself",
	},
	{
		name: "bill of materials", packages: []string{"cmd/sbom"}, uses: []string{"licences", "versions"},
		why: "the release tool reads the register of what ships and nothing of what the product does",
	},
	{
		name: "checks", packages: []string{"internal/guard", "internal/oracle"},
		why: "only tests may import these, so no part names them and they name no part",
	},
}

// borrowedModules says where each module from elsewhere may be used.
//
// A dependency known to one package can be replaced by changing one package.
// One known to twenty stays for good.
var borrowedModules = []borrowed{
	{
		module: "fyne.io/fyne/v2", where: []string{"internal/gui/...", "cmd/qadg-gui"},
		why: "the graphical toolkit needs a C compiler and a display, and the command line promises to need neither",
	},
	{
		module: "github.com/go-gl/glfw/v3.4/glfw", where: []string{"cmd/qadg-gui"},
		why: "only the program that opens the window asks the system about it",
	},
	{
		module: "github.com/godbus/dbus/v5", where: []string{"internal/adapter/chooser"},
		why: "the message bus of a Linux desktop reaches programs that open addresses, so one file speaks " +
			"to it and guard.BusAllowed holds that file to what it says",
	},
	{
		module: "github.com/goccy/go-yaml",
		where: []string{"internal/adapter/catalogyaml", "internal/adapter/i18n", "internal/adapter/openapi",
			"internal/adapter/recipeyaml", "internal/adapter/yamlbounds"},
		why: "only the readers of the four YAML formats know that they are YAML, and what measures the text before " +
			"two of them read it",
	},
	{
		module: "golang.org/x/crypto", where: []string{"internal/adapter/values"},
		why: "one generated value, the bcrypt hash, needs a cipher the standard library does not carry",
	},
	{
		module: "golang.org/x/text",
		where: []string{"internal/adapter/infer", "internal/adapter/mutators", "internal/adapter/values",
			"internal/gui/manifestview"},
		why: "the forms of Unicode are needed where a value is written, broken, read back or searched for",
	},
}
