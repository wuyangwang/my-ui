package overlays

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
	ctrlpkg "github.com/wuyangwang/my-ui/controls"
)

func alertDialogFixture(open *bool, result *string, appearance Appearance) func(*ui.Context) {
	return func(c *ui.Context) {
		Apply(c, Options{Appearance: appearance})
		NewAlertDialog(c, AlertDialogOptions{
			Open:    open,
			Title:   "删除项目？",
			Message: "此操作不能撤销。",
			Actions: []DialogAction{
				{Label: "取消", OnClick: func() { *result = "cancelled" }},
				{Label: "确认删除", Kind: Destructive, OnClick: func() { *result = "deleted" }},
			},
			OnDismiss: func() { *result = "dismissed" },
		})
	}
}

func TestAlertDialogActionWritesThroughItsOnClick(t *testing.T) {
	open, result := false, ""
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		b := ctrlpkg.NewButton(c, "打开警告")
		if b.Clicked() {
			open = true
		}
		NewAlertDialog(c, AlertDialogOptions{
			Open:    &open,
			Title:   "删除项目？",
			Message: "此操作不能撤销。",
			Actions: []DialogAction{
				{Label: "取消", OnClick: func() { result = "cancelled" }},
				{Label: "确认删除", Kind: Destructive, OnClick: func() { result = "deleted" }},
			},
		})
	}
	tt := ui.NewTester(view, 500, 400)
	if err := tt.Click("打开警告"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.Find("删除项目？"); !ok {
		t.Fatal("the alert's title is not on screen")
	}
	if result != "" {
		t.Fatalf("an idle alert reported %q", result)
	}
	if err := tt.Click("确认删除"); err != nil {
		t.Fatal(err)
	}
	if open {
		t.Error("the alert stayed open after its button")
	}
	if result != "deleted" {
		t.Errorf("the result is %q, want %q", result, "deleted")
	}
}

func TestAlertDialogEscapeCallsOnDismiss(t *testing.T) {
	open, result := true, ""
	tt := ui.NewTester(alertDialogFixture(&open, &result, AppearanceLight), 500, 400)
	tt.Key(0, ui.KeyEscape)
	if open {
		t.Error("Escape left the alert open")
	}
	if result != "dismissed" {
		t.Errorf("the result is %q, want %q", result, "dismissed")
	}
}

func TestAlertDialogLateOnDismissFires(t *testing.T) {
	open, result := true, ""
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		a := NewAlertDialog(c, AlertDialogOptions{
			Open:    &open,
			Title:   "删除项目？",
			Actions: []DialogAction{{Label: "确认", OnClick: func() { result = "ok" }}},
		})
		a.OnDismiss(func() { result = "dismissed" })
	}
	tt := ui.NewTester(view, 500, 400)
	tt.Key(0, ui.KeyEscape)
	if result != "dismissed" {
		t.Errorf("late OnDismiss got %q, want %q", result, "dismissed")
	}
}

func TestAlertDialogFollowsTheTheme(t *testing.T) {
	for _, a := range []Appearance{AppearanceLight, AppearanceDark} {
		open, result := true, ""
		tt := ui.NewTester(alertDialogFixture(&open, &result, a), 500, 400)
		for _, s := range []string{"删除项目？", "此操作不能撤销。", "取消", "确认删除"} {
			if _, ok := tt.Find(s); !ok {
				t.Errorf("%v: %q is not on screen", a, s)
			}
		}
	}
}

func TestAlertDialogCloseButtonAndOptOut(t *testing.T) {
	for _, show := range []bool{true, false} {
		open, dismissed := true, false
		view := func(c *ui.Context) {
			Apply(c, Options{Appearance: AppearanceLight})
			a := NewAlertDialog(c, AlertDialogOptions{
				Open:      &open,
				Title:     "删除项目？",
				Message:   "此操作不能撤销。",
				Actions:   []DialogAction{{Label: "取消"}},
				OnDismiss: func() { dismissed = true },
			})
			a.ShowClose(show)
		}
		tt := ui.NewTester(view, 500, 400)
		tt.Advance(time.Second)
		close, ok := tt.Access("Close")
		if show && !ok {
			t.Fatal("the alert has no close button")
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
			t.Error("the close button did not close the alert")
		}
		if !dismissed {
			t.Error("the close button did not report OnDismiss")
		}
	}
}

func TestAlertDialogShowCloseOptionHidesTheButton(t *testing.T) {
	open, hide := true, false
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewAlertDialog(c, AlertDialogOptions{
			Open:      &open,
			Title:     "删除项目？",
			ShowClose: &hide,
		})
	}
	tt := ui.NewTester(view, 500, 400)
	tt.Advance(time.Second)
	if _, ok := tt.Access("Close"); ok {
		t.Fatal("ShowClose false still drew the close button")
	}
}

func TestAlertDialogTitleDescribesItsFullValue(t *testing.T) {
	const title = "一个非常非常长的标题，放不进一行时要能读到完整内容"
	open := true
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewAlertDialog(c, AlertDialogOptions{Open: &open, Title: title})
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)
	// The dialog panel itself is named after the title, so ask for the
	// text node rather than the panel to read the value's tooltip.
	info, ok := tt.AccessByRole(ui.RoleText, title)
	if !ok {
		t.Fatal("the title is not on screen")
	}
	if info.Description != title {
		t.Errorf("the title describes %q, want %q", info.Description, title)
	}
}
