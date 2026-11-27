# Command Palette 规格书

命令面板：一个居中对话框，输入即过滤命令，回车/点击执行。

## API 契约

```go
type Command struct {
    Label string
    Icon *ui.SVG
    Shortcut string
    OnSelect func()
}
type CommandPaletteOptions struct {
    ShowClose *bool // nil=显示右上角关闭图标
}
func NewCommandPalette(c *ui.Context, open *bool, query *string, commands []Command, opts ...CommandPaletteOptions) ui.Element
```

| 属性（方法/字段） | 类型 | 作用 |
|---|---|---|
| `Command.Label` | `string` | 命令名，兼过滤依据 |
| `Command.Icon` | `*ui.SVG` | 行首图标，可空 |
| `Command.Shortcut` | `string` | 行尾快捷键文案 |
| `Command.OnSelect` | `func()` | 选中回调；随后关闭并清空查询 |
| `ShowClose` | `*bool` | 关掉右上角关闭图标；nil 为开 |
| `NewCommandPalette(c, open, query, commands, opts...)` | 函数 | 构造；`open`、`query` 由 app 持有 |

用法：

```go
hide := false
overlaypkg.NewCommandPalette(c, &app.cmdOpen, &app.cmdQuery, commands,
    overlaypkg.CommandPaletteOptions{ShowClose: &hide})
```

## 状态与限制

**状态**

- 命令标签用根包 `ValueText`：单行省略，悬停或聚焦时用 tooltip 显示完整标签。
- 右上角关闭图标悬停/聚焦时旋转 90°、颜色渐变；按下只关闭面板，不清空查询。`ShowClose` 为 nil 时显示。

**限制**

- 快捷键文案是普通说明文字，不参与过滤，也不做多行省略。
- 选中命令会清空查询；关闭图标与 Escape 只关闭面板，查询保留。
