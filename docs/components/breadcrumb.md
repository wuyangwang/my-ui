# Breadcrumb 规格书

面包屑：显示当前页面在层级中的位置，可点回上级。可点的上级节点用 `myui.ValueText`：文字过长时单行省略，悬停或聚焦显示完整面包屑名；末级（当前页标题）用普通粗体文本。

## API 契约

```go
func NewBreadcrumb(c *ui.Context, items []string, chosen *int) *Breadcrumb
func (b *Breadcrumb) Size(sz Size) *Breadcrumb
```

## 状态与限制

- **状态**：上级节点是可点的幽灵按钮，带 shared `Variant`/`Size` 外观；当前节点是加粗的普通文本，不响应点击。
- **值文本**：可点节点的文字经 `ValueText` 处理——溢出省略号加完整值 tooltip；末级标题不做此处理（它本身就是页面标题）。
- `chosen == nil` 时整条路径只读，点击不写回任何指针。
