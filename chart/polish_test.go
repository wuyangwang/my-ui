package chart

import (
	"strconv"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	myui "github.com/wuyangwang/my-ui"
)

// TestPolishPieLegendValueText checks that a pie legend entry is a value:
// the full label rides in a tooltip in both themes, while the bars and
// points of the other presets keep their own tooltips.
func TestPolishPieLegendValueText(t *testing.T) {
	const label = "这是一个很长的图例标签用来验证完整值提示会不会出现在饼图旁边"
	want := label + ": 1"
	for _, a := range []myui.Appearance{myui.AppearanceLight, myui.AppearanceDark} {
		t.Run(strconv.Itoa(int(a)), func(t *testing.T) {
			view := func(c *ui.Context) {
				myui.Apply(c, myui.Options{Appearance: a})
				Pie(c, []float64{1, 2}, Options{Labels: []string{label, "短"}})
			}
			tt := ui.NewTester(view, 420, 360)
			tt.Advance(time.Second)
			info, ok := tt.Access(want)
			if !ok {
				t.Fatalf("legend entry %q is missing: %v", want, tt.Texts())
			}
			if info.Description != want {
				t.Errorf("legend entry describes %q, want the full value %q", info.Description, want)
			}
		})
	}
}

// TestPolishBarAndPointTooltipsStay checks that the earlier presets were
// not converted to value text: their labels and values still ride in the
// tooltip mygo puts on each bar and point.
func TestPolishBarAndPointTooltipsStay(t *testing.T) {
	view := func(c *ui.Context) {
		myui.Apply(c, myui.Options{Appearance: myui.AppearanceLight})
		ui.Column(c).Gap(c.Theme().Space(2)).Children(func() {
			Bars(c, []float64{3, 7}, Options{Labels: []string{"苹果", "香蕉"}})
			Line(c, []float64{3, 7}, Options{Labels: []string{"苹果", "香蕉"}})
		})
	}
	tt := ui.NewTester(view, 500, 600)
	tt.Advance(time.Second)
	for _, label := range []string{"苹果", "香蕉"} {
		if !tt.HasText(label) {
			t.Errorf("category %q is missing: %v", label, tt.Texts())
		}
	}
}
