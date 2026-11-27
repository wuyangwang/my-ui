# Calendar 规格书

my-ui 在我的 mygo/ui 底座上包了一层 shadcn 风格外观。

## API 契约

见 Go doc（`NewCalendar` 及其 fluent 方法）。

## 状态与限制

| 状态 | 表现 |
|---|---|
| 默认 | 卡片取 `Background` 表面与 `Border` 边框，XL 圆角 |
| 悬停（hover） | 卡片取 `SurfaceHover` 与主题派生边框色，经 `StateTransition` 淡入 |
| 按下（pressed） | 卡片取 `SurfacePressed` |

**限制**

- 日历格、今天标记与选择逻辑是 mygo `ui.Calendar` 的；本库只给外层卡片上色，不重绘格子，格子文字也不走 `ValueText`。
