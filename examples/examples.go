// Package examples carries the recipes in this folder inside the program, so
// that the window can offer each of them on a screen with nothing written yet.
//
// The recipes are the files beside this one, and this file only hands them
// over. Go embeds files from the folder of the package doing it and from none
// above it, which is why it stands here rather than beside the window.
package examples

import "embed"

// Recipes is every recipe at the top of this folder. The folders under it hold
// the recipes of single pages of the website, one identifier or one guide to a
// page, and are not offered.
//
//go:embed *.yaml
var Recipes embed.FS
