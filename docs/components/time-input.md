# TimeInput 规格书

my-ui 在我的 mygo/ui 底座上包了一层 shadcn 风格外观。

## API 契约

见 Go doc（`NewTimeInput` 及其 fluent 方法）。

## 状态与限制

| 状态 | 表现 |
|---|---|
| 悬停（hover） | 非 Native 变体的外框取 `SurfaceHover` 与主题派生边框色，经 `StateTransition` 淡入 |
| 聚焦（focus） | 焦点环取 `t.Focus`（空则 `t.Accent`），光标取 `t.Accent`、选区取 `t.Selection` |

**限制**

- 时间文本由 mygo `ui.TimeInput` 原生绘制，本库只给外框上色；它不走 `ValueText`，没有单行省略号与完整值 tooltip。
