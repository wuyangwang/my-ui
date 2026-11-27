package ai

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
)

func TestModelPickerShowsGroupsAndChipsWhenOpen(t *testing.T) {
	options := []ModelOption{
		{ID: "a", Name: "Model A", Group: "Vendor One", Context: "128K", Price: "$"},
		{ID: "b", Name: "Model B", Group: "Vendor Two", Speed: "Fast"},
	}
	var text string
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewModelPicker(c, &text, options).Outline().Placeholder("搜索模型").Label("选择模型")
	}
	tt := ui.NewTester(view, 420, 300)
	tt.Advance(20 * time.Millisecond)
	if err := tt.Click("选择模型"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	for _, s := range []string{"Vendor One", "Model A", "128K", "Vendor Two", "Model B", "Fast"} {
		if _, ok := tt.Find(s); !ok {
			t.Errorf("the popup is missing %q", s)
		}
	}
}

func TestModelPickerIsReadOnlyAfterChoice(t *testing.T) {
	options := []ModelOption{{ID: "a", Name: "Alpha"}}
	var text string
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewModelPicker(c, &text, options).Outline().Label("选择模型")
	}
	tt := ui.NewTester(view, 420, 300)
	tt.Advance(20 * time.Millisecond)
	if err := tt.Click("选择模型"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	info, ok := tt.Access("选择模型")
	if !ok {
		t.Fatal("the trigger is missing")
	}
	if !info.ReadOnly {
		t.Error("the chosen model's field is still editable")
	}
	if text != "Alpha" {
		t.Errorf("the trigger shows %q, want Alpha", text)
	}
}

func TestModelPickerReportsTheChosenID(t *testing.T) {
	options := []ModelOption{
		{ID: "a", Name: "Alpha"},
		{ID: "b", Name: "Beta"},
	}
	var text string
	var p *ModelPicker
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		p = NewModelPicker(c, &text, options).Label("选择模型")
	}
	tt := ui.NewTester(view, 420, 300)
	tt.Advance(20 * time.Millisecond)
	if err := tt.Click("选择模型"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	if err := tt.Click("Beta"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	if got := p.Chosen(); got != "b" {
		t.Errorf("Chosen is %q, want %q", got, "b")
	}
	if sel := p.Selected(); sel == nil || sel.ID != "b" {
		t.Errorf("Selected is %v, want Beta", sel)
	}
	if text != "Beta" {
		t.Errorf("the search field holds %q, want %q", text, "Beta")
	}
}

func TestModelPickerLongValuesDescribeThemselves(t *testing.T) {
	const name = "models/gpt-5-ultra-2026-11-27-with-a-very-long-name"
	const chip = "一个非常非常长的上下文窗口描述"
	options := []ModelOption{{ID: "a", Name: name, Group: "Long group", Context: chip}}
	var text string
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceDark})
		NewModelPicker(c, &text, options).Outline().Label("选择模型")
	}
	tt := ui.NewTester(view, 420, 300)
	if err := tt.Click("选择模型"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(100 * time.Millisecond)
	for _, s := range []string{name, chip, "Long group"} {
		info, ok := tt.Access(s)
		if !ok {
			t.Fatalf("the popup is missing %q; texts: %v", s, tt.Texts())
		}
		if info.Description != s {
			t.Errorf("the tip for %q describes %q", s, info.Description)
		}
	}
}

func TestModelPickerValueTooltipShowsOnHover(t *testing.T) {
	const name = "an-exceptionally-long-model-name-that-needs-a-tooltip"
	options := []ModelOption{{ID: "a", Name: name}}
	var text string
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewModelPicker(c, &text, options).Label("选择模型")
	}
	tt := ui.NewTester(view, 420, 300)
	if err := tt.Click("选择模型"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	r, ok := tt.Find(name)
	if !ok {
		t.Fatalf("the option %q is missing", name)
	}
	count := func(s string) int {
		n := 0
		for _, got := range tt.Texts() {
			if got == s {
				n++
			}
		}
		return n
	}
	before := count(name)
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second) // the tip's delay is on the tester's clock
	if after := count(name); after != before+1 {
		t.Errorf("hovering the name shows %d copies of it, want %d (texts: %v)", after, before+1, tt.Texts())
	}
}

func TestModelPickerKeepsTheInputAcrossFrames(t *testing.T) {
	var text string
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		NewModelPicker(c, &text, []ModelOption{{ID: "a", Name: "Alpha"}}).Outline().Label("选择模型")
	}
	tt := ui.NewTester(view, 420, 300)
	if err := tt.Click("选择模型"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(20 * time.Millisecond)
	tt.Type("abc")
	tt.Advance(300 * time.Millisecond)
	if text != "abc" {
		t.Errorf("the query is %q after later frames, want %q", text, "abc")
	}
	if info, ok := tt.Access("选择模型"); !ok || info.Value != "abc" {
		t.Errorf("the input lost its text: value %q, found %v", info.Value, ok)
	}
}

func TestModelPickerEmptyText(t *testing.T) {
	options := []ModelOption{{ID: "a", Name: "Alpha"}}
	text := "zzz"
	var p *ModelPicker
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceDark})
		p = NewModelPicker(c, &text, options)
		p.EmptyText("没有模型")
		p.Label("选择模型")
	}
	tt := ui.NewTester(view, 420, 300)
	tt.Advance(20 * time.Millisecond)
	if err := tt.Click("选择模型"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if _, ok := tt.Find("没有模型"); !ok {
		t.Errorf("the empty popup shows no hint; texts: %v", tt.Texts())
	}
}
