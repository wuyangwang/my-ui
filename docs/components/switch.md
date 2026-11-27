# Switch 规格书

> 位置：组件在 [`controls/`](../../controls) 子包；主题/tokens 仍在根包 `myui`。

## API 契约

```go
func NewSwitch(c *ui.Context, on *bool) *Switch
func (s *Switch) OnChanged(fn func(on bool)) *Switch
func (s *Switch) Label(label string) *Switch
func (s *Switch) Disabled(disabled bool) *Switch
func (s *Switch) Loading(on bool) *Switch
func (s *Switch) Invalid(on bool) *Switch
func (s *Switch) Control() ui.Element
```

## 状态与限制

**限制**

- 开关没有文字（shadcn 也没有），名字由 app 给。
- 旋钮位移走 `Animate`，桌面 Reduce Motion 下即时到位。
- `Loading` 的旋钮转圈读同一偏好：Reduce Motion 下停在初始角度；加载中开关禁用。
- 没有尺寸档（开关的大小固定，框架的也是）。
