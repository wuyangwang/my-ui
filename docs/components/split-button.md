# SplitButton 规格书

包 mygo/ui 的同名控件，补 my-ui 的主题外观。

## API 契约

```go
func NewSplitButton(c *ui.Context, label string, onClick func(), items []MenuItem) *SplitButton
func NewPrimarySplitButton(c *ui.Context, label string, onClick func(), items []MenuItem) *SplitButton
```

下拉行类型 `MenuItem` 见 [dropdown-menu.md](dropdown-menu.md)。

## 状态与限制

**状态**

- 下拉行与下拉菜单共用构建：行标题用 `ValueText` 单行省略并带完整文本 tooltip，高亮色经 `StateTransition` 渐变。

**限制**

- 菜单不是面板式对话框，没有右上角关闭图标；由框架负责关闭与键盘导航。
