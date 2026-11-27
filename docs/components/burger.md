# Burger 规格书

> 位置：`layout/` 子包（`layout/burger.go`）。

## API 契约

| 符号 | 作用 |
|---|---|
| `BurgerItem.Key / Label / Icon / Divider` | 菜单行或分隔线；`Label` 用 `ValueText` 单行省略并带完整文本 tooltip |
| `BurgerProps.Items` | 行列表 |
| `BurgerProps.Selected` | 选中键的 app 指针 |
| `BurgerProps.OnSelect` | 选中回调 |
| `BurgerProps.Fullscreen` | 切换全屏菜单 |
| `BurgerProps.HeaderHeight` | 下拉面板的额外顶部间距 |
| `BurgerProps.Footer` | 菜单页脚 |
| `BurgerProps.ShowClose` | `*bool`；false 隐藏全屏面板的关闭图标，nil 为显示 |
| `NewBurger(c, open, props)` | 构造；`open` 为 app 的指针 |

## 状态与限制

**状态**

- 菜单行标题是值文本：单行省略，悬停或聚焦时用 tooltip 显示完整标签。
- 全屏面板的关闭图标在悬停/聚焦时旋转 90°、颜色渐变；`ShowClose` 为 nil 时显示。

**限制**

- 这是**桌面版菜单按钮**，不是移动端原生控件：mygo v0.10.0 的 `ui/mobile` 只有 TopBar/Drawer/Sheet/ActionSheet/ListRow 等，没有 burger。`Fullscreen` 用模态 `DialogBase`，不是从顶栏滑下的原生抽屉。
- 下拉面板由 `PopoverBase` 定位在按钮下方；默认上边距为 `t.Space(2)`，行紧挨按钮，`HeaderHeight` 可覆盖（需要避开更高的顶栏时）。不做真正的抽屉滑入动画。
- 下拉面板没有关闭图标（`ShowClose` 只作用于全屏面板）；点击外部或选中一行即可关闭。
