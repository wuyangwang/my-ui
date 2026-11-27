# ColorPicker 规格书

my-ui 在我的 mygo/ui 底座上包了一层 shadcn 风格外观。

## API 契约

见 Go doc（`NewColorPicker` 及其 fluent 方法）。

## 状态与限制

- 焦点环保留框架实现，颜色取当帧 `t.Focus`（为空回退 `t.Accent`），偏移取 `t.FocusRingOffset`。
