//go:build !ios

package chooser

// The Objective-C below asks the open and save panels of AppKit, one function
// for each thing asked of a panel, and holds the panel in one small class. The
// class also keeps the list of kinds of file under the files, because AppKit
// gives an open panel no such list on any version, and a list tells which
// kind was picked only to an object it can call. Nothing else is decided
// there: which functions are called, in what order, and what an answer means
// are the Go further down. guard.CgoOwnC lists every word it holds, and
// guard.CgoAllowed every name the Go takes from it.
//
// It is compiled as Objective-C, the one flag guard.CgoCompilerFlags allows,
// and joins AppKit and the framework that names the kinds of file, which a
// program joins only by asking.

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework UniformTypeIdentifiers
#include <AppKit/AppKit.h>
#include <UniformTypeIdentifiers/UniformTypeIdentifiers.h>

@interface QADGChooserPanel : NSObject {
@public
	NSSavePanel *panel;
	NSPopUpButton *kinds;
	NSMutableArray *types;
}
- (void)kindChosen:(NSPopUpButton *)sender;
@end

@implementation QADGChooserPanel
- (void)kindChosen:(NSPopUpButton *)sender
{
	panel.allowedContentTypes = types[sender.indexOfSelectedItem];
}

- (void)dealloc
{
	[kinds release];
	[types release];
	[panel release];
	[super dealloc];
}
@end

static uintptr_t chooserCreate(int save)
{
	@autoreleasepool {
		if (![NSThread isMainThread]) {
			return 0;
		}
		QADGChooserPanel *held = [[QADGChooserPanel alloc] init];
		if (save) {
			held->panel = [[NSSavePanel savePanel] retain];
		} else {
			held->panel = [[NSOpenPanel openPanel] retain];
		}
		held->types = [[NSMutableArray alloc] init];
		if (held->panel == nil) {
			[held release];
			return 0;
		}
		return (uintptr_t)held;
	}
}

static void chooserRelease(uintptr_t chooser)
{
	@autoreleasepool {
		[(QADGChooserPanel *)chooser release];
	}
}

static void chooserFolders(uintptr_t chooser)
{
	QADGChooserPanel *held = (QADGChooserPanel *)chooser;
	NSOpenPanel *open = (NSOpenPanel *)held->panel;
	open.canChooseFiles = NO;
	open.canChooseDirectories = YES;
	open.canCreateDirectories = YES;
}

static void chooserOtherTypes(uintptr_t chooser)
{
	QADGChooserPanel *held = (QADGChooserPanel *)chooser;
	held->panel.allowsOtherFileTypes = YES;
}

static void chooserTitle(uintptr_t chooser, char *text)
{
	@autoreleasepool {
		QADGChooserPanel *held = (QADGChooserPanel *)chooser;
		held->panel.message = [NSString stringWithUTF8String:text];
	}
}

static void chooserName(uintptr_t chooser, char *text)
{
	@autoreleasepool {
		QADGChooserPanel *held = (QADGChooserPanel *)chooser;
		NSString *name = [NSString stringWithUTF8String:text];
		if (name != nil) {
			held->panel.nameFieldStringValue = name;
		}
	}
}

static void chooserFolder(uintptr_t chooser, char *path)
{
	@autoreleasepool {
		QADGChooserPanel *held = (QADGChooserPanel *)chooser;
		held->panel.directoryURL = [NSURL fileURLWithFileSystemRepresentation:path isDirectory:YES relativeToURL:nil];
	}
}

static int chooserKind(uintptr_t chooser, char *text, char *extensions)
{
	@autoreleasepool {
		QADGChooserPanel *held = (QADGChooserPanel *)chooser;
		@try {
			NSString *name = [NSString stringWithUTF8String:text];
			NSMutableArray *types = [NSMutableArray array];
			for (char *at = extensions; *at != 0; at += strlen(at) + 1) {
				NSString *extension = [NSString stringWithUTF8String:at];
				if (extension == nil) {
					continue;
				}
				UTType *type = [UTType typeWithFilenameExtension:extension];
				if (type != nil) {
					[types addObject:type];
				}
			}
			if (name == nil || (*extensions != 0 && types.count == 0)) {
				return 0;
			}
			if (held->kinds == nil) {
				held->kinds = [[NSPopUpButton alloc] initWithFrame:NSZeroRect pullsDown:NO];
				held->kinds.target = held;
				held->kinds.action = @selector(kindChosen:);
			}
			NSMenuItem *item = [[NSMenuItem alloc] initWithTitle:name action:NULL keyEquivalent:[NSString string]];
			[held->kinds.menu addItem:item];
			[item release];
			[held->types addObject:types];
			return 1;
		} @catch (NSException *problem) {
			return 0;
		}
	}
}

static void chooserKinds(uintptr_t chooser, int open)
{
	@autoreleasepool {
		QADGChooserPanel *held = (QADGChooserPanel *)chooser;
		if (held->kinds == nil) {
			return;
		}
		[held->kinds sizeToFit];
		held->panel.accessoryView = held->kinds;
		if (open) {
			NSOpenPanel *opened = (NSOpenPanel *)held->panel;
			opened.accessoryViewDisclosed = YES;
		}
		[held->kinds selectItemAtIndex:0];
		[held kindChosen:held->kinds];
	}
}

static int chooserShow(uintptr_t chooser)
{
	@autoreleasepool {
		QADGChooserPanel *held = (QADGChooserPanel *)chooser;
		@try {
			NSModalResponse response = [held->panel runModal];
			if (response == NSModalResponseOK) {
				return 1;
			}
			if (response == NSModalResponseCancel) {
				return 0;
			}
			return -1;
		} @catch (NSException *problem) {
			return -1;
		}
	}
}

