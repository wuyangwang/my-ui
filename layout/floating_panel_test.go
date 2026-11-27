package layout

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
)

func TestFloatingPanelOpenAndClose(t *testing.T) {
	open := true
	view := func(c *ui.Context) {
		if NewFloatingPanel(c, &open, FloatingPanelProps{Title: "任务面板"}, func() {
			ui.Text(c, "运行步骤")
		}).Open() {
			ui.Text(c, "已打开")
		}
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Advance(time.Second)
	if !tt.HasText("任务面板") || !tt.HasText("运行步骤") {
		t.Fatal("the open panel did not draw its title and body")
	}
	open = false
	tt.Frame()
	if tt.HasText("任务面板") {
		t.Error("the closed panel is still on screen")
	}
}

func TestFloatingPanelCloseButtonAndOptOut(t *testing.T) {
	for _, show := range []bool{true, false} {
		open := true
		view := func(c *ui.Context) {
			Apply(c, Options{Appearance: AppearanceLight})
			p := FloatingPanelProps{Title: "任务面板"}
			if !show {
				hide := false
				p.ShowClose = &hide
			}
			NewFloatingPanel(c, &open, p, func() { ui.Text(c, "运行步骤") })
		}
		// The panel's default height is 80 theme spacing steps, so give
		// it a window tall enough to keep the header on screen.
		tt := ui.NewTester(view, 400, 400)
		tt.Advance(time.Second)
		close, ok := tt.Access("Close")
		if show && !ok {
			t.Fatal("the panel has no close button")
		}
		if !show {
			if ok {
				t.Fatal("the close button survived the opt-out")
			}
			continue
		}
		b := close.Bounds
		tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
		tt.Advance(time.Second)
		if open {
			t.Error("the close button did not close the panel")
		}
	}
}

func TestFloatingPanelTitleDescribesItsFullValue(t *testing.T) {
	const title = "一个非常非常长的面板标题，超出了标题行宽度仍要能读到完整内容"
	open := true
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewFloatingPanel(c, &open, FloatingPanelProps{Title: title}, nil)
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)
	info, ok := tt.Access(title)
	if !ok {
		t.Fatal("the panel title is not on screen")
	}
	if info.Description != title {
		t.Errorf("the title describes %q, want %q", info.Description, title)
	}
}
