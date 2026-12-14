// The module path must equal the repository path, because Go derives every
// import line and the go install command from it (DEC-69). Renaming the
// repository after the first public push breaks both.
module github.com/donislawdev/qadatagenerator

// Pinned, not a minimum. Determinism is an unbreakable rule in this project,
// so the toolchain that produced a dataset is part of what has to be
// reproducible. CI pins the same version through GOTOOLCHAIN.
go 1.27.5

require (
	fyne.io/fyne/v2 v2.8.4
	github.com/clipperhouse/uax29/v2 v2.7.0
	github.com/go-gl/glfw/v3.4/glfw v0.1.0-pre.2
	github.com/goccy/go-yaml v1.19.2
	github.com/godbus/dbus/v5 v5.2.4
	golang.org/x/text v0.45.0
)

require (
	fyne.io/systray v1.12.3-0.20260810170012-af4e8e793ec4 // indirect
	github.com/BurntSushi/toml v1.6.0 // indirect
	github.com/FyshOS/fancyfs v0.0.1 // indirect
	github.com/anthonynsimon/bild v0.17.1 // indirect
	github.com/fsnotify/fsnotify v1.10.1 // indirect
	github.com/fyne-io/gl-js v0.2.1-0.20261121122654-840fe93a293a // indirect
	github.com/fyne-io/glfw-js v0.4.0 // indirect
	github.com/fyne-io/image v0.1.1 // indirect
	github.com/fyne-io/oksvg v0.2.1-0.20260918172519-a9af55fa95d9 // indirect
	github.com/go-gl/gl v0.0.0-20260331235117-4566fea9a276 // indirect
	github.com/go-text/render v0.2.1 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/hack-pad/go-indexeddb v0.3.2 // indirect
	github.com/hack-pad/safejs v0.1.1 // indirect
	github.com/jeandeaual/go-locale v0.0.0-20250612000132-0ef82f21eade // indirect
	github.com/jsummers/gobmp v0.0.0-20230614200233-a9de23ed2e25 // indirect
	github.com/mattn/go-runewidth v0.0.31 // indirect
	github.com/nfnt/resize v0.0.0-20180221191011-83c6a9932646 // indirect
	github.com/nicksnyder/go-i18n/v2 v2.6.1 // indirect
	github.com/rymdport/portal v0.4.2 // indirect
	github.com/srwiley/oksvg v0.0.0-20221011165216-be6e8873101c // indirect
	github.com/srwiley/rasterx v0.0.0-20220730225603-2ab79fcdd4ef // indirect
	github.com/stretchr/testify v1.12.1 // indirect
	github.com/yuin/goldmark v1.8.6 // indirect
	go.yaml.in/yaml/v3 v3.0.5 // indirect
	golang.org/x/crypto v0.61.0 // indirect
	golang.org/x/image v0.47.0 // indirect
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
)

// The OpenGL binding the window's toolkit uses, at the version required above,
// with one change that keeps opengl32.dll out of the window's import table on
// Windows. Without it the window could never draw with the software renderer
// it starts again with on a computer whose graphics driver gives no window.
// third_party/go-gl-gl/PATCH.md says what changed and why, and a guard holds
// the copy to the published version plus exactly that change. The command
// line binary does not link it.
replace github.com/go-gl/gl => ./third_party/go-gl-gl
