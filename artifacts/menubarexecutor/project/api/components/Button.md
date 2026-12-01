# Button

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

界面里唯一的按钮基元：普通按钮做次要操作，primary 做当前视图的目标动作，quiet 做行内轻量操作，danger 只用于删除。原生实现见 `InterfaceButtonStyle`、`CompactQuietButtonStyle` 与 `PaletteFooterButtonStyle`。

调用方提供：按钮文案、层级（`primary` / 默认 / `quiet` / `danger`）、是否禁用。高度由场景决定（工具栏 32、面板底栏 24、命令行 26），左右留白随高度收窄。

## 用法

- 一个视图最多一个 `primary`。命令编辑表单里它是「保存命令」，命令面板里没有 primary。
- 文案用动词开头：`保存命令`、`重新执行`、`在 Finder 中显示`。不要「确定」「好的」「是」。
- 行内按钮静止时不带边框和底色，悬停才浮出 `var(--selection)`；删除类操作只把文字染成 `var(--failure)`，不填红底。
- 禁用只降透明度到 `.4`，不改底色，不禁用悬停反馈之外的语义。

## 不要

- 不要给按钮加投影（primary 的品牌蓝柔光 `var(--shadow-accent)` 除外）。
- 不要在悬停时改变尺寸、位移或描边宽度。
- 不要用 `var(--accent)` 填充承载长文案；它只承受短标签。

Preview: `components/Button/preview.html`.
