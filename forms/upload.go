package forms

import (
	. "github.com/wuyangwang/my-ui"

	"github.com/egoist/mygo/ui"
	"github.com/wuyangwang/my-ui/controls"
	"github.com/wuyangwang/my-ui/icons"
)

// UploadOptions configures NewUpload.
type UploadOptions struct {
	// Accept filters dropped and picked paths; nil accepts all.
	Accept func(path string) bool
	// OnFiles receives the accepted paths, from either path.
	OnFiles func(paths []string)
	// OnPick, when set, adds a button that opens the system file picker.
	// The app supplies it: mygo's OpenFile lives in mygo's root package,
	// which a library must not import. It returns the chosen path and
	// whether a file was chosen; on true the path goes through Accept and
	// OnFiles just like a dropped one.
	OnPick func() (path string, ok bool)
}

// NewUpload builds a drop zone with an optional "open" button. MyGo hands
// the dropped file paths to the element; the library never touches the
// filesystem. Clicking the button calls OnPick, and the chosen path, when
// there is one, takes the same route as a drop. The zone takes the theme's
// hover surface under the pointer; an accepted path briefly turns the upload
// glyph to the theme's success color through a framework animation.
func NewUpload(c *ui.Context, o UploadOptions) ui.Element {
	t := c.Theme()
	face := ui.Row(c).FillWidth().Height(t.Space(30)).
		AlignItems(ui.Center).Justify(ui.Center).Gap(t.Space(2)).
		Radius(Radius(t, RadiusMd)).Border(1, t.Border).
		Transition(StateTransition())
	// A dragged-over zone takes the accent; otherwise the pointer takes
	// the theme's hover surface and a shaded border. Both are read from
	// the theme of this frame, never cached.
	bg, border := frameHover(t, face, t.Surface, t.Border, 1)
	if face.FileDragOver() {
		bg, border = t.Accent.Alpha(0.08), t.Accent
	}
	face = face.Background(bg).Border(1, border)

	// A successful drop turns the glyph to the theme's success color for
	// two frames; the framework animation fades it in and back out. The
	// count lives on the drop zone, so no timer or goroutine is involved,
	// and AnimateColor keeps the frames coming while it moves.
	ackFrames := ui.Local(face, "upload-ack-frames", func() int { return 0 })
	if paths := face.DroppedFiles(); len(paths) > 0 && reportFiles(o, paths) {
		*ackFrames = 2
	} else if *ackFrames > 0 {
		*ackFrames--
	}
	face.Children(func() {
		ink := t.TextMuted
		if *ackFrames > 0 {
			ink = t.Success
		}
		glyph := ui.Icon(c, icons.Upload()).Size(IconSizeLg, IconSizeLg)
		glyph.TextColor(glyph.AnimateColor("upload-ack", ink, ui.Animation{Duration: MotionFast}))
		ui.Column(c).Gap(t.Space(1)).Children(func() {
			ui.Text(c, Message(c, "dropFiles")).FontSize(TextSize(t, TextSm)).Bold()
			ui.Text(c, Message(c, "dropHint")).
				FontSize(TextSize(t, TextXs)).TextColor(t.TextMuted)
		})
		if o.OnPick != nil {
			open := controls.NewButton(c, Message(c, "open")).Outline().Sm()
			if open.Clicked() {
				if path, ok := o.OnPick(); ok && reportFiles(o, []string{path}) {
					*ackFrames = 2
				}
			}
		}
	})
	return face
}

// reportFiles filters paths through Accept and hands the kept ones to
// OnFiles. Both the drop and the pick path use it. It reports whether any
// path was accepted, which is the drop zone's success acknowledgement.
func reportFiles(o UploadOptions, paths []string) bool {
	kept := []string{}
	for _, path := range paths {
		if o.Accept == nil || o.Accept(path) {
			kept = append(kept, path)
		}
	}
	if len(kept) > 0 && o.OnFiles != nil {
		o.OnFiles(kept)
	}
	return len(kept) > 0
}
