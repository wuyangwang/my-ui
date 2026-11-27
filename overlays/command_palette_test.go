package overlays

import (
	"testing"
	"time"

	. "github.com/wuyangwang/my-ui"

	"github.com/egoist/mygo/ui"
)

func TestCommandPaletteFiltersAndRuns(t *testing.T) {
	open, query := true, ""
	called := ""
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewCommandPalette(c, &open, &query, []Command{
			{Label: "新建文件", OnSelect: func() { called = "新建文件" }},
			{Label: "打开文件", OnSelect: func() { called = "打开文件" }},
		})
	}
	tt := ui.NewTester(view, 640, 480)
	tt.Advance(time.Second)
	if err := tt.Click("打开文件"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if called != "打开文件" {
		t.Errorf("the selected command is %q, want 打开文件", called)
	}
	if open {
		t.Error("choosing a command did not close the palette")
	}
}

func TestCommandPaletteCloseButtonAndOptOut(t *testing.T) {
	for _, show := range []bool{true, false} {
		open, query := true, ""
		view := func(c *ui.Context) {
			Apply(c, Options{Appearance: AppearanceLight})
			var opts []CommandPaletteOptions
			if !show {
				hide := false
				opts = append(opts, CommandPaletteOptions{ShowClose: &hide})
			}
			NewCommandPalette(c, &open, &query, []Command{{Label: "新建文件"}}, opts...)
		}
		tt := ui.NewTester(view, 640, 480)
		tt.Advance(time.Second)
		close, ok := tt.Access("Close")
		if show && !ok {
			t.Fatal("the palette has no close button")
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
			t.Error("the close button did not close the palette")
		}
	}
}
