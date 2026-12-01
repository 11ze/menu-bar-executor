# CommandRow

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

命令管理右侧的命令行：高 56，左侧拖拽手柄，中间「名称 + 状态标签 + 命令原文」，右侧悬停浮出的行内操作。原生见 `CommandsListView`。

调用方提供：名称、命令原文、状态标签、是否隐藏、拖拽排序回调、试跑与复制副本回调、编辑回调。行的整块留白都属于拖拽或点击命中区。

## 用法

- 静息时右侧只留「编辑」这一处可见文字链接；试跑、复制副本、显隐图标默认 `opacity 0`，悬停或键盘焦点时浮出，但仍留在 Tab 链中。
- 悬停时行内按钮浮出 `var(--surface)` 底与 `var(--line)` 描边，指针落到按钮上再换 `var(--selection)` 底与 `var(--accent-text)`。
- 命令原文用 `command` 等宽 12px，单行截断；名称过长时换行显示，不截断标签。
- 拖拽手柄 `⋮⋮` 常驻但低对比，悬停提升；拖拽中整行 `opacity .4`，落点用 `var(--accent-text)` 2px 顶边或底边标出。
- 已隐藏的命令整行内容 `opacity .52`，显隐眼睛常驻，名称后跟「已隐藏」。

## 不要

- 不要在行内加分隔竖线或卡片底。
- 不要用拖拽手柄之外的整行当拖拽发起区（会与点击编辑冲突）。

Preview: `components/CommandRow/preview.html`.
