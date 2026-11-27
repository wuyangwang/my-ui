# FloatingSheet 规格书

> 位置：`layout/` 子包（`layout/floating_sheet.go`）。

## API 契约

| 符号 | 作用 |
|---|---|
| `FloatingSheetProps.Title` | 拖拽标题，用 `ValueText` 单行省略并带完整文本 tooltip |
| `FloatingSheetProps.ShowClose` | `*bool`；false 隐藏关闭图标，nil 沿用旧行为 |
| `FloatingSheetProps.SnapPoints` | 吸附高度，≤1 为容器比例 |
| `FloatingSheetProps.MinHeight / RestingHeight / MaxHeight` | 高度边界与初值 |
| `FloatingSheetProps.CloseThreshold` | 低于最低吸附点的多少倍时关闭 |
| `FloatingSheetProps.HeaderActions` | 标题右侧控件；nil 时按 `ShowClose` 决定是否画关闭图标 |
| `FloatingSheetProps.Inline / Embedded` | 占位/描边外观 |
| `FloatingSheetProps.NoDismiss` | 禁止下拉关闭 |
| `NewFloatingSheet(c, open, props, build)` | 构造；`build` 在面板自己的 `Children` 中调用 |
| `(*FloatingSheet).Open()` | 本帧是否显示 |

## 状态与限制

**状态**

- 标题过长时单行省略，悬停或聚焦时用 tooltip 显示完整标题。
- 拖拽标题悬停（未按住）时抬高一层 `t.SurfaceHover`，颜色经 `StateTransition` 渐变。
- 关闭图标在悬停/聚焦时旋转 90°、颜色渐变；`ShowClose` 显式设置时优先于 `HeaderActions` 的旧行为。

**限制**

- 吸附比例以 `c.Size()` 的窗口高度作容器高度。浮层放在更小的容器里时，比例是近似值。
- 快速甩动的惯性吸附未做：mygo 的 `DragEnded` 给出速度，但本组件只按当前高度取最近点。
- `ShowClose` 为 nil 时，只要提供了 `HeaderActions` 就不画库自带的关闭图标；这是原有行为。
