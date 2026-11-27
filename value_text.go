package myui

import (
	"github.com/egoist/mygo/ui"
)

// ValueTextOptions tunes ValueText. The zero value keeps both defaults
// on: a single line with an ellipsis, and a tooltip carrying the full
// text. The negative field names are deliberate, so a zero option value
// does not silently drop the default behavior.
type ValueTextOptions struct {
	// NoEllipsis shows every line instead of clamping the value to one.
	NoEllipsis bool
	// NoTooltip skips the full-value tooltip.
	NoTooltip bool
}

// ValueText shows a value: one line that ends with an ellipsis when it
// does not fit, and a tooltip carrying the whole text when the pointer
// rests on it or the keyboard focus comes to it. Both defaults can be
// turned off through the options.
//
// It is the shared primitive for the "selected value" labels of the
// component packages. Content text — descriptions, prose, code — is not
// a value and should be built with ui.Text directly.
func ValueText(c *ui.Context, s string, opts ...ValueTextOptions) ui.Element {
	e := ui.Text(c, s)
	var o ValueTextOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	if !o.NoEllipsis {
		e = e.SingleLine()
	}
	if !o.NoTooltip && s != "" {
		e = e.Tooltip(s)
	}
	return e
}
