# PasswordInput 规格书

> 位置：组件在 [`forms/`](../../forms) 子包；主题/tokens 仍在根包 `myui`。

## API 契约

```go
// NewPasswordInput creates a password field editing *value with the
// native preset.
func NewPasswordInput(c *ui.Context, value *string) *PasswordInput

// EyeIcons sets the icons of the button: the one it shows while the
// text shows, and the one it shows while the text is hidden.
func (p *PasswordInput) EyeIcons(shown, hidden *ui.SVG) *PasswordInput

// EyeColor sets the color of the button's icon.
func (p *PasswordInput) EyeColor(c ui.Color) *PasswordInput
```

继承自字段基座：`Variant`/`Size`/`Shape`/`Width`/`Placeholder`/`Label`/`Clearable`/`OnChanged`/`OnBlurred`/`OnCleared`/`Control` 等。

用法：

```go
h := bindpkg.Bind(c)
h.PasswordInput(&app.password).Outline().Label("密码").Placeholder("输入密码")
```

## 状态与限制

| 状态 | 表现 |
|---|---|
| 悬停（hover） | 外框取 `SurfaceHover` 与主题派生边框色；显隐按钮的字形悬停转 `Text` |
| 聚焦（focus） | 焦点环取 `t.Focus`（空则 `t.Accent`），光标取 `t.Accent`、选区取 `t.Selection` |
| 禁用 | 文本与外框光标为 `CursorNotAllowed`，不显示悬停变色 |
| 清除按钮 | X 字形悬停时旋转 90° 并变深 |

**限制**

- 密码文本由 mygo 原生编辑器绘制，不走 `ValueText`，没有单行省略号与完整值 tooltip；显隐切换保留值与编辑状态。
