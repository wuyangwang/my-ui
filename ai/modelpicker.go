package ai

import (
	"strings"

	"github.com/egoist/mygo/ui"
	. "github.com/wuyangwang/my-ui"
	formspkg "github.com/wuyangwang/my-ui/forms"
	"github.com/wuyangwang/my-ui/icons"
)

// ModelOption is one model the picker offers. Group heads a section, Icon
// replaces the default model glyph, and Context, Speed and Price show as
// small capability chips. Names, group heads and chips are value labels:
// a long one shows an ellipsis and a tooltip with the whole string.
// Disabled models are shown but cannot be chosen.
type ModelOption struct {
	ID          string
	Name        string
	Group       string
	Description string
	Icon        *ui.SVG
	Context     string
	Speed       string
	Price       string
	Disabled    bool
}

// Text is the label shown in the popup and echoed into the search field
// when the model is chosen.
func (o ModelOption) Text() string {
	if o.Name != "" {
		return o.Name
	}
	return o.ID
}

// ModelPicker is a searchable drop-down of models. Its trigger is a text
// field whose content the app owns; the chosen ID is reported for one frame
// by mygo and kept on the input for later frames. A chevron beside the input
// turns while the popup shows, and the tick on the chosen option arrives
// with a fade and a scale; both ride on mygo's animations, so the desktop's
// Reduce Motion preference is respected.
//
//	var query string
//	picker := ai.NewModelPicker(c, &query, models).Outline()
//	if picker.Changed() {
//		app.model = picker.Chosen()
//	}
type ModelPicker struct {
	ui.Element // the text input, the control a Field describes
	c          *ui.Context
	parts      ui.ComboboxParts
	root       ui.Element // the frame around the input and the chevron
	glyph      ui.Element // the stable slot holding the chevron
	text       *string
	options    []ModelOption
	variant    Variant
	size       Size
	shape      Shape
	width      float32
	invalid    bool
	chosen     *string
	emptyRef   *string
	filterRef  *func(ModelOption, string) bool
	// editableAfterChoice keeps the trigger writable once a model is
	// chosen. The default is read-only: the chosen name is a value, not
	// a query the app might accidentally edit.
	editableAfterChoice bool
}

