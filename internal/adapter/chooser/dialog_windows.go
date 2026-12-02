//go:build windows

package chooser

// The C below names each method of the dialog this file calls, one function a
// method, because cgo cannot call through the table of functions a COM object
// carries. It decides nothing: the order of the calls, what each failure
// means and what is handed back are the Go further down. guard.CgoOwnC lists
// every word it holds, and guard.CgoAllowed every name the Go takes from it.
//
// Two libraries beyond those MinGW joins by itself: ole32 for COM, and uuid
// for the identifiers of the two dialogs and of a shell item, which the
// headers only declare.

/*
#cgo LDFLAGS: -lole32 -luuid
#include <windows.h>
#include <shobjidl.h>

static HRESULT chooserCreate(int save, IFileDialog **dialog)
{
	return CoCreateInstance(save ? &CLSID_FileSaveDialog : &CLSID_FileOpenDialog, NULL, CLSCTX_INPROC_SERVER,
		&IID_IFileDialog, (void **)dialog);
}

static void chooserRelease(IFileDialog *dialog)
{
	dialog->lpVtbl->Release(dialog);
}

static HRESULT chooserOptions(IFileDialog *dialog, FILEOPENDIALOGOPTIONS more)
{
	FILEOPENDIALOGOPTIONS now = 0;
	HRESULT result = dialog->lpVtbl->GetOptions(dialog, &now);
	if (FAILED(result)) {
		return result;
	}
	return dialog->lpVtbl->SetOptions(dialog, now | more);
}

static HRESULT chooserTitle(IFileDialog *dialog, LPCWSTR text)
{
	return dialog->lpVtbl->SetTitle(dialog, text);
}

static HRESULT chooserName(IFileDialog *dialog, LPCWSTR text)
{
	return dialog->lpVtbl->SetFileName(dialog, text);
}

static HRESULT chooserExtension(IFileDialog *dialog, LPCWSTR text)
{
	return dialog->lpVtbl->SetDefaultExtension(dialog, text);
}

static HRESULT chooserTypes(IFileDialog *dialog, LPCWSTR text, UINT count)
{
	if (count == 0) {
		return S_OK;
	}
	COMDLG_FILTERSPEC types[count];
	for (UINT at = 0; at < count; at++) {
		types[at].pszName = text;
		text += lstrlenW(text) + 1;
		types[at].pszSpec = text;
		text += lstrlenW(text) + 1;
	}
	return dialog->lpVtbl->SetFileTypes(dialog, count, types);
}

static HRESULT chooserFolder(IFileDialog *dialog, LPCWSTR text)
{
	IShellItem *item = NULL;
	HRESULT result = SHCreateItemFromParsingName(text, NULL, &IID_IShellItem, (void **)&item);
	if (FAILED(result)) {
		return result;
	}
	result = dialog->lpVtbl->SetFolder(dialog, item);
	item->lpVtbl->Release(item);
	return result;
}

static HRESULT chooserShow(IFileDialog *dialog, UINT_PTR owner)
{
	return dialog->lpVtbl->Show(dialog, (HWND)owner);
}

static int chooserCancelled(HRESULT result)
{
	return result == HRESULT_FROM_WIN32(ERROR_CANCELLED);
}

static HRESULT chooserChosen(IFileDialog *dialog, PWSTR *path)
{
	IShellItem *item = NULL;
	HRESULT result = dialog->lpVtbl->GetResult(dialog, &item);
	if (FAILED(result)) {
		return result;
	}
	result = item->lpVtbl->GetDisplayName(item, SIGDN_FILESYSPATH, path);
	item->lpVtbl->Release(item);
	return result;
}
*/
import "C"

import (
	"os"
	"runtime"
	"strings"
	"unicode/utf16"
	"unsafe"
)

// Ask shows the file chooser of Windows over the window question.Parent names
// and waits for a person to answer.
//
// It blocks for as long as the person takes, so it is called off the thread
// that draws. Windows keeps the window it stands over still meanwhile, as it
// does for every program, so nothing there can be pressed until the chooser
// closes.
//
// The dialog runs on a thread of its own, set up for COM the way the dialog
// needs: single threaded, as its windows and the extensions of the shell it
// loads expect, and on a thread nothing else runs on, because COM is set up
// for a thread rather than for a goroutine. The thread is never let go. The
// goroutine ends on it, and Go then ends the thread, together with any window
// the shell left there, rather than handing it to other work that would never
// read that window's messages.
func Ask(question Question) Answer {
	ended := make(chan ending, 1)
	go func() {
		runtime.LockOSThread()
		defer func() {
			if fault := recover(); fault != nil {
				ended <- ending{fault: fault}
			}
		}()
		ended <- ending{answer: onThisThread(question)}
	}()
	end := <-ended
	if end.fault != nil {
		// Said where the window hears a fault of its own work, rather than
		// ending the program from a goroutine nobody watches.
		panic(end.fault)
	}
	return end.answer
}

// ending is how the thread of a question ended: an answer, or a fault.
type ending struct {
	answer Answer
	fault  any
}

