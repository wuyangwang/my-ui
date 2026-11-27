package controls

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
	testutil "github.com/wuyangwang/my-ui/internal/testutil"
)

// reducedMotionTester runs view with the desktop asking for less motion.
func reducedMotionTester(view func(*ui.Context)) *ui.Tester {
	return ui.NewTesterWith(view, 320, 160, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
}

// TestPolishButtonPressAndSpinnerMotion checks that a press settles and
// that the busy spinner stops when the desktop asks for less motion.
func TestPolishButtonPressAndSpinnerMotion(t *testing.T) {
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewButton(c, "Save")
	}
	tt := ui.NewTester(view, 320, 160)
	tt.Advance(time.Second)
	info, ok := tt.Access("Save")
	if !ok {
		t.Fatal("the button is not on screen")
	}
	x, y := info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2
	tt.Press(x, y)
	if !tt.FramePending() {
		t.Error("a press did not start the scale animation")
	}
	tt.Advance(2 * MotionFast)
	if tt.FramePending() {
		t.Error("the press animation never settled")
	}
	tt.Release(x, y)
	tt.Advance(2 * MotionFast)

	busy := false
	busyView := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceDark})
		NewButton(c, "Save").Busy(busy)
	}
	normal := ui.NewTester(busyView, 320, 160)
	normal.Advance(time.Second)
	busy = true
	normal.Frame()
	if !normal.FramePending() {
		t.Error("the busy spinner did not ask for a frame")
	}
	reduced := reducedMotionTester(busyView)
	reduced.Advance(time.Second)
	if reduced.FramePending() {
		t.Error("the busy spinner keeps turning under Reduce Motion")
	}
	if info, ok := reduced.Access("Save"); !ok || !info.Disabled {
		t.Error("a busy button is not disabled")
	}
}

// TestPolishActionIconCursorAndSettle checks the disabled cursor and
// that the icon's press feedback settles on a tester clock.
func TestPolishActionIconCursorAndSettle(t *testing.T) {
	for _, tc := range []struct {
		name     string
		disabled bool
		cursor   ui.Cursor
	}{
		{"enabled", false, ui.CursorPointer},
		{"disabled", true, ui.CursorNotAllowed},
	} {
		t.Run(tc.name, func(t *testing.T) {
			view := func(c *ui.Context) {
				Apply(c, Options{Appearance: AppearanceLight})
				NewActionIcon(c, testIcon, "Copy").Disabled(tc.disabled)
			}
			tt := ui.NewTester(view, 320, 160)
			tt.Advance(time.Second)
			info, ok := tt.Access("Copy")
			if !ok {
				t.Fatal("the icon is not on screen")
			}
			tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
			if got := tt.Cursor(); got != tc.cursor {
				t.Errorf("the cursor is %v, want %v", got, tc.cursor)
			}
			if tc.disabled {
				// A disabled control keeps the not-allowed cursor and
				// takes no press, so there is no animation to settle.
				return
			}
			tt.Press(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
			tt.Advance(2 * MotionFast)
			if tt.FramePending() {
				t.Error("the icon press animation never settled")
			}
		})
	}
}

// TestPolishCheckGlyphEntrance checks that a check box that starts
// selected still arrives through the animation, and that Reduce Motion
// takes the glyph straight to its state.
func TestPolishCheckGlyphEntrance(t *testing.T) {
	checked := true
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewCheckbox(c, &checked, "同步")
	}
	tt := ui.NewTester(view, 320, 160)
	if !tt.FramePending() {
		t.Error("the first check entrance did not ask for a frame")
	}
	tt.Advance(2 * MotionFast)
	if tt.FramePending() {
		t.Error("the check entrance never settled")
	}
	if info, ok := tt.Access("同步"); !ok || !info.Checked {
		t.Fatal("the box did not read as checked after the entrance")
	}
	if err := tt.Click("同步"); err != nil {
		t.Fatal(err)
	}
	if !tt.FramePending() {
		t.Error("unchecking did not animate the glyph out")
	}
	tt.Advance(2 * MotionFast)
	if tt.FramePending() {
		t.Error("the check exit never settled")
	}
	if info, ok := tt.Access("同步"); ok && info.Checked {
		t.Error("the box still reads as checked")
	}

	checked = true
	still := reducedMotionTester(view)
	still.Advance(2 * MotionFast)
	if still.FramePending() {
		t.Error("the check entrance kept animating under Reduce Motion")
	}
}