// NewModelPicker builds a model drop-down over text and options. text is the
// app's search field: the picker writes the chosen model's name into it and
// reads what the user typed to narrow the list. The text input keeps its
// identity across frames: the frame and the chevron are built around it, so
// the caret and the editor state survive a rebuild of the picker.
func NewModelPicker(c *ui.Context, text *string, options []ModelOption) *ModelPicker {
	p := &ModelPicker{c: c, text: text, options: options}
	t := c.Theme()
	root := ui.Row(c).AlignItems(ui.Center)
	p.root = root
	root.Children(func() {
		p.parts = ui.ComboboxBase(c, text)
		p.parts.Input = p.parts.Input.Grow(1).MinWidth(t.Space(30))
		p.Element = p.parts.Input
		p.glyph = ui.Row(c).AlignItems(ui.Center)
	})
	p.chosen = ui.Local(root, "model-chosen", func() string { return "" })
	p.emptyRef = ui.Local(root, "model-empty", func() string { return "" })
	p.filterRef = ui.Local(root, "model-filter", func() func(ModelOption, string) bool { return nil })

	p.parts.Popup(func(panel ui.Element) {
		t := c.Theme()
		panel.Background(t.Background).Border(1, t.Border).Radius(Radius(t, RadiusMd)).
			Padding(t.Space(1)).Gap(t.Space(0.5)).
			Shadow(0, 2, 8, 0, t.TextMuted.Alpha(0.15))
		filter := strings.TrimSpace(*text)
		group := ""
		matched := 0
		panel.Children(func() {
			for _, o := range options {
				if filter != "" && !p.matches(o, filter) {
					continue
				}
				matched++
				if o.Group != "" && o.Group != group {
					group = o.Group
					ValueText(c, group).FontSize(TextSize(t, TextXs)).TextColor(t.TextMuted).
						Padding(t.Space(1), t.Space(2))
				}
				item := p.parts.Item(o.ID)
				item.Disabled(o.Disabled)
				// One state a time: the pointer's row tints on hover,
				// keyboard highlight keeps mygo's own look, and both
				// fade through the shared transition.
				if !o.Disabled && (item.Hovered() || item.Highlighted()) {
					item = item.Background(t.SurfaceHover)
				}
				item = item.Transition(StateTransition())
				item.Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(t.Space(2)).
						Padding(t.Space(1), t.Space(2)).Children(func() {
						glyph := o.Icon
						if glyph == nil {
							glyph = icons.CpuAi()
						}
						ui.Icon(c, glyph).Size(IconSizeSm, IconSizeSm).TextColor(t.Accent)
						ui.Column(c).Gap(0).Grow(1).Children(func() {
							// The name is a value: one line with an ellipsis
							// and a tip carrying the whole string. The
							// description is user-supplied prose and stays
							// multi-line.
							ValueText(c, o.Text())
							if o.Description != "" {
								ui.Text(c, o.Description).FontSize(TextSize(t, TextXs)).TextColor(t.TextMuted)
							}
						})
						if o.ID == *p.chosen {
							p.check(c, t, o.ID)
						}
					})
					if o.Context != "" || o.Speed != "" || o.Price != "" {
						ui.Row(c).Gap(t.Space(1)).Padding(0, t.Space(4)).Children(func() {
							for _, chip := range []string{o.Context, o.Speed, o.Price} {
								if chip != "" {
									modelChip(c, t, chip)
								}
							}
						})
					}
				})
			}
			if matched == 0 && *p.emptyRef != "" {
				ValueText(c, *p.emptyRef).TextColor(t.TextMuted).
					FontSize(TextSize(t, TextSm)).Padding(t.Space(2))
			}
		})
	})
	p.glyph.Children(func() { p.chevron() })

	// MyGo reports a choice for one frame only. Copy it onto the input now
	// and echo the model's name into the text the app holds.
	if v, ok := p.parts.Chosen(); ok {
		*p.chosen = v
		for _, o := range options {
			if o.ID == v {
				*text = o.Text()
				break
			}
		}
	}
	p.apply()
	return p
}

// chevron draws the arrow beside the input. It turns to point up while the
// popup shows. The rotation rides on mygo's animation, so Reduce Motion
// shows the two positions at once.
func (p *ModelPicker) chevron() {
	c := p.c
	turn := float32(0)
	if p.parts.Open() {
		turn = 180
	}
	arrow := ui.Icon(c, icons.ChevronDown()).Size(IconSizeSm, IconSizeSm).
		TextColor(c.Theme().TextMuted)
	arrow = arrow.Rotate(arrow.AnimateTo("model-arrow", turn, ui.Animation{Duration: MotionNormal}))
}

// check draws the tick of the chosen option. Its opacity fades and its
// scale grows the first time that option shows the mark: the seed lives on
// the picker's stable frame, because a popup rebuilds its rows each frame.
// Both values ride on mygo's animations, so Reduce Motion takes them to
// their target at once (the fade is NonMotion, so it still fades).
func (p *ModelPicker) check(c *ui.Context, t *ui.Theme, id string) {
	fadeKey, growKey := "model-check-fade:"+id, "model-check-grow:"+id
	entered := ui.Local(p.root, "model-check-entered:"+id, func() bool { return false })
	if !*entered {
		p.root.Jump(fadeKey, 0)
		p.root.Jump(growKey, 0)
		*entered = true
		c.Invalidate()
	}
	fade := p.root.AnimateTo(fadeKey, 1, ui.Animation{Duration: MotionNormal, NonMotion: true})
	grow := p.root.AnimateTo(growKey, 1, ui.Animation{Duration: MotionFast})
	s := 0.6 + 0.4*grow
	ui.Icon(c, icons.Check()).Size(IconSizeSm, IconSizeSm).TextColor(t.Accent).
		Opacity(fade).Scale(s, s)
}

