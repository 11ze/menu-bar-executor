# Keycap

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

快捷键键帽：11px `var(--muted)` 文字，`var(--line)` 1px 描边，`var(--radius-4)` 圆角，底色 `var(--surface)`。原生对应 `Keycap`。

调用方提供：键帽文字（`↑`、`↵`、`esc`、`⌘E`、`⌃⌥Space`）。一组的键帽与说明文字用 `var(--space-6)` 分隔，组与组之间也只用 `var(--space-6)`。

## 用法

- 修饰键直接写符号：`⌘`、`⌃`、`⌥`、`⇧`；组合键连写不留空格：`⌃⌥Space`。
- 底栏只放当前可用操作：没有可编辑项时不显示 `⌘E`。
- 键帽在深色下不换色，只随 `var(--line)` 与 `var(--muted)` 变。

## 不要

- 不要用 `<kbd>` 包裹整句说明；说明文字用 `body-small` 的 `var(--muted)`。
- 不要给键帽加投影或渐变，它们必须看起来是「按下去很轻」的。

Preview: `components/Keycap/preview.html`.
