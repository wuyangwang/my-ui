# Menubar 规格书

应用内菜单栏：横排多个下拉菜单，每个共用 DropdownMenu 的外观。

## API 契约

```go
type MenubarMenu struct {
    Label string
    Open *bool
    Items []MenuItem
}
func NewMenubar(c *ui.Context, menus []MenubarMenu, key ...string) *Menubar
```

| 属性（方法/字段） | 作用 |
|---|---|
| `MenubarMenu.Label` | 触发项标题，用 `ValueText` 单行省略并带完整文本 tooltip |
| `MenubarMenu.Open` | 该菜单的 app 开关；nil 时用组件自己的稳定状态 |
| `MenubarMenu.Items` | 下拉行，见 [dropdown-menu.md](dropdown-menu.md) |
| `key` | 多个 Menubar 共用父级时区分身份 |

## 状态与限制

**状态**

- 触发项标题是值文本：单行省略，悬停或聚焦时用 tooltip 显示完整标题。
- 下拉行与下拉菜单共用构建：高亮色经 `StateTransition` 渐变，行标题也用 `ValueText`。

**限制**

- 菜单栏不是面板式对话框，没有右上角关闭图标；由框架负责点击外部关闭与键盘导航。
