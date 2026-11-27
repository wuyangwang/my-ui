package forms

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
	testutil "github.com/wuyangwang/my-ui/internal/testutil"
)

// longValueLabel is longer than the 120 DIP fields the tests below give it,
// so the value has to ellipsize and carry its full text in a tooltip.
const longValueLabel = "A selected value that is far too long to fit in this field"

// TestSelectLongValueDescribesItsFullLabel checks the shared value text on
// the trigger: the full label is available to assistive technology, and a
// tooltip shows it when the pointer rests on the shortened text.
func TestSelectLongValueDescribesItsFullLabel(t *testing.T) {
	value := "long"
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewSelect(c, &value, []SelectOption{{Label: longValueLabel, Value: "long"}}).
			Outline().Width(120).Label("size")
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)

	r, ok := tt.Find(longValueLabel)
	if !ok {
		t.Fatal("the chosen label is not on screen")
	}
	// The trigger is a button, so the text inside it has no node of its
	// own in the accessibility tree. The full value reaches the app
	// through the tooltip instead.
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	tip, ok := tt.AccessByRole(ui.RoleTooltip, "")
	if !ok {
		t.Fatal("the full-value tooltip did not show on hover")
	}
	if tip.Name != longValueLabel {
		t.Errorf("the tooltip shows %q, want %q", tip.Name, longValueLabel)
	}
}

// TestComboBoxOptionDescribesItsFullLabel checks the same value text in a
// popup row, where the option is rebuilt every frame.
func TestComboBoxOptionDescribesItsFullLabel(t *testing.T) {
	var value string
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewComboBox(c, ComboOptions{
			Value:   &value,
			Options: []SelectOption{{Label: longValueLabel, Value: "long"}},
			Label:   "choose",
		}).Outline()
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)
	if err := tt.Click("choose"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	// The popup row is a list item; the value text inside it is the
	// RoleText node carrying the full-value tooltip.
	info, ok := tt.AccessByRole(ui.RoleText, longValueLabel)
	if !ok {
		t.Fatal("the option's value text is not on screen")
	}
	if info.Description != longValueLabel {
		t.Errorf("the option describes %q, want %q", info.Description, longValueLabel)
	}
}

// TestSelectTriggerTakesHoverSurface reads the pixels of a trigger at rest
// and under the pointer. Both colors come from the theme of the frame.
func TestSelectTriggerTakesHoverSurface(t *testing.T) {
	var value string
	var theme *ui.Theme
	view := func(c *ui.Context) {
		theme = Apply(c, Options{Appearance: AppearanceLight})
		NewSelect(c, &value, []SelectOption{{Value: "small"}}).Outline().Label("size")
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)
	tr, ok := tt.Access("size")
	if !ok {
		t.Fatal("the trigger is not on screen")
	}
	x, y := tr.Bounds.X+6, tr.Bounds.Y+tr.Bounds.H/2
	r, g, b := testutil.Pixel(tt, x, y)
	testutil.SamePixel(t, r, g, b, theme.Background, "resting trigger")

	tt.Move(x, y)
	tt.Advance(time.Second)
	r, g, b = testutil.Pixel(tt, x, y)
	testutil.SamePixel(t, r, g, b, theme.SurfaceHover, "hovered trigger")
}

// TestSelectHoverFollowsTheTheme changes the appearance between frames and
// checks that the hover surface is read from the new theme, not cached.
func TestSelectHoverFollowsTheTheme(t *testing.T) {
	var value string
	dark := false
	var theme *ui.Theme
	view := func(c *ui.Context) {
		appearance := AppearanceLight
		if dark {
			appearance = AppearanceDark
		}
		theme = Apply(c, Options{Appearance: appearance})
		NewSelect(c, &value, []SelectOption{{Value: "small"}}).Outline().Label("size")
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)
	tr, ok := tt.Access("size")
	if !ok {
		t.Fatal("the trigger is not on screen")
	}
	x, y := tr.Bounds.X+6, tr.Bounds.Y+tr.Bounds.H/2
	dark = true
	tt.Advance(time.Second)
	r, g, b := testutil.Pixel(tt, x, y)
	testutil.SamePixel(t, r, g, b, theme.Background, "dark trigger at rest")

	tt.Move(x, y)
	tt.Advance(time.Second)
	r, g, b = testutil.Pixel(tt, x, y)
	testutil.SamePixel(t, r, g, b, theme.SurfaceHover, "dark hovered trigger")
}

// TestDisabledFieldsUseNotAllowedCursor checks the cursor of a framed
// control under the pointer, for both a text field and a select.
func TestDisabledFieldsUseNotAllowedCursor(t *testing.T) {
	text, selected := "", ""
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewInput(c, &text).Outline().Label("email").Disabled(true)
		NewSelect(c, &selected, []SelectOption{{Value: "small"}}).Outline().
			Label("size").Disabled(true)
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)
	for _, name := range []string{"email", "size"} {
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("%s is not on screen", name)
		}
		tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
		tt.Advance(time.Second)
		if got := tt.Cursor(); got != ui.CursorNotAllowed {
			t.Errorf("a disabled %s shows cursor %v, want %v", name, got, ui.CursorNotAllowed)
		}
	}
}
