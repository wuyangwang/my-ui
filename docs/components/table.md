# Table 规格书

表格：列头 + 行单元，带排序与选择状态（由 mygo `ListState` 提供）。

## API 契约

| 方法 | 作用 |
|---|---|
| `NewTable(c *ui.Context, state *ui.ListState, columns []ui.TableColumn, n int, cell func(row, col int)) *Table` | 创建 n 行表格；`cell` 每帧填一个单元，排序/选择/列宽由 mygo 的 `ListState` 持有 |
| `Variant(v Variant) *Table` | 共享变体的外框与底色 |
| `Size(sz Size) *Table` | 字号档：`SizeXs/Sm/Lg`（默认 `TextSm` 档） |
| `Width(w float32) *Table` | 宽度（DIP）；0 时占满父宽 |

## 状态与限制

- **状态**：外框与字号取当帧主题，`Transition(StateTransition())` 使主题变化淡入。
- **限制**：mygo 的 `Table` 只向 `cell(row, col)` 传入行列下标，没有像 `ListRow` 那样暴露 `Hovered()` 的行句柄；因此不在这里另加逐行悬停底色，框架的悬停/选中外观原样保留。
