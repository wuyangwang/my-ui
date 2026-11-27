# Carousel 规格书

轮播：一次显示一张内容，左右翻页 + 圆点指示。

## API 契约

```go
func NewCarousel(c *ui.Context, index *int, count int, build func(i int)) *Carousel
func (c *Carousel) Arrows(on bool) *Carousel
func (c *Carousel) Dots(on bool) *Carousel
```

## 状态与限制

- **状态**：箭头与圆点按钮取当帧主题；圆点无障碍名称是「第 N 张」，当前项用强调色填充。`index` 由 app 持有，越界会夹回范围。
- **值文本 / 限制**：幻灯片内容（含可能的标题或说明）完全由 `build(i)` 回调构建，库没有内置 caption 属性，也就没有库侧的值文本可转换；若应用要在幻灯片里放标题，请用 `myui.ValueText` 自行处理省略与 tooltip。
