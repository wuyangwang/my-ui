package main

import (
	"github.com/egoist/mygo/ui"
	myui "github.com/wuyangwang/my-ui"
	ctrlpkg "github.com/wuyangwang/my-ui/controls"
)

// swatches is one palette switch entry: the id, its short label and the
// text the hover tooltip reads out.
var swatches = []struct {
	id     myui.PaletteID
	button string
	hint   string
}{
	{myui.PaletteNone, "系统", "跟随桌面的强调色"},
	{myui.PaletteBlue, "蓝", "蓝色强调色，配配套的前景与浅色面"},
	{myui.PaletteViolet, "紫", "紫色强调色，配配套的前景与浅色面"},
	{myui.PaletteRose, "玫红", "玫红强调色，配配套的前景与浅色面"},
	{myui.PaletteOrange, "橙", "橙色强调色，配配套的前景与浅色面"},
	{myui.PaletteEmerald, "翠绿", "翠绿强调色，配配套的前景与浅色面"},
	{myui.PaletteTeal, "青", "青色强调色，配配套的前景与浅色面"},
	{myui.PaletteSky, "天蓝", "天蓝强调色，配配套的前景与浅色面"},
	{myui.PalettePink, "粉", "粉色强调色，配配套的前景与浅色面"},
}

// themePage is the theming page: appearance, palette, and both
// appearances side by side as subtree previews.
func (s *showcase) themePage(c *ui.Context, t *ui.Theme) {
	s.sectionNote(c, t, "外观与色板", "切换下一帧生效，整窗换装；悬停可读完整说明", func() {
		s.card(c, t, func() {
			s.cardHead(c, t, "明暗", "跟随系统，或强制一边")
			ui.Row(c).Gap(t.Space(2)).Children(func() {
				choices := []struct {
					value  myui.Appearance
					button string
					hint   string
				}{
					{myui.AppearanceSystem, "跟随系统", "跟随桌面外观，系统切换时整窗换装"},
					{myui.AppearanceLight, "浅色", "强制使用浅色外观"},
					{myui.AppearanceDark, "深色", "强制使用深色外观"},
				}
				for _, ch := range choices {
					active := s.appearance == ch.value
					b := pickVariant(ctrlpkg.NewButton(c.Key("appearance "+ch.button), ch.button), active)
					b.Element = b.Element.Tooltip(ch.hint)
					if b.Clicked() {
						s.setAppearance(ch.value)
					}
				}
			})
		})

		s.card(c, t, func() {
			s.cardHead(c, t, "色板", "系统 · 8 个预设的强调色三元")
			ui.Row(c).Gap(t.Space(2)).Children(func() {
				for _, p := range swatches {
					active := s.palette == p.id
					b := pickVariant(ctrlpkg.NewButton(c.Key("palette "+p.button), p.button), active)
					b.Element = b.Element.Tooltip(p.hint)
					if b.Clicked() {
						s.palette = p.id
					}
				}
			})
		})
	})

	s.sectionNote(c, t, "子树预览", "ui.Themed 里的另一外观，卡片独立换装", func() {
		ui.Row(c).Gap(t.Space(3)).AlignItems(ui.Start).Children(func() {
			pane(c, t, s.palette, myui.AppearanceLight, "浅色子树")
			pane(c, t, s.palette, myui.AppearanceDark, "深色子树")
		})
	})
}
