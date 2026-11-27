package display

import (
	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
)

// NewList builds mygo's virtual list in a shadcn container: the theme's
// surface, a hairline border, a rounded face and a little padding. The
// scrolling surface is the container itself, so the list keeps mygo's
// height rules and the caller can still size or grow the returned
// element.
//
// Everything the list does — virtual rows, selection, keys, reordering,
// keyboard and assistive technology — stays with mygo. The state pointer
// is passed through untouched: the app owns ListState.Selected, Key and
// ScrollTo as before.
//
//	display.NewList(c, &app.files, len(app.files), func(i int) {
//		ui.Text(c, app.files[i])
//	})
//
// The colors and metrics are read from c.Theme() on each build, and
// changes fade through StateTransition, so a theme change lands on the
// next frame. There are no timers or goroutines.
//
// NewList and NewSortableList are independent: the latter adds a drag
// grip to each row, while this one only supplies the container.
func NewList(c *ui.Context, state *ui.ListState, n int, row func(i int)) ui.Element {
	if c == nil {
		return ui.Element{}
	}
	t := c.Theme()
	// The Rows builder exposes ListRow.Hovered, so each row can carry a
	// quiet tint without taking the click away from the list: mygo's row
	// still handles selection and the keyboard. Reading Hovered rebuilds
	// that row as the pointer comes and goes.
	return ui.List(c, state, n).Rows(func(r ui.ListRow) {
		bg := ui.Transparent
		if r.Selected() {
			// Selection wins over hover: a selected row keeps the
			// accent tint while the pointer is on it, and only gets
			// a slightly stronger shade, never the plain hover face.
			bg = t.Accent.Alpha(0.14)
			if r.Hovered() {
				bg = t.Accent.Alpha(0.22)
			}
		} else if r.Hovered() {
			bg = t.SurfaceHover
		}
		ui.Row(r.Context).FillWidth().AlignItems(ui.Center).
			Padding(t.Space(1), t.Space(2)).
			Background(bg).Transition(StateTransition()).Children(func() {
			if row != nil {
				row(r.Index)
			}
		})
	}).Background(t.Surface).Border(1, t.Border).
		Radius(Radius(t, RadiusLg)).Padding(t.Space(2)).
		Transition(StateTransition())
}
