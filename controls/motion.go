package controls

import (
	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
)

// checkAnim is the name of the animation that shows a selected-state
// glyph: the tick of a check box, the dot of a radio, the check on a
// color swatch. All of them move at the same pace.
const checkAnim = "myui.check.show"

// focusRingColor is the ring color of a control on this frame's theme.
// Where the framework leaves Focus empty the accent stands in, so the
// ring is never an invisible color.
func focusRingColor(t *ui.Theme) ui.Color {
	if t.Focus.A != 0 {
		return t.Focus
	}
	return t.Accent
}

// selectedGlyph fades and scales a state glyph as selected changes. The
// glyph must be built on every frame, selected or not: its animation
// lives on the element's state, so it can fade out as well as in. The
// Local flag seeds the first frame at zero, so even a glyph that starts
// selected arrives through the animation; Reduce Motion takes the value
// straight to its target instead.
func selectedGlyph(c *ui.Context, glyph ui.Element, selected bool) {
	entered := ui.Local(glyph, "myui.check.entered", func() bool { return false })
	if !*entered {
		glyph.Jump(checkAnim, 0)
		*entered = true
		c.Invalidate()
	}
	target := float32(0)
	if selected {
		target = 1
	}
	p := glyph.AnimateTo(checkAnim, target, ui.Animation{Duration: MotionFast})
	// Scale is a visual transform around the glyph's centre, so the
	// small entrance never moves the surrounding layout.
	glyph.Opacity(p).Scale(0.6+0.4*p, 0.6+0.4*p)
}
