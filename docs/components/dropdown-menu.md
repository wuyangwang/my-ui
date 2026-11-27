# DropdownMenu 规格书

下拉菜单：点击触发项后在浮层里显示一组操作。

## API 契约

```go
type MenuItem struct {
    Label string
    Icon *ui.SVG
    Disabled, Separator bool
    OnClick func()
}
func NewDropdownMenu(c *ui.Context, open *bool, trigger func() ui.Element, items []MenuItem) ui.Element
```

| 属性（方法/字段） | 作用 |
|---|---|
| `MenuItem.Label` | 行标题，用 `ValueText` 单行省略并带完整文本 tooltip |
| `MenuItem.Icon` | 行首图标，可空 |
| `MenuItem.Disabled` | 禁用行，文字用弱化色 |
| `MenuItem.Separator` | 画分隔线代替可点击行 |
| `MenuItem.OnClick` | 选中回调；随后关闭菜单 |

## 状态与限制

**状态**

- 高亮行的强调色底色与文字经 `StateTransition` 渐变，不再瞬间切换。
- 行标题是值文本：单行省略，悬停或聚焦时用 tooltip 显示完整标签。

**限制**

- 菜单不是面板式对话框，没有右上角关闭图标；由框架负责点击外部关闭与键盘导航。