// modelChip draws one capability as a muted pill. Long capabilities get
// one line and a full-value tip, as the model names do.
func modelChip(c *ui.Context, t *ui.Theme, s string) {
	ui.Row(c).Padding(t.Space(0.5), t.Space(1)).Background(t.SurfaceHover).
		Radius(Radius(t, RadiusSm)).Children(func() {
		ValueText(c, s).FontSize(TextSize(t, TextXs)).TextColor(t.TextMuted)
	})
}

// matches narrows the options by what was typed. A filter set with Filter
// replaces the default case-insensitive match on the model's name.
func (p *ModelPicker) matches(o ModelOption, query string) bool {
	if p.filterRef != nil && *p.filterRef != nil {
		return (*p.filterRef)(o, query)
	}
	return strings.Contains(strings.ToLower(o.Text()), strings.ToLower(query))
}

// Variant applies the look of v and returns the picker, for chaining.
func (p *ModelPicker) Variant(v Variant) *ModelPicker {
	p.variant = v
	p.apply()
	return p
}

// Primary is Variant(Primary).
func (p *ModelPicker) Primary() *ModelPicker { return p.Variant(Primary) }

// Secondary is Variant(Secondary), a muted fill.
func (p *ModelPicker) Secondary() *ModelPicker { return p.Variant(Secondary) }

// Default is Variant(Default).
func (p *ModelPicker) Default() *ModelPicker { return p.Variant(Default) }

// Native is Variant(Native), the old name of Default.
func (p *ModelPicker) Native() *ModelPicker { return p.Variant(Native) }

// Outline is Variant(Outline).
func (p *ModelPicker) Outline() *ModelPicker { return p.Variant(Outline) }

// Ghost is Variant(Ghost).
func (p *ModelPicker) Ghost() *ModelPicker { return p.Variant(Ghost) }

// Destructive is Variant(Destructive).
func (p *ModelPicker) Destructive() *ModelPicker { return p.Variant(Destructive) }

// Link is Variant(Link).
func (p *ModelPicker) Link() *ModelPicker { return p.Variant(Link) }

// Success is Variant(Success).
func (p *ModelPicker) Success() *ModelPicker { return p.Variant(Success) }

// Info is Variant(Info).
func (p *ModelPicker) Info() *ModelPicker { return p.Variant(Info) }

// Warning is Variant(Warning).
func (p *ModelPicker) Warning() *ModelPicker { return p.Variant(Warning) }

// Size applies the sizing of s and returns the picker, for chaining.
func (p *ModelPicker) Size(s Size) *ModelPicker {
	p.size = s
	p.apply()
	return p
}

// Xs sizes the picker down to the smallest shared size.
func (p *ModelPicker) Xs() *ModelPicker { return p.Size(SizeXs) }

// Sm sizes the picker down.
func (p *ModelPicker) Sm() *ModelPicker { return p.Size(SizeSm) }

// Md gives the built-in sizing.
func (p *ModelPicker) Md() *ModelPicker { return p.Size(SizeMd) }

// Lg sizes the picker up.
func (p *ModelPicker) Lg() *ModelPicker { return p.Size(SizeLg) }

// Shape sets the shape of the trigger and returns the picker, for chaining.
func (p *ModelPicker) Shape(s Shape) *ModelPicker {
	p.shape = s
	p.apply()
	return p
}

// Width pins the trigger frame to w DIPs and returns the picker, for
// chaining. Zero fills the parent.
func (p *ModelPicker) Width(w float32) *ModelPicker {
	p.width = w
	p.apply()
	return p
}

// Placeholder shows s in the empty field and returns the picker, for
// chaining.
func (p *ModelPicker) Placeholder(s string) *ModelPicker {
	p.Element = p.Element.Placeholder(s)
	return p
}

// Label names the field for assistive technology and returns the picker.
func (p *ModelPicker) Label(s string) *ModelPicker {
	p.Element = p.Element.Label(s)
	return p
}

