# DatePicker 规格书

日期选择：输入框 + 日历弹层，日期指针由 app 持有。

## API 契约

```go
func NewDatePicker(c *ui.Context, date *time.Time) *DatePicker
func (d *DatePicker) Variant(v Variant) *DatePicker
func (d *DatePicker) Size(sz Size) *DatePicker
func (d *DatePicker) Width(w float32) *DatePicker
```

## 状态与限制

| 状态 | 表现 |
|---|---|
| 悬停（hover） | 非 Native 变体的外框取 `SurfaceHover` 与主题派生边框色，经 `StateTransition` 淡入 |
| 聚焦（focus） | 焦点环取 `t.Focus`（空则 `t.Accent`），光标取 `t.Accent`、选区取 `t.Selection` |

**限制**

- 日期文本与日历弹层由 mygo `ui.DateInput` 原生绘制，本库只给外框上色；日期文本不走 `ValueText`，没有单行省略号与完整值 tooltip。
