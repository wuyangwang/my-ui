# AutoComplete 规格书

自动补全：输入框 + 随输入过滤的建议列表。

## API 契约

```go
func NewAutoComplete(c *ui.Context, value *string, suggestions []string) *AutoComplete
func (a *AutoComplete) Variant(v Variant) *AutoComplete
func (a *AutoComplete) Size(sz Size) *AutoComplete
func (a *AutoComplete) Width(w float32) *AutoComplete
```

## 状态与限制

| 状态 | 表现 |
|---|---|
| 悬停（hover） | 非 Native 变体的外框取 `SurfaceHover` 与主题派生边框色，经 `StateTransition` 淡入 |
| 聚焦（focus） | 焦点环取 `t.Focus`（空则 `t.Accent`），光标取 `t.Accent`、选区取 `t.Selection` |

**限制**

- 输入文本与建议项由 mygo `ui.Autocomplete` 原生绘制，本库只给外框上色；不能给它们套 `ValueText`，因此没有单行省略号与完整值 tooltip。
