# EmptyState 规格书

空状态：列表或页面没有内容时的说明与引导。

## API 契约

```go
type EmptyStateOptions struct {
    Icon *ui.SVG
    Title, Description string
    Action func()
}
func NewEmptyState(c *ui.Context, o EmptyStateOptions) ui.Element
```

## 状态与限制

- **状态**：`Title` 是值文本（`myui.ValueText`），宽度不足时单行省略并带完整标题 tooltip；`Description` 保持多行正文，不截断；`Icon` 用主题强调色画的共享大号尺寸。
- **限制**：操作区完全由 `Action` 回调提供，组件不内置按钮。
