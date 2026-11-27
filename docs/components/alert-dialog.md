# AlertDialog 规格书

> 位置：组件在 [`overlays/`](../../overlays) 子包；主题/tokens 仍在根包 `myui`。

## API 契约

```go
type DialogAction struct {
    Label   string   // 按钮文案
    Kind    Variant  // 按钮预设；零值=旧默认（末尾 Destructive）
    OnClick func()   // 按钮回调，在主线程、点击当帧
}
type AlertDialogOptions struct {
    Open      *bool          // app 持有
    Title     string         // 标题兼面板无障碍名
    Message   string         // 弱化说明兼无障碍描述
    Actions   []DialogAction // 类型化动作
    OnDismiss func()         // Escape/关闭按钮/遮罩关闭；跨帧保留
    ShowClose *bool          // nil=显示右上角关闭图标
}
func NewAlertDialog(c *ui.Context, o AlertDialogOptions) *AlertDialog
```

| 属性（方法/字段） | 类型 | 作用 |
|---|---|---|
| `Open` | `*bool` | app 的开关 |
| `Title` | `string` | 加粗标题，兼面板无障碍名 |
| `Message` | `string` | 弱化说明，兼面板无障碍描述 |
| `Actions` | `[]DialogAction` | 类型化按钮；`Label` 文案、`Kind` 预设、`OnClick` 回调 |
| `OnDismiss` | `func()` | Escape/关闭按钮/遮罩关闭；晚挂补发 |
| `ShowClose` | `*bool` | 关掉右上角关闭图标；nil 为开 |
| `Open() bool` | 方法 | 当前是否显示 |
| `Dismissed() bool` | 方法 | 本帧是否被关闭 |
| `OnDismiss(func()) *AlertDialog` | 方法 | 注册关闭回调；补发之前的关闭 |
| `ShowClose(bool) *AlertDialog` | 方法 | 显示/隐藏右上角关闭图标 |

用法：

```go
overlaypkg.NewAlertDialog(c, overlaypkg.AlertDialogOptions{
    Open:    &app.confirmOpen,
    Title:   "删除项目？",
    Message: "此操作不能撤销。",
    Actions: []overlaypkg.DialogAction{
        {Label: "取消", OnClick: func() { app.result = "cancelled" }},
        {Label: "删除", Kind: myui.Destructive, OnClick: app.delete},
    },
    OnDismiss: func() { app.result = "dismissed" },
})
```

## 状态与限制

**状态**

- 标题用根包 `ValueText`：单行省略，悬停或聚焦时用 tooltip 显示完整标题；`Message` 是正文，保持多行。
- 右上角关闭图标由共享面板部件绘制，悬停/聚焦时旋转 90°、颜色渐变；按下后会关闭警告并回调 `OnDismiss`。`ShowClose` 为 nil 时显示。
- 动作的破坏性预设与末尾自动聚焦保持不变：每个动作自带 `OnClick`，最后一个默认是 `Destructive`。

**限制**

- `ui.DialogBase` 点遮罩也会关闭，而 mygo 的 `ui.AlertDialog` 忽略遮罩点击；这是公开底座的行为。
- 遮罩点击按 `Dismissed` 处理并回调 `OnDismiss`。