// TestPolishRadioDotEntrance checks the dot's states and its animation.
func TestPolishRadioDotEntrance(t *testing.T) {
	value := "large"
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceDark})
		NewRadio(c, &value, "large", "大")
		NewRadio(c, &value, "small", "小")
	}
	tt := ui.NewTester(view, 320, 160)
	tt.Advance(2 * MotionFast)
	if tt.FramePending() {
		t.Error("the radio entrance never settled")
	}
	big, ok := tt.Access("大")
	if !ok || !big.Checked {
		t.Fatal("the chosen radio did not read as selected")
	}
	if info, ok := tt.Access("小"); !ok || info.Checked {
		t.Fatal("the other radio read as selected")
	}
	if err := tt.Click("小"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * MotionFast)
	if tt.FramePending() {
		t.Error("the radio change never settled")
	}
	if value != "small" {
		t.Errorf("the radio change left the value at %q", value)
	}
}

// TestPolishColorSwatchesTooltip checks that a named swatch describes
// itself and shows the name on hover: the theme picker is a color, not
// a word, so the tooltip carries the name.
func TestPolishColorSwatchesTooltip(t *testing.T) {
	red, green := ui.Hex("#ff0000"), ui.Hex("#00ff00")
	value := red
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewColorSwatches(c, &value,
			ColorSwatch{Color: red, Label: "绯红"},
			ColorSwatch{Color: green, Label: "草绿"},
		)
	}
	tt := ui.NewTester(view, 320, 160)
	for _, name := range []string{"绯红", "草绿"} {
		info, ok := tt.Access(name)
		if !ok {
			t.Fatalf("%s is not on screen", name)
		}
		if info.Description != name {
			t.Errorf("%s is described as %q", name, info.Description)
		}
	}
	info, _ := tt.Access("绯红")
	tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	tt.Advance(2 * time.Second)
	if _, ok := tt.Find("绯红"); !ok {
		t.Error("the swatch's name did not show as a tooltip")
	}
	tt.Advance(2 * MotionFast)
	if tt.FramePending() {
		t.Error("the swatch check entrance never settled")
	}
}

// TestPolishTrafficLightGlyphFades checks that a hovered traffic light
// paints its glyph through a fade on its own layer, and that lifting the
// pointer fades it out again.
func TestPolishTrafficLightGlyphFades(t *testing.T) {
	tt, _ := titleBarTester(t, TitleBarMac, TitleBarOptions{Name: "Demo"})
	closeLight, ok := tt.Access("Close")
	if !ok {
		t.Fatal("the close light is missing")
	}
	x, y := closeLight.Bounds.X+closeLight.Bounds.W/2, closeLight.Bounds.Y+closeLight.Bounds.H/2
	tt.Advance(time.Second)
	r0, g0, _ := testutil.Pixel(tt, x, y)
	tt.Move(x, y)
	if !tt.FramePending() {
		t.Error("hover did not start the glyph fade")
	}
	tt.Advance(2 * MotionFast)
	if tt.FramePending() {
		t.Error("the glyph fade never settled")
	}
	r1, g1, _ := testutil.Pixel(tt, x, y)
	if r1 >= r0 || g1 >= g0 {
		t.Errorf("the glyph did not darken the light: (%d, %d) -> (%d, %d)", r0, g0, r1, g1)
	}
	tt.Move(2, 200)
	tt.Advance(2 * MotionFast)
	r2, g2, _ := testutil.Pixel(tt, x, y)
	if r2 <= r1 || g2 <= g1 {
		t.Errorf("the glyph did not fade out: (%d, %d) -> (%d, %d)", r1, g1, r2, g2)
	}
}

// TestPolishIconSpinRespectsReduceMotion checks that Loop is not started
// when the desktop asks for less motion.
func TestPolishIconSpinRespectsReduceMotion(t *testing.T) {
	view := func(c *ui.Context) {
		Apply(c, Options{})
		NewIcon(c, testIcon).Spin()
	}
	normal := ui.NewTester(view, 200, 120)
	normal.Advance(time.Second)
	if !normal.FramePending() {
		t.Error("the spinning icon did not ask for another frame")
	}
	reduced := reducedMotionTester(view)
	reduced.Advance(time.Second)
	if reduced.FramePending() {
		t.Error("the icon keeps spinning under Reduce Motion")
	}
}
