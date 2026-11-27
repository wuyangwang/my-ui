# InputNumber 规格书

数字输入：带步进上下按钮、范围与步长的输入控件。

## API 契约

```go
func NewInputNumber(c *ui.Context, value *float64, lo, hi, step float64) *InputNumber
func (n *InputNumber) Variant(v Variant) *InputNumber
func (n *InputNumber) Size(sz Size) *InputNumber
func (n *InputNumber) Width(w float32) *InputNumber
```

## 状态与限制

| 状态 | 表现 |
|---|---|
| 悬停（hover） | 非 Native 变体的外框取 `SurfaceHover` 与主题派生边框色，经 `StateTransition` 淡入 |
| 聚焦（focus） | 焦点环取 `t.Focus`（空则 `t.Accent`），光标取 `t.Accent`、选区取 `t.Selection` |

**限制**

- 数值文本与步进按钮由 mygo `ui.NumberInput` 原生绘制，本库只给外框上色；数值不走 `ValueText`，没有单行省略号与完整值 tooltip。
