//go:build !darwin

package parts

import (
	"github.com/donislawdev/qadatagenerator/internal/gui/paint"
	palette "github.com/donislawdev/qadatagenerator/internal/gui/theme"
)

// wheelDistance is the distance a wheel turned by dy should move an area
// showing view units: the notches dy stands for, each the system's distance. A
// touchpad's fraction of a notch stays a fraction. The toolkit's step is
// palette.ToolkitWheelStep, which says where it comes from.
func wheelDistance(dy, view float32) float32 {
	return dy / palette.ToolkitWheelStep * notchDistance(view)
}

// wheelLine is one line of the window's text, measured rather than written, so
// a notch keeps its meaning when the text grows or the screen is scaled.
func wheelLine() float32 { return paint.BodyLine() }

// notchDistance is how far one notch moves an area showing view units.
func notchDistance(view float32) float32 {
	lines := WheelLines()
	if lines < 0 {
		return view
	}
	return float32(lines) * wheelLine()
}
