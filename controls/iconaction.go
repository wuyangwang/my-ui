package controls

import (
	. "github.com/wuyangwang/my-ui"

	"github.com/egoist/mygo/ui"
)

// checkGlyph clamps a checkbox's tick to the shared icon scale: it
// follows the box's size but never drops below Xs or grows past Md.
func checkGlyph(box float32) float32 {
	s := box - 4
	if s < IconSizeXs {
		return IconSizeXs
	}
	if s > IconSizeSm {
		return IconSizeSm
	}
	return s
}

// iconActionHit is the shared hit area of an icon action: 20 DIPs,
// with a 14 DIP glyph inside. Clear and close affordances in every
// component use it, so the same icon has the same size and the same
// states everywhere.
const IconActionHit = float32(20)

// IconActionOptions configures NewIconAction.
type IconActionOptions struct {
	// SVG is the glyph to draw.
	SVG *ui.SVG
	// Label names the action for assistive technology.
	Label string
	// OnClick runs when the icon is pressed.
	OnClick func()
	// Danger paints the hover and press in the theme's danger color,
	// as a close icon does.
	Danger bool
	// Size overrides the 20 DIP hit area; IconSize overrides the 14
	// DIP glyph.
	Size, IconSize float32
	// SpinOnHover turns the glyph a quarter turn while the pointer or
	// keyboard focus rests on it, as a close or clear affordance does.
	SpinOnHover bool
}

// NewIconAction builds an icon that is itself the control, as shadcn's
// ghost icon button and Element Plus's input clear icon are: there is
// no button face, only the glyph changing color under the pointer.
// The element carries a button role and a tab stop for assistive
// technology, and its colors fade through StateTransition.
func NewIconAction(c *ui.Context, o IconActionOptions) ui.Element {
	hit, glyph := o.Size, o.IconSize
	if hit == 0 {
		hit = IconActionHit
	}
	if glyph == 0 {
		glyph = IconSizeSm
	}
	t := c.Theme()
	focus := t.Focus
	if focus.A == 0 {
		focus = t.Accent
	}
	a := ui.Box(c).Size(hit, hit).AlignItems(ui.Center).Justify(ui.Center).
		Role(ui.RoleButton).TabStop(true).Label(o.Label).
		Cursor(ui.CursorPointer).Transition(StateTransition()).
		FocusRingColor(focus).FocusRingOffset(t.FocusRingOffset)
	if a.IsDisabled() {
		a = a.Cursor(ui.CursorNotAllowed)
	}

	// The glyph's ink is the whole state: muted at rest, the text's
	// own ink on hover/press, and the danger shade for a close icon.
	active := !a.IsDisabled() && (a.Pressed() || a.Hovered())
	ink := t.TextMuted
	if active {
		if o.Danger {
			hover, pressed, _ := Shades(t.Danger, t.Dark)
			ink = hover
			if a.Pressed() {
				ink = pressed
			}
		} else {
			ink = t.Text
		}
	}

	// Both values ride on framework animations, so Reduce Motion makes
	// them arrive at once. Neither changes layout: Rotate turns the SVG
	// artwork and Scale is a visual transform around its centre.
	var turn float32
	if o.SpinOnHover {
		target := float32(0)
		if active {
			target = 1
		}
		turn = a.AnimateTo("icon-turn", target, ui.Animation{Duration: MotionFast})
	}
	pressTarget := float32(0)
	if !a.IsDisabled() && a.Pressed() {
		pressTarget = 1
	}
	press := a.AnimateTo("icon-press", pressTarget, ui.Animation{Duration: MotionFast})
	scale := 1 - 0.06*press
	if o.SpinOnHover {
		scale += 0.06 * turn
	}
	a.Children(func() {
		ic := ui.Icon(c, o.SVG).Size(glyph, glyph).TextColor(ink)
		if o.SpinOnHover {
			ic = ic.Rotate(90 * turn)
		}
		if scale != 1 {
			ic = ic.Scale(scale, scale)
		}
	})
	if a.Clicked() && o.OnClick != nil {
		o.OnClick()
	}
	return a
}
