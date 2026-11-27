# SearchBar 规格书

搜索框：放大镜图标 + 输入框 + 清除，用于筛选与搜索。

## API 契约

```go
func NewSearchBar(c *ui.Context, query *string) *SearchBar
func (s *SearchBar) Placeholder(v string) *SearchBar
func (s *SearchBar) Width(w float32) *SearchBar
```

## 状态与限制

| 状态 | 表现 |
|---|---|
| 悬停（hover） | 外框取 `SurfaceHover` 与主题派生边框色，经 `StateTransition` 淡入 |
| 聚焦（focus） | 焦点环取 `t.Focus`（空则 `t.Accent`），光标取 `t.Accent`、选区取 `t.Selection` |
| 禁用 | 文本与外框光标为 `CursorNotAllowed` |
| 清除按钮 | X 字形悬停时旋转 90° 并变深 |

**限制**

- 查询文本由 mygo 原生编辑器绘制，不走 `ValueText`，没有单行省略号与完整值 tooltip。