// OnChanged calls fn with the ID of a model chosen in this frame.
func (p *ModelPicker) OnChanged(fn func(id string)) *ModelPicker {
	if fn != nil {
		if v, ok := p.parts.Chosen(); ok {
			fn(v)
		}
	}
	return p
}

// Chosen returns the ID of the last chosen model, readable in any frame.
func (p *ModelPicker) Chosen() string {
	if p.chosen != nil {
		return *p.chosen
	}
	return ""
}

// Selected returns the last chosen option, or nil when none was chosen.
func (p *ModelPicker) Selected() *ModelOption {
	id := p.Chosen()
	if id == "" {
		return nil
	}
	for i := range p.options {
		if p.options[i].ID == id {
			return &p.options[i]
		}
	}
	return nil
}

// Changed reports whether a model was chosen in this frame.
func (p *ModelPicker) Changed() bool { return p.Element.Changed() }

// Open reports whether the popup shows.
func (p *ModelPicker) Open() bool { return p.parts.Open() }

// SetOpen opens or closes the popup, and returns the picker for chaining.
func (p *ModelPicker) SetOpen(on bool) *ModelPicker {
	p.parts.SetOpen(on)
	return p
}

// Disabled takes the picker out of use and returns it, for chaining.
func (p *ModelPicker) Disabled(on bool) *ModelPicker {
	p.Element = p.Element.Disabled(on)
	return p
}

// Invalid marks the picker as not holding a good value and returns it.
func (p *ModelPicker) Invalid(on bool) *ModelPicker {
	p.invalid = on
	p.Element = p.Element.Invalid(on)
	p.apply()
	return p
}

// EmptyText sets what the popup shows when nothing matches and returns the
// picker, for chaining. A long hint gets an ellipsis and a full-value tip.
func (p *ModelPicker) EmptyText(s string) *ModelPicker {
	if p.emptyRef != nil {
		*p.emptyRef = s
	}
	return p
}

// Filter sets the matcher used to narrow the models by what was typed, and
// returns the picker, for chaining. The default matches the name
// case-insensitively.
func (p *ModelPicker) Filter(fn func(o ModelOption, query string) bool) *ModelPicker {
	if p.filterRef != nil {
		*p.filterRef = fn
	}
	return p
}

// Control returns the element a field describes: the trigger input.
func (p *ModelPicker) Control() ui.Element { return p.Element }

// apply paints the trigger frame's variant and size on this frame's theme.
// The input stays the control a Field describes; the frame owns the border
// and the padding, as in forms.ComboBox.
func (p *ModelPicker) apply() {
	t := p.c.Theme()
	l := formspkg.FrameLookOf(p.variant, t)
	if !l.Native {
		v, h := formspkg.FramePadding(t, p.size)
		border := l.Border
		if p.invalid {
			border = t.Danger
		}
		p.root = p.root.Background(l.Bg).Border(l.Width, border).Radius(Radius(t, RadiusMd)).Padding(v, h)
		p.Element = p.Element.Background(ui.Transparent).Border(0, ui.Transparent).Padding(0)
	}
	switch p.shape {
	case ShapeRound, ShapeCircle:
		p.root = p.root.Radius(1000)
	default:
		p.root = p.root.Radius(Radius(t, RadiusMd))
	}
	if p.width > 0 {
		p.root = p.root.Width(p.width)
	} else {
		p.root = p.root.FillWidth().MinWidth(t.Space(30))
	}
	p.Element = p.Element.FontSize(formspkg.FrameFontSize(t, p.size))
	// Once chosen, the model name is a value: keep the visible label but
	// stop the field from editing the app's query.
	p.Element = p.Element.ReadOnly(p.Chosen() != "" && !p.editableAfterChoice)
}

// EditableAfterChoice keeps the trigger writable after a model is chosen.
// The default is read-only: the chosen name is a value, not a query the app
// might accidentally edit. Clearing the app's text and chosen state makes
// the field writable again either way.
func (p *ModelPicker) EditableAfterChoice(on bool) *ModelPicker {
	p.editableAfterChoice = on
	p.apply()
	return p
}
