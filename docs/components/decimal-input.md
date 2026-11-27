# DecimalInput 规格书

包 mygo/ui 的同名控件，补 my-ui 的主题外观。

## 状态与限制

| 状态 | 表现 |
|---|---|
| 悬停（hover） | 非 Native 变体的外框取 `SurfaceHover` 与主题派生边框色，经 `StateTransition` 淡入 |
| 聚焦（focus） | 焦点环取 `t.Focus`（空则 `t.Accent`），光标取 `t.Accent`、选区取 `t.Selection` |

**限制**

- 小数文本与步进按钮由 mygo `ui.DecimalInput` 原生绘制，本库只给外框上色；文本不走 `ValueText`，没有单行省略号与完整值 tooltip。
