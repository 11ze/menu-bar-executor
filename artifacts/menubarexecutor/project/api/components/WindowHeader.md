# WindowHeader

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

窗口标题区：高 55，贴住窗口顶边，左侧交通灯与 13px 标题，右侧可选的「命令 / 通用」标签槽。原生对应 `WindowHeader` 与 `SettingsWindowChrome`。

调用方提供：标题文字、是否显示标签槽、当前标签与切换回调。拖动标题区空白可以移动窗口；标签与交通灯各自吃掉自己的点击。

## 用法

- 底色 `var(--material)`，底部 1px `var(--line)`；不使用系统标题栏。
- 标题 13px/600 `var(--text)`；交通灯 11px 圆点，颜色只用 `traffic-close`、`traffic-minimize`、`traffic-zoom`，保持系统观感。
- 标签槽：`var(--chrome)` 底、`var(--radius-8)` 容器、3px 内边距；选中标签 `var(--surface)` 底 + `var(--shadow-tab)`，未选中 `var(--muted)`。
- 标签的左右 22px 留白属于命中区，点击留白也要切换。

## 不要

- 不要在标题区放工具栏按钮；操作放内容区工具栏。
- 不要把窗口做成无边框浮层外的第二种标题样式。

Preview: `components/WindowHeader/preview.html`.
