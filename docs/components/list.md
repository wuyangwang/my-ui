# List 规格书

把 mygo 的虚拟列表放进一张带圆角、描边和底色的容器里；滚动、选择、键盘与无障碍仍归 mygo。

## API 契约

```go
func NewList(c *ui.Context, state *ui.ListState, n int, row func(i int)) ui.Element
```

| 属性 | 类型 | 作用 |
|---|---|---|
| `c` | `*ui.Context` | 构建上下文；颜色每帧从 `c.Theme()` 取 |
| `state` | `*ui.ListState` | 列表状态指针，原样交给 `ui.List`；可为 nil |
| `n` | `int` | 行数，交给 `ui.List` |
| `row` | `func(i int)` | 画第 i 行；经 `ui.List.Rows` 包在带悬停底色的行容器里 |
| 返回值 | `ui.Element` | 带容器外观的滚动列表 |

## 状态与限制

- **状态**：`ui.ListRow.Selected()` 决定主色：选中行始终用主题强调色的淡底（`Accent.Alpha(0.14)`，悬停时加深到 `0.22`）；未选中行悬停才铺 `t.SurfaceHover`。所有底色经 `StateTransition()` 过渡，点击与键盘选择仍由 mygo 的行元素处理。
- **限制**：读取 `Hovered()` 会让该行在指针进出时重建（mygo `ListRow` 的约定），不是整表重建。容器本身仍按 `c.Theme()` 取色。
