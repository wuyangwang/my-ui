# SortableList 规格书

可排序列表：列表项带拖拽手柄，拖动即改变顺序。

## API 契约

```go
func NewSortableList(c *ui.Context, state *ui.ListState, n int, item func(i int)) *SortableList
```

## 状态与限制

- **状态**：`ui.ListRow.Selected()` 优先：选中行用 `Accent.Alpha(0.14)`（悬停加深到 `0.22`），未选中行悬停才铺 `t.SurfaceHover`；底色经 `StateTransition` 过渡，拖拽手柄的墨色从 `t.TextMuted` 经 `AnimateColor` 渐变到 `t.Accent`。
- **限制**：手柄只是视觉提示，拖动与排序仍由 mygo 的 `ListState.Reorder` 处理；读取 `Hovered()` 会让该行在指针进出时重建。
