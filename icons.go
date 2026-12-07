package md3kit

import "github.com/egoist/mygo/ui"

// Stroke makes an icon of the kit's own kind from the SVG elements in paths:
// drawn on a 24×24 grid as strokes in the color of the text around it, for
// what Mayu's symbols do not cover.
func Stroke(paths string) *ui.SVG {
	return ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">` + paths + `</svg>`))
}

// The icons of a banner.
var (
	IconInfo    = Stroke(`<circle cx="12" cy="12" r="9"/><path d="M12 11v5.5M12 7.6h.01"/>`)
	IconWarning = Stroke(`<path d="M12 4l9 15.5H3L12 4z"/><path d="M12 10v4.5M12 17h.01"/>`)
	IconCheck   = Stroke(`<circle cx="12" cy="12" r="9"/><path d="M8 12.5l2.8 2.8L16.2 9.5"/>`)
)
