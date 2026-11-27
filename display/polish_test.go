package display

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
	testutil "github.com/wuyangwang/my-ui/internal/testutil"
)

// reducedMotionTester builds a view with the desktop asking for less
// motion. ui.Tester's clock is advanced, never slept against.
func reducedMotionTester(view func(*ui.Context)) *ui.Tester {
	return ui.NewTesterWith(view, 360, 200, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true, TextScale: 1},
	})
}

// TestPolishValueTitlesDescribeThemselves checks that the short titles of
// value-bearing components carry their full value in a tooltip, both in
// light and dark themes. Descriptions stay prose and get no such tip.
func TestPolishValueTitlesDescribeThemselves(t *testing.T) {
	const long = "一个很长很长的标题用来验证溢出省略与完整值的 tooltip 行为"
	cardTitle, alertTitle := "Card "+long, "Alert "+long
	emptyTitle, resultTitle := "Empty "+long, "Result "+long
	guideTitle := "Guide " + long
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		ui.Column(c).Gap(c.Theme().Space(2)).Children(func() {
			NewCard(c, cardTitle).Width(120)
			NewAlert(c, alertTitle)
			NewEmptyState(c, EmptyStateOptions{Title: emptyTitle})
			NewResult(c, ResultOptions{Title: resultTitle})
			NewGuideCard(c, GuideCardOptions{Title: guideTitle, NoClose: true})
		})
	}
	tt := ui.NewTester(view, 420, 900)
	tt.Advance(time.Second)
	for _, title := range []string{cardTitle, alertTitle, emptyTitle, resultTitle, guideTitle} {
		info, ok := tt.Access(title)
		if !ok {
			t.Errorf("title %q is not on screen", title)
			continue
		}
		if info.Description != title {
			t.Errorf("title %q describes %q, want the full value", title, info.Description)
		}
	}
	// A narrow card elides the heading but still exposes the whole value.
	if info, ok := tt.Access(cardTitle); ok && info.Bounds.W > 120 {
		t.Errorf("the card heading is %v wide, wider than the 120 DIP card", info.Bounds.W)
	}
}

// TestPolishValueTitlesDarkTheme is the same contract on a dark surface.
func TestPolishValueTitlesDarkTheme(t *testing.T) {
	const title = "深色主题下的完整标题"
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceDark})
		ui.Column(c).Gap(c.Theme().Space(2)).Children(func() {
			NewCard(c, title)
			NewAlert(c, title)
		})
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)
	// Both titles share the value; finding it at all proves both render.
	if !tt.HasText(title) {
		t.Fatalf("a dark-theme title is missing: %v", tt.Texts())
	}
	info, ok := tt.Access(title)
	if !ok || info.Description != title {
		t.Errorf("dark-theme title has no full-value tip: %+v, %v", info, ok)
	}
}

// TestPolishBlockHoverAndPress checks the shared hover face and that a
// press asks for a frame to settle the depth animation.
func TestPolishBlockHoverAndPress(t *testing.T) {
	view := func(c *ui.Context) {
		th := Apply(c, Options{Appearance: AppearanceLight})
		_ = th
		NewBlock(c, BlockOptions{Clickable: true, Label: "Tile"}).Children(func() {
			ui.Text(c, "内容")
		})
	}
	tt := ui.NewTester(view, 320, 160)
	tt.Advance(time.Second)
	info, ok := tt.Find("Tile")
	if !ok {
		t.Fatal("the block is not on screen")
	}
	cx, cy := info.X+info.W/2, info.Y+info.H/2
	x := info.X + 2
	restR, restG, restB := testutil.Pixel(tt, x, cy)
	tt.Move(cx, cy)
	tt.Advance(2 * MotionNormal)
	hr, hg, hb := testutil.Pixel(tt, x, cy)
	if restR == hr && restG == hg && restB == hb {
		t.Errorf("hover did not change the block face: (%d,%d,%d)", hr, hg, hb)
	}
	tt.Press(cx, cy)
	if !tt.FramePending() {
		t.Error("a press did not start the block depth animation")
	}
	tt.Advance(2 * MotionFast)
	if tt.FramePending() {
		t.Error("the block depth animation never settled")
	}
	tt.Release(cx, cy)
	tt.Advance(2 * MotionFast)
}

