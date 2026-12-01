# HistoryView

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

执行历史窗口：960×680，左栏 280 的记录列表 + 右侧详情。原生对应 `HistoryView`。

调用方提供：记录列表（时间、名称、成功/失败、输出）、当前选中记录、搜索与「仅失败」筛选状态、清空 / 重新执行 / 复制回调。

## 用法

- 左栏 `var(--material)` 底，选中项 `var(--selection)` 底、名称 `var(--selected-text)`；失败项在名称后加「失败」文字，圆点 `var(--failure)` 只是补充。
- 详情标题 `display-18`，状态行用 `success` / `failure` 文字加时间；右上角「重新执行」是带描边的按钮。
- 「执行内容」与「输出结果」使用同一形态：`var(--subtle)` 底、`var(--line)` 描边、`var(--radius-7)` 的等宽代码块；输出最高 260，内容高度自适应并滚动。
- 空结果与正常列表保持同样高度，空态说明写清“为什么空”和下一步动作。
- 底栏写记录数与保留策略：「最近 100 条 · 不含自动执行」。

## 不要

- 不要给失败行整行填红底；颜色只落在圆点、状态文字与「失败」标签上。
- 不要展示耗时、退出码或运行中记录——模型里没有这些字段。
- 不要把列表做成表格或加列头。

Preview: `components/HistoryView/preview.html`.
