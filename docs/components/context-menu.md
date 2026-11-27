# ContextMenu 规格书

右键菜单：给目标元素附加一组操作。

## API 契约

```go
func NewContextMenu(c *ui.Context, open *bool, target ui.Element, items []MenuItem) ui.Element
```

`MenuItem` 的字段见 [dropdown-menu.md](dropdown-menu.md)：`Label`、`Icon`、`Disabled`、`Separator`、`OnClick`。

## 状态与限制

**状态**

- 与下拉菜单共用行构建：高亮色经 `StateTransition` 渐变，行标题用 `ValueText` 单行省略并带完整文本 tooltip。

**限制**

- 右键菜单不是面板式对话框，没有右上角关闭图标；由框架负责关闭与键盘导航。