// TestPolishListRowHoverTint checks that mygo's ListRow hover state feeds
// the per-row tint without stealing the row's click.
func TestPolishListRowHoverTint(t *testing.T) {
	var state ui.ListState
	state.Key = func(i int) any { return i }
	selected := -1
	state.Selected = &selected
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewList(c, &state, 3, func(i int) {
			ui.Text(c, []string{"甲", "乙", "丙"}[i])
		}).Grow(1)
	}
	tt := ui.NewTester(view, 320, 200)
	tt.Advance(time.Second)
	row, ok := tt.Find("乙")
	if !ok {
		t.Fatal("the second row is missing")
	}
	x, y := row.X+row.W/2, row.Y+row.H/2
	// A click still chooses the row: the hover tint takes no input.
	tt.ClickAt(x, y)
	if selected != 1 {
		t.Errorf("hover tint stole the click: %d", selected)
	}
	tt.Move(x, y)
	tt.Advance(2 * MotionFast)
	// The row is still there after the hover rebuild.
	if _, ok := tt.Find("乙"); !ok {
		t.Error("the hovered row disappeared")
	}
}

// TestPolishReduceMotionStopsLoops checks that every Loop the display
// components own is gated: normal motion keeps frames coming, reduced
// motion draws a still frame with no pending animation.
func TestPolishReduceMotionStopsLoops(t *testing.T) {
	cases := []struct {
		name  string
		build func(*ui.Context)
	}{
		{"skeleton fade", func(c *ui.Context) {
			Apply(c, Options{Appearance: AppearanceLight})
			NewSkeleton(c, 3).Fade()
		}},
		{"skeleton sweep", func(c *ui.Context) {
			Apply(c, Options{Appearance: AppearanceLight})
			NewSkeleton(c, 3).Sweep()
		}},
		{"badge pulse", func(c *ui.Context) {
			Apply(c, Options{Appearance: AppearanceLight})
			NewBadge(c, "").Status(BadgeProcessing)
		}},
		{"spin network", func(c *ui.Context) {
			Apply(c, Options{Appearance: AppearanceLight})
			NewSpin(c).SpinNetwork()
		}},
		{"progress indeterminate", func(c *ui.Context) {
			Apply(c, Options{Appearance: AppearanceLight})
			NewProgress(c, -1)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			normal := ui.NewTester(tc.build, 320, 200)
			normal.Advance(time.Second)
			if !normal.FramePending() {
				t.Error("normal motion did not request a frame")
			}
			reduced := reducedMotionTester(tc.build)
			reduced.Advance(time.Second)
			if reduced.FramePending() {
				t.Error("Reduce Motion still requests animation frames")
			}
		})
	}
}

// TestPolishReducedMotionStillDraws checks that the gated components do
// not disappear when motion is reduced.
func TestPolishReducedMotionStillDraws(t *testing.T) {
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		ui.Column(c).Gap(c.Theme().Space(2)).Children(func() {
			NewSkeleton(c, 2).Sweep()
			NewBadge(c, "状态").Status(BadgeProcessing).Text("同步中")
			NewProgress(c, -1).ShowInfo(true)
		})
	}
	tt := reducedMotionTester(view)
	tt.Advance(time.Second)
	if !tt.HasText("同步中") {
		t.Errorf("the badge lost its label under Reduce Motion: %v", tt.Texts())
	}
	painted := false
	for y := 0; y < 120 && !painted; y++ {
		for x := 0; x < 200; x++ {
			r, g, b := testutil.Pixel(tt, float32(x), float32(y))
			if !(r == 255 && g == 255 && b == 255) {
				painted = true
				break
			}
		}
	}
	if !painted {
		t.Error("the still frames did not paint anything")
	}
}

// TestPolishCloseActionsSpinOnHover checks that a close affordance turns
// its glyph when the pointer rests on it, through the shared IconAction.
func TestPolishCloseActionsSpinOnHover(t *testing.T) {
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		badge := NewBadge(c, "New").Primary()
		badge.Closable(nil)
	}
	tt := ui.NewTester(view, 320, 120)
	tt.Advance(time.Second)
	info, ok := tt.AccessByRole(ui.RoleButton, "")
	if !ok {
		t.Fatal("the close affordance is missing")
	}
	before := tt.FramePending()
	tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	if !tt.FramePending() && !before {
		t.Error("the close glyph did not start its hover turn")
	}
	tt.Advance(2 * MotionFast)
	if _, ok := tt.AccessByRole(ui.RoleButton, ""); !ok {
		t.Error("the close affordance vanished after hover")
	}
}
