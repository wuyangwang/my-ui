# icons（二级包）规格书

## API 契约

```go
package icons

// Save returns the Lucide "save" icon.
func Save() *ui.SVG

// Close is an alias of X.
func Close() *ui.SVG
```

```go
package myui

// NewIcon creates an icon with the native preset.
func NewIcon(c *ui.Context, svg *ui.SVG) *Icon

func (i *Icon) Variant(v Variant) *Icon   // Primary/Destructive/Link 给语义色
func (i *Icon) Size(s Size) *Icon         // SizeSm/Md/Lg → 14/20/24 DIP
func (i *Icon) Sm() *Icon
func (i *Icon) Md() *Icon
func (i *Icon) Lg() *Icon
func (i *Icon) Label(s string) *Icon      // 无障碍名
func (i *Icon) Spin() *Icon               // 旋转（ui 的 Loop/Rotate；Reduce Motion 下静止）
```

用法：

```go
ctrlpkg.NewIcon(c, icons.Save()).Md().Label("保存")
```

## 状态与限制

- `Spin()` 查询 `c.Preferences().ReduceMotion`：桌面要求减少动态时图标停在初始角度，不再调用框架的 `Loop`（`Loop` 自身在 Reduce Motion 下仍会转）。
