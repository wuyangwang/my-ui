# Outline 规格书

泛型封装 mygo 的 `ui.Outline[K]`，套 shadcn 的树行外观；开合、键盘与无障碍由 mygo 管。

## API 契约

```go
func NewOutline[K comparable](
    c *ui.Context,
    state *ui.OutlineState[K],
    children func(K) []K,
    title func(K) string,
) ui.Element
```

| 属性 | 类型 | 作用 |
|---|---|---|
| `K` | `comparable` | 节点键类型；与 `ui.OutlineState[K]` 一致 |
| `state` | `*ui.OutlineState[K]` | 树状态指针：`List.Selected` / `Open` / `Indent` / `Generation` 由 app 持有 |
| `children` | `func(K) []K` | 给定节点返回其子节点；`K` 零值的返回值作为根节点；nil 表示叶子 |
| `title` | `func(K) string` | 行的文字；返回空串时显示节点的 `fmt.Sprint` |
| 返回值 | `ui.Element` | 带容器外观的树视图 |

## 状态与限制

- **状态**：行标签走 `myui.ValueText`——超出宽度时单行省略，悬停或聚焦时 tooltip 显示完整标题；供 `title` 回调返回的仍是原始字符串。
- **限制**：mygo 的 `OutlineRow` 只暴露 `Depth`/`Branch`/`Open`/`Arrow()`，没有 `Hovered()`，因此本封装无法给行加自己的悬停底色；框架自带的悬停与选中外观保持不变。
- 颜色与间距每帧从 `c.Theme()` 读取，变化通过 `StateTransition()` 淡入；无计时器与 goroutine。