// onThisThread asks on a thread already held for the question.
//
// A dialog that cannot be made or set up, or that ends some way other than a
// person choosing or cancelling, is Unanswered, and so is a choice that names
// no path, so the window asks in a chooser of its own. A computer with no
// dialog to make, Windows Server without its desktop, is the one this was
// written for.
func onThisThread(question Question) Answer {
	if C.CoInitializeEx(nil, C.COINIT_APARTMENTTHREADED|C.COINIT_DISABLE_OLE1DDE) < 0 {
		return Answer{Outcome: Unanswered}
	}
	defer C.CoUninitialize()
	save := C.int(0)
	if question.Kind == NewFile {
		save = 1
	}
	var dialog *C.IFileDialog
	if C.chooserCreate(save, &dialog) < 0 {
		return Answer{Outcome: Unanswered}
	}
	defer C.chooserRelease(dialog)
	if C.chooserOptions(dialog, optionsFor(question.Kind)) < 0 {
		return Answer{Outcome: Unanswered}
	}
	put(dialog, question)
	shown := C.chooserShow(dialog, C.UINT_PTR(question.Parent))
	if C.chooserCancelled(shown) != 0 {
		return Answer{}
	}
	if shown < 0 {
		return Answer{Outcome: Unanswered}
	}
	var path C.PWSTR
	if C.chooserChosen(dialog, &path) < 0 {
		return Answer{Outcome: Unanswered}
	}
	defer C.CoTaskMemFree(C.LPVOID(unsafe.Pointer(path)))
	return Answer{Path: fromWide(path)}
}

// optionsFor is what the dialog may choose for a kind of question, added to
// what it does by itself, which for both dialogs includes leaving the working
// folder of the program where it was.
//
// Every kind is held to the file system, because a phone or a place in an
// archive has no path to answer with. A file must be there, a folder is a
// folder, and a file to write that is there is chosen only after the dialog
// asked whether to replace it. That one is on by itself too, and is named
// anyway, because a path answered for a NewFile says the person agreed.
func optionsFor(kind Kind) C.FILEOPENDIALOGOPTIONS {
	switch kind {
	case Folder:
		return C.FOS_FORCEFILESYSTEM | C.FOS_PICKFOLDERS
	case NewFile:
		return C.FOS_FORCEFILESYSTEM | C.FOS_OVERWRITEPROMPT
	default:
		return C.FOS_FORCEFILESYSTEM | C.FOS_FILEMUSTEXIST
	}
}

// put gives the dialog the rest of the question: its title, the kinds of file
// offered, the extension a name typed without one gets, the folder to start
// in and the name offered.
//
// What the dialog answers to each is not heard. Each only makes the dialog
// easier to use, and one that refused it still answers the question right. The
// folder is given only when it is there, and a dialog not given one starts
// where Windows last left it for this program.
func put(dialog *C.IFileDialog, question Question) {
	if question.Title != "" {
		C.chooserTitle(dialog, wide(question.Title))
	}
	if question.Kind != Folder {
		if text, count := typesOf(question.Sorts, question.Everything); count > 0 {
			C.chooserTypes(dialog, (*C.WCHAR)(unsafe.Pointer(&text[0])), C.UINT(count))
		}
	}
	if question.Kind == NewFile {
		if extension := extensionOf(question.Sorts); extension != "" {
			C.chooserExtension(dialog, wide(extension))
		}
		if question.Name != "" {
			C.chooserName(dialog, wide(question.Name))
		}
	}
	if info, err := os.Stat(question.In); err == nil && info.IsDir() {
		C.chooserFolder(dialog, wide(question.In))
	}
}

// wide is text the way Windows reads it, in UTF-16 ending in a zero.
func wide(text string) *C.WCHAR {
	encoded := append(encode(text), 0)
	return (*C.WCHAR)(unsafe.Pointer(&encoded[0]))
}

// fromWide is the text of a path the dialog answered with.
func fromWide(text C.PWSTR) string {
	return string(utf16.Decode(unsafe.Slice((*uint16)(unsafe.Pointer(text)), int(C.lstrlenW(text)))))
}

// everyFile is the pattern of every file on Windows, which matches a name
// without an extension too.
const everyFile = "*.*"

// patternSeparator stands between two patterns of one kind, both in what the
// dialog matches by and in the brackets a person reads.
const patternSeparator = ';'

// typesOf is the kinds of file offered, the way the C above reads them, and
// how many there are.
//
// Each kind is two texts ending in a zero: the name a person reads, with its
// patterns after it in brackets as every program on Windows shows them, and
// the patterns joined by patternSeparator. Every file comes last. A kind with no
// pattern offers nothing and is left out. The count is the number of kinds,
// which the C reads the text by, so both come from here, and a zero inside a
// name is dropped, since it would end the name early and shift every text
// after it.
//
// Windows matches a pattern whatever its case, so each is given once.
func typesOf(sorts []Sort, everything string) ([]uint16, int) {
	var text []uint16
	count := 0
	offer := func(name string, patterns []string) {
		joined := strings.Join(patterns, string(patternSeparator))
		text = append(append(text, encode(name+" ("+joined+")")...), 0)
		text = append(append(text, encode(joined)...), 0)
		count++
	}
	for _, sort := range sorts {
		if len(sort.Patterns) > 0 {
			offer(sort.Name, sort.Patterns)
		}
	}
	if count == 0 {
		return nil, 0
	}
	offer(everything, []string{everyFile})
	return text, count
}

// extensionOf is the extension a name typed without one gets: that of the
// first pattern of the first kind, when the pattern is a star and an
// extension, and nothing otherwise. Windows then also changes the extension
// of the name when a person picks another kind.
func extensionOf(sorts []Sort) string {
	if len(sorts) == 0 || len(sorts[0].Patterns) == 0 {
		return ""
	}
	extension, isExtension := strings.CutPrefix(sorts[0].Patterns[0], "*.")
	if !isExtension || strings.ContainsAny(extension, "*?.") {
		return ""
	}
	return extension
}

// encode is text in UTF-16 without the zeros it may hold.
func encode(text string) []uint16 {
	return utf16.Encode([]rune(strings.ReplaceAll(text, "\x00", "")))
}
