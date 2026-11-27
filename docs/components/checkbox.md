# Checkbox 规格书

> 位置：组件在 [`controls/`](../../controls) 子包；主题/tokens 仍在根包 `myui`。

## API 契约

```go
func NewCheckbox(c *ui.Context, checked *bool, label string) *Checkbox
func (cb *Checkbox) Size(s Size) *Checkbox
func (cb *Checkbox) Xs() *Checkbox
func (cb *Checkbox) Sm() *Checkbox
func (cb *Checkbox) Md() *Checkbox
func (cb *Checkbox) Lg() *Checkbox
func (cb *Checkbox) OnChanged(fn func(checked bool)) *Checkbox
func (cb *Checkbox) Disabled(disabled bool) *Checkbox
func (cb *Checkbox) Invalid(on bool) *Checkbox
func (cb *Checkbox) Control() ui.Element
func NewCheckboxState(c *ui.Context, state *ui.CheckState, label string) *CheckboxState
func (cs *CheckboxState) Size(s Size) *CheckboxState
func (cs *CheckboxState) OnChanged(fn func(state ui.CheckState)) *CheckboxState
```

选中标记（勾或半选的短横）常驻构建，用 `AnimateTo("check", …)` 在 `MotionFast` 内淡入并从 60% 放大到原尺寸；未选中时淡出。Reduce Motion 下直接显示或隐藏。

## 状态与限制

**限制**

- 勾/短横用稳定的元素承载动画，未选中时仍占一个不可见的字形位；布局尺寸不受淡入缩放影响。
- 「全选」组没有包装（框架有 `ui.CheckboxGroup`，直接用即可）。
- 没有 `Required` 等校验钩子（用 `Field` 的校验层）。
