package display

import (
	. "github.com/wuyangwang/my-ui"

	"github.com/egoist/mygo/ui"
	"github.com/wuyangwang/my-ui/icons"
)

// SortableList is mygo's List with a grip on each row. The app owns the
// order and sets ListState.Reorder, as mygo requires; the icon is only
// the affordance that tells the user rows can be dragged. The grip takes
// the hovered row's accent ink through AnimateColor, so it warms up as
// the pointer finds the row without taking the drag from mygo.
type SortableList struct {
	ui.Element
}

// NewSortableList builds n rows; item draws one row's content. Rows use
// mygo's ListRow, whose Hovered reports the pointer over the row, so the
// content can carry a quiet hover tint without stealing the click.
func NewSortableList(c *ui.Context, state *ui.ListState, n int, item func(i int)) *SortableList {
	t := c.Theme()
	el := ui.List(c, state, n).Rows(func(r ui.ListRow) {
		bg := ui.Transparent
		ink := t.TextMuted
		if r.Selected() {
			bg = t.Accent.Alpha(0.14)
			ink = t.Accent
			if r.Hovered() {
				bg = t.Accent.Alpha(0.22)
			}
		} else if r.Hovered() {
			bg = t.SurfaceHover
			ink = t.Accent
		}
		ui.Row(r.Context).FillWidth().AlignItems(ui.Center).Gap(t.Space(2)).
			Padding(t.Space(1), t.Space(2)).
			Background(bg).Transition(StateTransition()).Children(func() {
			grip := ui.Icon(r.Context, icons.GripVertical()).Size(IconSizeSm, IconSizeSm)
			grip.TextColor(grip.AnimateColor("grip-ink", ink,
				ui.Animation{Duration: MotionFast}))
			if item != nil {
				item(r.Index)
			}
		})
	})
	return &SortableList{Element: el}
}
