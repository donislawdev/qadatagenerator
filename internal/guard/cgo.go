package guard

import (
	"fmt"
	"go/ast"
	"go/token"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// CgoAllowed names the files that may call C, together with the names each of
// them may take from it.
//
// # Why C is gated like syscall
//
// A file that imports C can call any function the system's C library offers,
// sockets included, and can write a function of its own in the comment above
// the import. It is the same door as syscall and a wider one, and the window
// went through it on Windows precisely because syscall was refused. So the
// network rule refuses C as well, and an allowance is a file and the C names it
// may use, read as a pair, exactly as in SyscallAllowed.
//
// # What may stand in the comment above import "C"
//
// Only system headers (#include <...>) and #cgo lines passing the linker the
// flags in CgoLinkerFlags and the compiler those in CgoCompilerFlags. C
// written there would be a function with an innocent
// name doing anything, and the list below would then name what is called rather
// than what runs. A header of our own is refused for the same reason. C files
// beside the Go ones are refused by BesideGo. The one exception is a file in
// CgoOwnC, whose C is held to the words its entry there lists.
//
// # What it does not do
//
// A name reached through a function value is invisible, as it is to the
// syscall guard.
var CgoAllowed = map[string][]string{
	// Borrowing the console of the program that started the window and letting
	// it go again, asking whether a person can see this desktop, and the
	// dialog that says why the window did not open, on Windows (DEC-315,
	// DEC-316). The rest are the types and constants those calls take.
	"cmd/qadg-gui/console_windows.go": {
		"AttachConsole", "FreeConsole", "GetProcessWindowStation", "GetUserObjectInformationW", "MessageBoxW",
		"ATTACH_PARENT_PROCESS", "MB_ICONERROR", "MB_OK", "MB_SETFOREGROUND", "UOI_FLAGS", "WSF_VISIBLE",
		"DWORD", "HANDLE", "PVOID", "USEROBJECTFLAGS", "WCHAR",
	},
	// How many lines Windows is set to scroll for one notch of the mouse
	// wheel, so the window moves as far as every other program does (B-420).
	// Allowed by the owner on 2026-11-23. The rest are the type and the two
	// constants the one call takes and answers with.
	"cmd/qadg-gui/wheel_windows.go": {
		"SystemParametersInfoW", "SPI_GETWHEELSCROLLLINES", "WHEEL_PAGESCROLL", "PVOID", "UINT",
	},
	// Asking for a dark title bar over the dark window, whatever Windows is
	// set to for apps (B-422, DEC-357). Allowed by the owner on 2026-12-08.
	// The function is its own C, held by CgoOwnC, and the type is the number
	// the handle is handed to it as.
	"cmd/qadg-gui/titlebar_windows.go": {
		"titleBarDark", "UINT_PTR",
	},
	// Showing the folder a run wrote into in File Explorer, when a person
	// presses Open folder, with COM set up around the call as its
	// documentation asks (DEC-336). Allowed by the owner on 2026-11-24. The
	// rest are the constants and the type the three calls take.
	"cmd/qadg-gui/folder_windows.go": {
		"ShellExecuteW", "CoInitializeEx", "CoUninitialize",
		"COINIT_APARTMENTTHREADED", "COINIT_DISABLE_OLE1DDE", "SW_SHOWNORMAL", "WCHAR",
	},
	// Asking the file chooser of Windows for a file or a folder when a person
	// presses a button for one (DEC-351). Allowed by the owner on 2026-12-01.
	// The functions named chooser are its own C, held by CgoOwnC, one for each
	// method of the dialog it calls. The rest set COM up and let it go, free
	// the path the dialog answers with and measure it, and are the types and
	// constants those calls take.
	"internal/adapter/chooser/dialog_windows.go": {
		"chooserCreate", "chooserRelease", "chooserOptions", "chooserTitle", "chooserName", "chooserExtension",
		"chooserTypes", "chooserFolder", "chooserShow", "chooserCancelled", "chooserChosen",
		"CoInitializeEx", "CoUninitialize", "CoTaskMemFree", "lstrlenW",
		"COINIT_APARTMENTTHREADED", "COINIT_DISABLE_OLE1DDE",
		"FOS_FORCEFILESYSTEM", "FOS_PICKFOLDERS", "FOS_OVERWRITEPROMPT", "FOS_FILEMUSTEXIST",
		"FILEOPENDIALOGOPTIONS", "IFileDialog", "LPVOID", "PWSTR", "UINT", "UINT_PTR", "WCHAR", "int",
	},
	// Asking the file chooser of macOS, the open and save panels of AppKit,
	// for a file or a folder when a person presses a button for one
	// (DEC-351). Allowed by the owner on 2026-12-01 with the chooser of every
	// system. The functions named chooser are its own C, held by CgoOwnC. The
	// rest are the types they take and the longest path macOS answers with.
	"internal/adapter/chooser/panel_darwin.go": {
		"chooserCreate", "chooserRelease", "chooserFolders", "chooserOtherTypes", "chooserTitle", "chooserName",
		"chooserFolder", "chooserKind", "chooserKinds", "chooserShow", "chooserChosen",
		"PATH_MAX", "char", "int", "uintptr_t",
	},
}

// CgoOwnC names the files that may write C of their own above import "C",
// with every word that C may hold.
//
// # Why a file may write C at all
//
// COM calls the methods of an object through a table of functions the object
// carries, and cgo calls only functions with a name. So the file chooser of
// Windows cannot be asked from Go without either calling an address, which
// UnsafeAllowed and SyscallAllowed exist to refuse, or a few lines of C naming
// each method. The owner chose the C on 2026-12-01 (DEC-351). The file chooser
// of macOS is asked in Objective-C, by sending a message to an object, which
// cgo cannot do at all, so it is the same choice there.
//
// # What holds it
//
// The C is read word by word, keywords, types, names and numbers alike, and
// each must stand in the file's entry, in both directions, the way every
// string of a file in BusAllowed must. What the C does is then what the list
// says, and widening it is an edit here. Beyond its words it may hold no
// directive but those the rest of this guard allows, because a macro makes a
// listed word mean anything, no comment, quote or backslash, which hide a word
// from this reading or join two into one, and no call through an expression in
// parentheses or brackets, )( or ]( with only space between, which is how C
// calls an address it was handed.
//
// # What it does not do
//
// It does not say the words are put together harmlessly. That is on whoever
// reads the entry, and the entry is short enough to read, which is why every
// function stands in C on its own and the logic around them is Go.
var CgoOwnC = map[string][]string{
	// One function that asks the window manager of Windows for a dark title
	// bar (DEC-357). Allowed by the owner on 2026-12-08. It is C so that the
	// handle becomes a pointer there rather than through unsafe in Go.
	"cmd/qadg-gui/titlebar_windows.go": {
		// C itself.
		"static", "int", "return", "sizeof",
		// The function, its argument and the value it hands Windows.
		"titleBarDark", "window", "dark",
		// The types of Windows it takes and gives, and its truth.
		"UINT_PTR", "HWND", "BOOL", "TRUE",
		// The one call, the one attribute, and what a call that worked answers.
		"DwmSetWindowAttribute", "DWMWA_USE_IMMERSIVE_DARK_MODE", "S_OK",
	},
	// One function for each method of the file chooser of Windows it calls
	// (DEC-351). Allowed by the owner on 2026-12-01.
	"internal/adapter/chooser/dialog_windows.go": {
		// C itself.
		"static", "void", "int", "if", "for", "return", "NULL", "0", "1",
		// The functions, their arguments and what they hold.
		"chooserCreate", "chooserRelease", "chooserOptions", "chooserTitle", "chooserName", "chooserExtension",
		"chooserTypes", "chooserFolder", "chooserShow", "chooserCancelled", "chooserChosen",
		"save", "dialog", "more", "now", "result", "text", "count", "types", "at", "item", "owner", "path",
		// The types of Windows they take and give.
		"HRESULT", "IFileDialog", "IShellItem", "FILEOPENDIALOGOPTIONS", "COMDLG_FILTERSPEC",
		"LPCWSTR", "PWSTR", "UINT", "UINT_PTR", "HWND",
		// Making the dialog to open or to save, and nothing else.
		"CoCreateInstance", "CLSID_FileOpenDialog", "CLSID_FileSaveDialog", "IID_IFileDialog",
		"CLSCTX_INPROC_SERVER",
		// The table of methods an object carries, and the methods called
		// through it.
		"lpVtbl", "Release", "GetOptions", "SetOptions", "SetTitle", "SetFileName", "SetDefaultExtension",
		"SetFileTypes", "SetFolder", "Show", "GetResult", "GetDisplayName",
		// The name and patterns of a kind of file, read off one text.
		"pszName", "pszSpec", "lstrlenW",
		// The folder to start in and the path chosen, as shell items.
		"SHCreateItemFromParsingName", "IID_IShellItem", "SIGDN_FILESYSPATH",
		// What a call answered.
		"FAILED", "S_OK", "HRESULT_FROM_WIN32", "ERROR_CANCELLED",
	},
	// One function for each thing asked of the open and save panels of
	// AppKit, and the class that holds a panel and the list of kinds of file
	// under its files (DEC-351). Allowed by the owner on 2026-12-01.
	"internal/adapter/chooser/panel_darwin.go": {
		// C and Objective-C themselves.
		"static", "void", "int", "char", "uintptr_t", "if", "else", "for", "continue", "return", "NULL", "nil",
		"YES", "NO", "0", "1", "interface", "implementation", "public", "end", "super", "selector",
		"autoreleasepool", "try", "catch", "NSException", "NSObject", "alloc", "init", "retain", "release",
		"dealloc", "strlen",
		// The functions, the class, their arguments and what they hold.
		"chooserCreate", "chooserRelease", "chooserFolders", "chooserOtherTypes", "chooserTitle", "chooserName",
		"chooserFolder", "chooserKind", "chooserKinds", "chooserShow", "chooserChosen",
		"QADGChooserPanel", "kindChosen", "sender", "chooser", "held", "save", "open", "opened", "text", "name",
		"path", "extensions", "extension", "at", "type", "types", "kinds", "item", "problem", "response",
		"length",
		// Making the panel to open or to save, on the one thread AppKit shows
		// a window from.
		"NSThread", "isMainThread", "NSSavePanel", "savePanel", "NSOpenPanel", "openPanel", "panel",
		// What is asked of a panel: what it is for, folders rather than
		// files, the name offered and the folder it starts in, and keeping a
		// name with another extension once the panel has asked.
		"message", "canChooseFiles", "canChooseDirectories", "canCreateDirectories", "allowsOtherFileTypes",
		"nameFieldStringValue", "directoryURL", "NSString", "stringWithUTF8String", "NSURL",
		"fileURLWithFileSystemRepresentation", "isDirectory", "relativeToURL",
		// The kinds of file, by their extensions, in a list under the files
		// that tells the class which one was picked.
		"UTType", "typeWithFilenameExtension", "allowedContentTypes", "NSMutableArray", "array", "addObject",
		"count", "NSPopUpButton", "initWithFrame", "NSZeroRect", "pullsDown", "target", "action", "NSMenuItem",
		"initWithTitle", "keyEquivalent", "string", "menu", "addItem", "sizeToFit", "accessoryView",
		"accessoryViewDisclosed", "selectItemAtIndex", "indexOfSelectedItem",
		// Showing the panel and reading what was chosen.
		"runModal", "NSModalResponse", "NSModalResponseOK", "NSModalResponseCancel", "URL",
		"getFileSystemRepresentation", "maxLength",
	},
}

// CgoLinkerFlags are the only flags a #cgo line may pass, and only to the
// linker.
//
// A flag for the C compiler can change what an allowed name means. -D can make
// it stand for another function and -include can bring in a header of our own,
// and the go command lets both through, because its list of allowed flags
// (cmd/go/internal/work/security.go) protects the machine that builds, not what
// the program calls. A linker flag can join a library or let a definition
// replace another, so each one is named here.
var CgoLinkerFlags = map[string]bool{
	// Makes the window a GUI program on Windows, so no console opens beside
	// it (DEC-315).
	"-Wl,--subsystem,windows": true,
	// Joins the library of COM, set up around the call that shows a folder in
	// File Explorer (DEC-336). MinGW does not join it by itself.
	"-lole32": true,
	// Joins the identifiers of the file chooser of Windows and of a shell
	// item, which its headers only declare (DEC-351). The library holds
	// identifiers and no code.
	"-luuid": true,
	// Joins the library of the window manager, asked for a dark title bar
	// (DEC-357). MinGW does not join it by itself.
	"-ldwmapi": true,
	// Join the open and save panels of macOS and the names of the kinds of
	// file they filter by (DEC-351). The toolkit joins neither by itself, and
	// a program built without the second does not link.
	"-framework AppKit":                 true,
	"-framework UniformTypeIdentifiers": true,
}

// CgoCompilerFlags are the only flags a #cgo line may pass to the C compiler.
//
// The reason for refusing the compiler the rest is above CgoLinkerFlags. The
// one here compiles the comment above import "C" as Objective-C, the language
// the panels of macOS are asked in (DEC-351). It changes what the comment may
// say rather than what a name in it means, and what C a file writes is held to
// its words by CgoOwnC either way.
var CgoCompilerFlags = map[string]bool{
	"-x objective-c": true,
}

// flagsWithAnArgument are the flags read together with the word after them,
// as one flag, so that a list names what is joined or compiled rather than
// the flag that does it to anything.
var flagsWithAnArgument = map[string]bool{"-framework": true, "-x": true}

// cgoPackage is the import being controlled. It is not a package but the
// switch that hands the comment above it to a C compiler.
const cgoPackage = "C"

// packageMayCallC reports whether a package holds a file allowed to call C.
func packageMayCallC(pkg string) bool {
	return holdsAnAllowedFile(CgoAllowed, pkg)
}

// CgoUse reports every place that calls C outside what allowed lets it, in both
// directions, and every line above an allowed import "C" that is neither a
// build line nor a system header, unless own lets the file write C and the C
// keeps to its words. A file own names and allowed does not is a finding too,
// since it could write C only if it could call it.
func CgoUse(root string, allowed, own map[string][]string) ([]string, error) {
	var findings []string
	for file := range own {
		if _, calls := allowed[file]; !calls {
			findings = append(findings, fmt.Sprintf("guard.CgoOwnC names %s, which guard.CgoAllowed does not", file))
		}
	}
	sort.Strings(findings)
	gate := namedGate{importPath: cgoPackage, list: "CgoAllowed",
		beyondNames: func(parsed *ast.File, name string) []string {
			words, mayWrite := own[name]
			return cWrittenHere(parsed, name, words, mayWrite)
		}}
	found, err := gate.use(root, allowed)
	return append(findings, found...), err
}

// cWrittenHere reports every line of the comment above import "C" that is
// neither a system header nor a #cgo line passing only CgoLinkerFlags, and for
// a file that may write C, every directive and what its C does beyond its
// words (ownCBeyond).
//
// The comment is read the way cgo reads it, its markers taken off and nothing
// else, because the directives the standard comment text leaves out are lines
// cgo still hands to the C compiler.
func cWrittenHere(parsed *ast.File, name string, words []string, mayWrite bool) []string {
	var findings []string
	var written strings.Builder
	for _, line := range linesAboveC(parsed) {
		switch {
		case cgoLine(line):
			findings = append(findings, flagsBeyond(line, name)...)
		case mayWrite && !directive(line):
			written.WriteString(line + "\n")
		default:
			findings = append(findings, fmt.Sprintf("%s writes %q above import \"C\", and only #cgo lines "+
				"and system headers may stand there", name, line))
		}
	}
	if mayWrite {
		findings = append(findings, ownCBeyond(written.String(), name, words)...)
	}
	return findings
}

// linesAboveC are the lines of the comments above import "C", without the empty
// ones and the system headers.
func linesAboveC(parsed *ast.File) []string {
	var lines []string
	for _, doc := range commentsAboveC(parsed) {
		for _, line := range strings.Split(asCgoReadsIt(doc), "\n") {
			if line = strings.TrimSpace(line); line != "" && !systemHeader(line) {
				lines = append(lines, line)
			}
		}
	}
	return lines
}

// commentsAboveC are the comments cgo takes, by the rule in cmd/cgo/ast.go: the
// one above the spec of import "C", or above the whole import when it holds only
// this spec.
func commentsAboveC(parsed *ast.File) []*ast.CommentGroup {
	var taken []*ast.CommentGroup
	for _, declaration := range parsed.Decls {
		imports, isImport := declaration.(*ast.GenDecl)
		if !isImport || imports.Tok != token.IMPORT {
			continue
		}
		for _, spec := range imports.Specs {
			one, isSpec := spec.(*ast.ImportSpec)
			if !isSpec || !importsC(one) {
				continue
			}
			if one.Doc == nil && len(imports.Specs) == 1 {
				taken = append(taken, imports.Doc)
				continue
			}
			taken = append(taken, one.Doc)
		}
	}
	return taken
}

// importsC reports whether an import is the one cgo reads.
func importsC(spec *ast.ImportSpec) bool {
	imported, err := strconv.Unquote(spec.Path.Value)
	return err == nil && imported == cgoPackage
}

// directive reports whether a line is one the C preprocessor obeys, written
// with a hash or with the two characters C lets stand for one.
func directive(line string) bool {
	return strings.HasPrefix(line, "#") || strings.HasPrefix(line, "%:")
}

// cWord is a word of C as this guard reads it: a keyword, a name or a number.
var cWord = regexp.MustCompile(`[A-Za-z0-9_]+`)

// hidingInC are what may not stand in C a file writes, with what each does: the
// first five hide a word from a reading of words or join two into one, the
// last two call an address.
var hidingInC = []struct{ text, why string }{
	{"//", "a comment"},
	{"/*", "a comment"},
	{`\`, "a backslash, which joins two lines into one word"},
	{`"`, "a quote"},
	{"'", "a quote"},
	{")(", "a call through an expression in parentheses, which is how C calls an address"},
	{"](", "a call through an expression in brackets, which is how C calls an address"},
}

// ownCBeyond reports what the C a file wrote does beyond its entry in
// CgoOwnC: a word the entry does not list, a word it lists that the C no
// longer holds, and anything in hidingInC. The calls are looked for with the
// space taken out, since C reads a call the same with space before the
// bracket.
func ownCBeyond(text, name string, listed []string) []string {
	var findings []string
	joined := strings.Join(strings.Fields(text), "")
	for _, hiding := range hidingInC {
		if strings.Contains(joined, hiding.text) {
			findings = append(findings, fmt.Sprintf("%s writes %s in its own C, %s, and guard.CgoOwnC reads "+
				"that C by its words alone", name, hiding.text, hiding.why))
		}
	}
	allowed := make(map[string]bool, len(listed))
	for _, word := range listed {
		allowed[word] = true
	}
	written := map[string]bool{}
	for _, word := range cWord.FindAllString(text, -1) {
		if written[word] {
			continue
		}
		written[word] = true
		if !allowed[word] {
			findings = append(findings, fmt.Sprintf("%s writes the word %s in its own C, which its entry in "+
				"guard.CgoOwnC does not list", name, word))
		}
	}
	for _, word := range listed {
		if !written[word] {
			findings = append(findings, fmt.Sprintf("%s no longer writes the word %s in its own C, so its entry "+
				"in guard.CgoOwnC is stale", name, word))
		}
	}
	return findings
}

// asCgoReadsIt is the text of a comment as cgo hands it on: a line comment
// without its two slashes and with its line ending, a block comment without its
// markers.
func asCgoReadsIt(doc *ast.CommentGroup) string {
	if doc == nil {
		return ""
	}
	var text strings.Builder
	for _, comment := range doc.List {
		body := comment.Text
		if strings.HasPrefix(body, "//") {
			text.WriteString(body[2:] + "\n")
			continue
		}
		text.WriteString(strings.TrimSuffix(strings.TrimPrefix(body, "/*"), "*/"))
	}
	return text.String()
}

// cgoLine reports whether the go command reads a line as a #cgo line, by its
// rule in go/build (saveCgo): #cgo followed by a space or a tab.
func cgoLine(line string) bool {
	return len(line) >= 5 && line[:4] == "#cgo" && (line[4] == ' ' || line[4] == '\t')
}

// flagsBeyond reports what a #cgo line does beyond passing the linker the
// flags in CgoLinkerFlags and the compiler those in CgoCompilerFlags.
//
// The line is split as go/build splits it: what stands before the colon ends
// with the setting, and anything before the setting only says on which systems
// it applies. A flag is compared whole, so one in quotes or holding ${SRCDIR}
// is refused rather than read the way the go command would read it, and one
// in flagsWithAnArgument is compared together with the word after it.
func flagsBeyond(line, name string) []string {
	settings, flags, hasColon := strings.Cut(strings.TrimSpace(line[len("#cgo"):]), ":")
	words := strings.Fields(settings)
	setting := ""
	if hasColon && len(words) > 0 {
		setting = words[len(words)-1]
	}
	allowed, list, to := CgoLinkerFlags, "guard.CgoLinkerFlags", "the linker"
	switch setting {
	case "LDFLAGS":
	case "CFLAGS":
		allowed, list, to = CgoCompilerFlags, "guard.CgoCompilerFlags", "the compiler"
	default:
		return []string{fmt.Sprintf("%s writes %q above import \"C\", and a #cgo line may set only LDFLAGS "+
			"and CFLAGS", name, line)}
	}
	var findings []string
	passed := strings.Fields(flags)
	for at := 0; at < len(passed); at++ {
		flag := passed[at]
		if flagsWithAnArgument[flag] && at+1 < len(passed) {
			at++
			flag += " " + passed[at]
		}
		if !allowed[flag] {
			findings = append(findings, fmt.Sprintf("%s passes %s to %s in a #cgo line, and only the flags in "+
				"%s may be passed", name, flag, to, list))
		}
	}
	return findings
}

// systemHeader reports whether a line includes a header from the system's
// include path, written between angle brackets.
func systemHeader(line string) bool {
	header, isInclude := strings.CutPrefix(line, "#include <")
	header, closed := strings.CutSuffix(header, ">")
	return isInclude && closed && header != "" && !strings.ContainsAny(header, "<>\"")
}
