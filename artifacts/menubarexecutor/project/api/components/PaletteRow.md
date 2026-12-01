# PaletteRow

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

命令面板的一行：高 36，左侧 `var(--space-20)` 让文字与搜索框对齐，右侧依次是自动执行结果和 `⌘1`–`⌘9` 直选键帽。原生见 `CommandPaletteView`。

调用方提供：命令名称、是否选中、自动执行状态与输出、序号（第 1–9 行才显示键帽）、执行与查看结果回调。

## 用法

- 选中：底色 `var(--selection)`，文字 `var(--selected-text)`，行内结果同为该色。
- 悬停：底色 `var(--subtle)`，文字不变；指针移入即改选中，键盘与鼠标共享同一个 `selected` 下标。
- 搜索命中的片段用 `mark`：未选中行 `var(--accent-text)`，选中行 `var(--selected-text)`；不做底色高亮。
- 自动执行结果：成功显示输出首行，失败显示「执行失败」加 `var(--failure)` 圆点，进行中显示 10px 旋转环加「正在执行…」，无输出显示「无输出」且不可点。有输出时悬停或聚焦出现右箭头，**不加下划线**，命令原文里的 `_` 原样保留。
- 长名称先截断、结果靠右收缩；结果行永远不与名称重叠。

## 不要

- 不要在行内放分组名、图标或按钮；一行只承载「名称 + 结果 + 直选键帽」。
- 不要用整行透明按钮包住结果按钮；结果是独立可聚焦控件，`Tab` 能到，回车只打开结果。

Preview: `components/PaletteRow/preview.html`.
