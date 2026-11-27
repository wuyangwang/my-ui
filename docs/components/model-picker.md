# ModelPicker 规格书

> 位置：组件在 [`ai/`](../../ai) 子包；主题/tokens 与文案表在根包 `myui`。
>

## API 契约

| API | 作用 |
|---|---|
| `type ModelOption struct` | 一个模型：ID、名称、分组、说明、图标、上下文窗/速度/价格徽标、禁用 |
| `func NewModelPicker(c *ui.Context, text *string, options []ModelOption) *ModelPicker` | 构建可搜索的模型下拉；`text` 由 app 持有 |
| `func (p *ModelPicker) Chosen() string` | 上次选中的模型 ID，任意帧可读 |
| `func (p *ModelPicker) Selected() *ModelOption` | 上次选中的模型，未选中返回 nil |
| `func (p *ModelPicker) OnChanged(fn func(id string)) *ModelPicker` | 本帧选中新模型时回调 |
| `func (p *ModelPicker) Changed() bool` | 本帧是否选中了新模型 |
| `func (p *ModelPicker) EditableAfterChoice(on bool) *ModelPicker` | 选中后是否仍可编辑；默认不可编辑 |
| `func (p *ModelPicker) Filter(fn func(ModelOption, string) bool) *ModelPicker` | 自定义过滤 |
| `func (p *ModelPicker) Variant/Size/Shape/Width/Placeholder/Label/Disabled/Invalid/EmptyText/Open/SetOpen/Control` | 与 `forms.ComboBox` 一致的外观与状态方法 |
| 选项名称 / 分组 / 能力徽标 / 空提示（显示约定） | 用根包 `ValueText`：单行省略，悬停或聚焦时 tooltip 显示完整文本；`Description` 是多行正文，不截断 |
| 触发器（显示约定） | 输入框右侧常驻 ChevronDown，随弹出层开合旋转；输入框元素跨帧保持不变，光标与输入法状态不丢 |

用法：

```go
var query string
p := ai.NewModelPicker(c, &query, []ai.ModelOption{
    {ID: "gpt-5", Name: "GPT-5", Group: "OpenAI", Context: "256K", Speed: "快", Price: "$$"},
    {ID: "claude", Name: "Claude", Group: "Anthropic", Context: "200K", Speed: "中", Price: "$$"},
}).Outline()
if p.Changed() { app.model = p.Chosen() }
```

## 状态与限制

### 状态

- 默认：触发器显示 app 持有的查询串；弹出层列出匹配的模型，说明文字按多行排版。
- 悬停 / 聚焦：名称、分组、徽标和空提示的完整文本以 tooltip 出现，延迟跟随主题的 `TooltipDelay`；省略只发生在这类值文本上。
- 开合：箭头随弹出层旋转；选中项的勾选图标淡入并轻微放大。两者都走 mygo 动画；减少动态效果时缩放直接到位，淡入属于非位移动画仍会渐显。
- 深色主题：颜色、图标墨色与 tooltip 都从当帧 `c.Theme()` 取，无需重建组件。
- 选中后：触发器变只读，仍显示完整模型名；清除状态或 `EditableAfterChoice(true)` 才恢复输入。选项行有垂直间距，悬停/键盘高亮时以当帧 `SurfaceHover` 淡入。

### 已知限制

- 思维强度不塞进同一个弹出层：它是另一个独立状态，由 `Reasoning` 负责，两个组件并排即可组成 shadcn 的双菜单。
- 价格/上下文窗只作展示字符串，不做排序或过滤逻辑；app 可自己排好 `options`。
- 没有清除按钮：查询串由 app 持有，清空由 app 写回 `text`；因此也没有可旋转的关闭 X。
- 箭头不是独立的点击目标：点击输入框即可开合弹出层，这样不会重建输入框、打断光标与输入法状态。
