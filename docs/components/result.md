# Result 规格书

结果页：一次操作（提交、支付、删除）完成后的状态页。

## API 契约

```go
type ResultStatus uint8
const (ResultSuccess ResultStatus = iota; ResultWarning; ResultInfo; ResultError)
type ResultOptions struct {
    Status ResultStatus
    Title, Description string
    Action func()
}
func NewResult(c *ui.Context, o ResultOptions) ui.Element
```

## 状态与限制

- **状态**：`Title` 是值文本（`myui.ValueText`），超宽时单行省略并附完整标题 tooltip；`Description` 是多行正文，不做截断；状态图标与色盘取当帧主题。
- **限制**：下一步操作完全由 `Action` 回调提供，组件不内置按钮。
