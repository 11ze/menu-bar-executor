# SearchField

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

命令名称搜索框，两种尺寸共用一个形态：34 高的工具栏搜索（命令管理、执行历史）和 48 高的面板搜索区。放大镜是图形不是 emoji，清空按钮只在有值时出现。

调用方提供：占位文案、当前值、清空回调。占位统一写「搜索命令名称」或「搜索全部命令名称」，不写「输入关键词」。

## 用法

- 聚焦用 1px `var(--accent-text)` 描边，不用系统默认的外发光；工具栏搜索可再加一层 `var(--selection)` 的 2px 软环。
- 放大镜用 `var(--muted)` 描边；清空按钮静止透明，悬停 `var(--selection)` 底与 `var(--accent-text)` 图标。
- 输入框内边距属于命中区：点放大镜、点留白都要能聚焦。
- 中文输入法组词期间不要回写值、不要重建节点；组词保护是硬检查项。

## 不要

- 不要在框内加搜索历史、筛选标签或分类下拉。
- 不要把 12px 的工具栏搜索直接放大成面板搜索；字号随高度一起到 15px。

Preview: `components/SearchField/preview.html`.
