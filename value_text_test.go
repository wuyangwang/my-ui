package myui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestValueTextDescribesItsFullValue(t *testing.T) {
	const value = "A selected value"
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		ValueText(c, value)
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)
	if !tt.HasText(value) {
		t.Fatalf("%q is not on screen", value)
	}
	info, ok := tt.Access(value)
	if !ok {
		t.Fatal("the value is not on screen")
	}
	if info.Description != value {
		t.Errorf("the value describes %q, want %q", info.Description, value)
	}
}

func TestValueTextCanDropTheTooltip(t *testing.T) {
	view := func(c *ui.Context) {
		Apply(c, Options{Appearance: AppearanceLight})
		ValueText(c, "No tip", ValueTextOptions{NoTooltip: true})
	}
	tt := ui.NewTester(view, 320, 240)
	tt.Advance(time.Second)
	info, ok := tt.Access("No tip")
	if !ok {
		t.Fatal("the value is not on screen")
	}
	if info.Description != "" {
		t.Errorf("the opt-out still describes %q", info.Description)
	}
}
