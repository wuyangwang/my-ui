package forms

import (
	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
)

// frameHover resolves the fill and border a framed control paints while the
// pointer rests on it or presses it. Every color comes from c.Theme() on the
// frame being built, so a palette or appearance change shows on the next
// frame. A disabled control keeps its resting colors. The caller applies the
// result to an element carrying Transition(myui.StateTransition()) so the
// change fades with the desktop's motion preference.
func frameHover(t *ui.Theme, e ui.Element, bg, border ui.Color, width float32) (ui.Color, ui.Color) {
	if e.IsDisabled() {
		return bg, border
	}
	pressed := e.Pressed()
	if !pressed && !e.Hovered() {
		return bg, border
	}
	fill := t.SurfaceHover
	if pressed {
		fill = t.SurfacePressed
	}
	if width > 0 {
		hover, down, _ := Shades(border, t.Dark)
		if pressed {
			border = down
		} else {
			border = hover
		}
	}
	return fill, border
}

// fieldInk applies the theme's focus ring, caret and selection to a text
// control. The framework leaves Focus empty in some themes, so the accent is
// the fallback; everything is read on this frame, never cached.
func fieldInk(e ui.Element, t *ui.Theme) ui.Element {
	focus := t.Focus
	if focus.A == 0 {
		focus = t.Accent
	}
	return e.FocusRingColor(focus).FocusRingOffset(t.FocusRingOffset).
		CaretColor(t.Accent).SelectionColor(t.Selection)
}

// framedLook paints a variant's face and its hover state on a control that
// wraps a mygo widget. A native variant leaves the face to mygo; every
// variant still gets the theme's focus, caret and selection ink. The caller
// adds the radius, padding and font size its own widget needs afterwards.
func framedLook(t *ui.Theme, e ui.Element, l FrameLook) ui.Element {
	if !l.Native {
		bg, border := frameHover(t, e, l.Bg, l.Border, l.Width)
		e = e.Background(bg).Border(l.Width, border)
		if l.HasText {
			e = e.TextColor(l.Text)
		}
	}
	return fieldInk(e, t)
}

// optionCheck draws the check of a selected option row. It fades and grows
// the first time the row shows: the seed lives on a stable anchor (a select
// trigger or a combo root), because a popup rebuilds its rows on every frame.
// Both values ride on framework animations, so Reduce Motion takes them to
// their target at once.
func optionCheck(c *ui.Context, anchor ui.Element, key string, svg *ui.SVG, t *ui.Theme) ui.Element {
	fadeKey, growKey := "check-fade:"+key, "check-grow:"+key
	entered := ui.Local(anchor, "check-entered:"+key, func() bool { return false })
	if !*entered {
		anchor.Jump(fadeKey, 0)
		anchor.Jump(growKey, 0)
		*entered = true
		c.Invalidate()
	}
	fade := anchor.AnimateTo(fadeKey, 1, ui.Animation{Duration: MotionFast})
	grow := anchor.AnimateTo(growKey, 1, ui.Animation{Duration: MotionFast})
	scale := 0.6 + 0.4*grow
	return ui.Icon(c, svg).Size(IconSizeSm, IconSizeSm).TextColor(t.Accent).
		Opacity(fade).Scale(scale, scale)
}
