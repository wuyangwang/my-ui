# Upload 规格书

上传：一片可点击、可拖入文件的区域，回调把文件路径交给 app。

## API 契约

```go
type UploadOptions struct {
    Accept  func(path string) bool          // 过滤拖入与选中的路径，nil 全收
    OnFiles func(paths []string)            // 接收通过过滤的路径（两条路径共用）
    OnPick  func() (path string, ok bool)   // 可选；提供时渲染「打开」按钮，app 在此调用 mygo.OpenFile
}
func NewUpload(c *ui.Context, o UploadOptions) ui.Element
```

「打开」按钮文案取根 i18n 键 `open`（en/zh-Hans/zh-Hant 三语齐全）。`mygo.OpenFile` 只存在于 app 代码，不属于本库。

## 状态与限制

| 状态 | 表现 |
|---|---|
| 默认 | 投放区取 `Surface` 表面与 `Border` 边框 |
| 悬停（hover） | 投放区取 `SurfaceHover` 与主题派生边框色，经 `StateTransition` 淡入 |
| 按下（pressed） | 投放区取 `SurfacePressed` |
| 拖入（drag over） | 边框取 `Accent`、表面取 `Accent.Alpha(0.08)` |
| 成功接收文件 | 上传图标用 `AnimateColor("upload-ack", t.Success, …)` 短暂转为 `Success` 再淡回，动画走框架 |

**限制**

- 成功提示按帧计数保持两帧再由框架动画淡回，不用定时器；Reduce Motion 时颜色直达目标。
- 组件只把路径交给 app，绝不读写文件系统；接受与否全由 `Accept` 决定，拒绝的路径不触发成功提示。
