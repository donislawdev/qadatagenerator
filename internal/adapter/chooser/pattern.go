//go:build windows || (darwin && !ios)

package chooser

import "strings"

// extensionOfPattern is the extension a pattern names, as "csv" for "*.csv",
// and nothing for a pattern that is not a star, a dot and an extension. A
// chooser that offers kinds of file by their extension cannot offer what such
// a pattern names, and a name typed without an extension cannot be given one.
func extensionOfPattern(pattern string) string {
	extension, isExtension := strings.CutPrefix(pattern, "*.")
	if !isExtension || strings.ContainsAny(extension, "*?.") {
		return ""
	}
	return extension
}
