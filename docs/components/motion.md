# 动效规格书

跨组件的共用约定，不是一个组件。

## API 契约

```go
// StateTransition 是预设共用的过渡：状态变化时颜色淡入，其余立即到位。
func StateTransition() ui.ElementTransition

// OverlayEnter 在浮层首次出现时淡入；Reduce Motion 下直接到位。
func OverlayEnter(c *ui.Context, panel ui.Element, key any)

// ValueText 把值收成单行（溢出显示省略号），并挂完整值的 tooltip。
func ValueText(c *ui.Context, s string, opts ...ValueTextOptions) ui.Element
```

前两者在根包 `myui`，组件包直接用点导入调用。

## 状态与限制

| 状态 | 表现 |
| --- | --- |
| hover / press | 颜色按 `StateTransition()` 在 `MotionFast` 内淡变；图标按钮的 X 另外旋转 90° 并在按下时轻微缩放 |
| 选中 / 展开 | check 标记淡入+缩放；箭头用 `Rotate(AnimateTo(...))` 平滑转向（Select、ComboBox、Highlighter、拖拽面板等） |
| 浮层打开 | `OverlayEnter` 在 `MotionNormal` 内淡入；Tooltip、Popover、Modal、AlertDialog、Drawer、HoverCard、Toast 一致 |
| Reduce Motion | `AnimateTo` 的位置/旋转自动瞬间到位；只有透明度与颜色用 `NonMotion: true` 保留淡变。`Loop` 与 `Painter.AnimationFrame` 不读该偏好，由组件自行门控 |

- 组件不带计时器或 goroutine；"复制成功"这类短暂反馈是 `AnimateTo` + `Jump` 的框架动画时长，不是 `time.After`。
- 不使用 `ui.AnimatePose`：它会让被摆姿势的元素保持不可见（见架构文档的限制记录）。
- 一部分框架内部细节没有公开句柄：Accordion/Collapsible 自身的箭头、Toast 堆叠位移、Tooltip 的打开延迟，均按限制记录，不在此层硬做。
- 文档与代码注释里曾写"`Loop` 遵循减少动态效果"，这在 mygo v0.10.0 不成立，已按上表修正。
