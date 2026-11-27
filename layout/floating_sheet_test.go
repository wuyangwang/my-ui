package layout

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
)

func TestFloatingSheetOpenAndClose(t *testing.T) {
	open := true
	view := func(c *ui.Context) {
		NewFloatingSheet(c, &open, FloatingSheetProps{
			Title: "笔记", SnapPoints: []float32{0.3, 0.6},
		}, func() {
			ui.Text(c, "第一条笔记")
		})
	}
	tt := ui.NewTester(view, 400, 300)
	tt.Advance(time.Second)
	if !tt.HasText("笔记") || !tt.HasText("第一条笔记") {
		t.Fatal("the open sheet did not draw its title and content")
	}
	open = false
	tt.Frame()
	if tt.HasText("笔记") {
		t.Error("the closed sheet is still on screen")
	}
}

func TestFloatingSheetCloseButtonAndOptOut(t *testing.T) {
	for _, show := range []bool{true, false} {
		open := true
		view := func(c *ui.Context) {
			Apply(c, Options{Appearance: AppearanceLight})
			p := FloatingSheetProps{Title: "笔记", SnapPoints: []float32{0.3, 0.6}}
			if !show {
				hide := false
				p.ShowClose = &hide
			}
			NewFloatingSheet(c, &open, p, func() { ui.Text(c, "第一条笔记") })
		}
		tt := ui.NewTester(view, 400, 300)
		tt.Advance(time.Second)
		close, ok := tt.Access("Close")
		if show && !ok {
			t.Fatal("the sheet has no close button")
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
			t.Error("the close button did not close the sheet")
		}
	}
}

func TestFloatingSheetTitleDescribesItsFullValue(t *testing.T) {
	const title = "一个非常非常长的拖拽标题，超出宽度时仍要能读到完整内容"
	open := true
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewFloatingSheet(c, &open, FloatingSheetProps{Title: title}, nil)
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)
	info, ok := tt.Access(title)
	if !ok {
		t.Fatal("the sheet title is not on screen")
	}
	if info.Description != title {
		t.Errorf("the title describes %q, want %q", info.Description, title)
	}
}
