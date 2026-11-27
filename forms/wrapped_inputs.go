package forms

import (
	"time"

	. "github.com/wuyangwang/my-ui"

	"github.com/egoist/mygo/ui"
)

// Calendar is MyGo's month view on my-ui's card-like surface: a
// hairline border, the theme's xl radius and a soft inset. The card
// fills with the theme's hover surface under the pointer; the day cells
// keep mygo's own look. The chosen date stays the app's pointer, and
// mygo still marks today.
type Calendar struct {
	ui.Element
}

// NewCalendar builds a calendar editing *date.
func NewCalendar(c *ui.Context, date *time.Time) *Calendar {
	t := c.Theme()
	cal := ui.Calendar(c, date).Transition(StateTransition())
	// The card takes the theme's hover surface and a shaded border while
	// the pointer rests on it; the day cells stay mygo's own.
	bg, border := frameHover(t, cal, t.Background, t.Border, 1)
	return &Calendar{Element: cal.Background(bg).Border(1, border).
		Radius(Radius(t, RadiusXl)).Padding(t.Space(2))}
}

// TimeInput edits a time with the same field look as DatePicker: the
// frame takes the theme's hover surface, while the editor stays mygo's.
type TimeInput struct {
	ui.Element
	c       *ui.Context
	variant Variant
	size    Size
	width   float32
}

// NewTimeInput builds a time field editing *tm.
func NewTimeInput(c *ui.Context, tm *time.Time) *TimeInput {
	ti := &TimeInput{c: c}
	ti.Element = ui.TimeInput(c, tm).Transition(StateTransition())
	ti.apply()
	return ti
}

// Variant applies the shared look of v.
func (t *TimeInput) Variant(v Variant) *TimeInput {
	t.variant = v
	t.apply()
	return t
}

// Size picks the text scale.
func (t *TimeInput) Size(sz Size) *TimeInput {
	t.size = sz
	t.apply()
	return t
}

// Width pins the field's width in DIPs; zero fills the parent.
func (t *TimeInput) Width(w float32) *TimeInput {
	t.width = w
	t.apply()
	return t
}

func (t *TimeInput) apply() {
	th := t.c.Theme()
	t.Element = framedLook(th, t.Element, FrameLookOf(t.variant, th))
	v, h := FramePadding(th, t.size)
	t.Element = t.Element.Radius(Radius(th, RadiusMd)).
		Padding(v, h).FontSize(FrameFontSize(th, t.size))
	if t.width > 0 {
		t.Element = t.Element.Width(t.width)
	} else {
		t.Element = t.Element.FillWidth()
	}
}

// EditableText is text renamed in place, on a subtle field face that
// fills with the theme's hover surface under the pointer. The editor
// inside it stays mygo's.
type EditableText struct {
	ui.Element
}

// NewEditableText builds an in-place editor for *value.
func NewEditableText(c *ui.Context, value *string) *EditableText {
	t := c.Theme()
	ed := ui.EditableText(c, value).Transition(StateTransition())
	// The card is ours; the editor and its selection inside it are mygo's
	// and keep their own look.
	bg, border := frameHover(t, ed, t.Background, t.Border, 1)
	return &EditableText{Element: ed.Background(bg).Border(1, border).
		Radius(Radius(t, RadiusMd)).Padding(t.Space(1), t.Space(2)).
		FontWeight(500)}
}