static int chooserChosen(uintptr_t chooser, char *path, int length)
{
	@autoreleasepool {
		QADGChooserPanel *held = (QADGChooserPanel *)chooser;
		return [held->panel.URL getFileSystemRepresentation:path maxLength:length];
	}
}
*/
import "C"

import (
	"bytes"
	"os"
	"strings"
	"unsafe"
)

// What chooserShow answers.
const (
	shownChosen    = 1
	shownCancelled = 0
)

// Ask shows the file chooser of macOS, the open or the save panel of AppKit,
// and waits for a person to answer.
//
// It is called on the thread that draws, which on macOS is the main thread,
// the only one AppKit shows a window from, and the toolkit keeps its drawing
// on it from the start. The panel runs there until it closes and the window
// waits meanwhile, so nothing in it can be pressed. Work in the background
// goes on, and what it hands to the window is drawn once the panel closes.
//
// Called on any other thread no panel is shown and the answer is Unanswered,
// as it is for a panel that cannot be made or that ends some way other than a
// person choosing or cancelling, and for a choice that names no path. The
// window then asks in a chooser of its own.
func Ask(question Question) Answer {
	save := C.int(0)
	if question.Kind == NewFile {
		save = 1
	}
	chooser := C.chooserCreate(save)
	if chooser == 0 {
		return Answer{Outcome: Unanswered}
	}
	defer C.chooserRelease(chooser)
	put(chooser, question)
	switch C.chooserShow(chooser) {
	case shownChosen:
	case shownCancelled:
		return Answer{}
	default:
		return Answer{Outcome: Unanswered}
	}
	path := make([]byte, C.PATH_MAX)
	if C.chooserChosen(chooser, (*C.char)(unsafe.Pointer(&path[0])), C.int(len(path))) == 0 {
		return Answer{Outcome: Unanswered}
	}
	end := bytes.IndexByte(path, 0)
	if end <= 0 {
		return Answer{Outcome: Unanswered}
	}
	return Answer{Path: string(path[:end])}
}

// put gives the panel the rest of the question: what it is for, the kinds of
// file offered, the name offered and the folder to start in.
//
// A folder is chosen in a panel to open that shows folders alone and may make
// a new one, as the dialogs of the other systems may. A file to write keeps a
// name typed with an extension other than that of the kind shown, once the
// panel has asked which one the person meant, and is chosen only after the
// panel asked whether to replace a file that is there, which it always does.
//
// The folder is given only when it is there, and a panel not given one starts
// where macOS last left it for this program.
func put(chooser C.uintptr_t, question Question) {
	if question.Title != "" {
		C.chooserTitle(chooser, text(question.Title))
	}
	if question.Kind == Folder {
		C.chooserFolders(chooser)
	} else {
		offerKinds(chooser, question)
	}
	if question.Kind == NewFile {
		C.chooserOtherTypes(chooser)
		if question.Name != "" {
			C.chooserName(chooser, text(question.Name))
		}
	}
	if info, err := os.Stat(question.In); err == nil && info.IsDir() {
		C.chooserFolder(chooser, text(question.In))
	}
}

// offerKinds puts the kinds of file under the files, every file last, with
// the first one picked: a panel to open then shows the files of that kind and
// greys the rest out, and a panel to save gives a name typed without an
// extension the one of that kind.
//
// A kind is offered by the extensions its patterns name, and macOS shows the
// files whose kind is that of an extension, or one within it. A kind naming
// no extension offers nothing and is left out, and with none left the panel
// offers every file and no list.
func offerKinds(chooser C.uintptr_t, question Question) {
	offered := 0
	for _, sort := range question.Sorts {
		if extensions := extensionsOf(sort.Patterns); len(extensions) > 0 {
			offered += int(C.chooserKind(chooser, text(sort.Name), list(extensions)))
		}
	}
	if offered == 0 {
		return
	}
	C.chooserKind(chooser, text(question.Everything), list(nil))
	open := C.int(1)
	if question.Kind == NewFile {
		open = 0
	}
	C.chooserKinds(chooser, open)
}

// extensionsOf is the extensions a kind's patterns name, in their order.
func extensionsOf(patterns []string) []string {
	var extensions []string
	for _, pattern := range patterns {
		if extension := extensionOfPattern(pattern); extension != "" {
			extensions = append(extensions, extension)
		}
	}
	return extensions
}

// text is text the way the C above reads it, in UTF-8 ending in a zero, with
// any zero it held dropped, since it would end the text early.
func text(words string) *C.char {
	return (*C.char)(unsafe.Pointer(&encoded(words)[0]))
}

// list is texts the way chooserKind reads them, each ending in a zero and an
// empty one after the last, so no texts at all is a lone zero. An empty text
// would end the list early, and extensionsOf gives none.
func list(texts []string) *C.char {
	return (*C.char)(unsafe.Pointer(&listed(texts)[0]))
}

// listed is the bytes list hands to C, apart so that a test can read them.
func listed(texts []string) []byte {
	var joined []byte
	for _, one := range texts {
		joined = append(joined, encoded(one)...)
	}
	return append(joined, 0)
}

// encoded is the bytes of one text ending in a zero, without the zeros it
// held.
func encoded(words string) []byte {
	return append([]byte(strings.ReplaceAll(words, "\x00", "")), 0)
}
