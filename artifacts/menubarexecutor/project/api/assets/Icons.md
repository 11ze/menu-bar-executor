# Icons

# Icons

原型与网页演示外壳使用的线性图标，取自演示页 `site/app.js` 里的内联 SVG（24 栅格，1.9 描边，圆头圆角）。原生不用这些文件，改用 SF Symbols：`chevron.right`、`xmark`、`eye`、`eye.slash`、`play.fill`、`magnifyingglass`。

文件里是固定的 `#626772` 描边，因为 `<img>` 不能继承 `currentColor`。需要随状态换色时（选中行 `#005ecb`、危险操作用 `#be3c36`、深色主题用 `#acb1ba`），复制路径为内联 SVG 并把 `stroke` 换成对应的令牌 `var(--selected-text)`、`var(--failure)`、`var(--muted)`。

- `search.svg` — 搜索框放大镜；网页原型用 CSS 绘制同一形状，此文件为等价大小。
- `command.svg` — 命令管理导航图标（窗口分栏）。
- `file.svg` — 命令编辑导航图标。
- `gear.svg` — 通用设置导航图标。
- `clock.svg` — 执行历史导航图标。
- `eye.svg` — 显示命令；常驻可见按钮。
- `eye-off.svg` — 命令或分组已隐藏；常驻状态图标。
- `play.svg` — 试跑；行内按钮，静止隐藏。
- `copy.svg` — 复制结果或副本；行内按钮，静止隐藏。

图标一律单色、13px 显示，与 12px 文字基线对齐；不填充多色、不加外框。

| File | Read |
| --- | --- |
| search.svg | `assets/Icons/search.svg` |
| command.svg | `assets/Icons/command.svg` |
| file.svg | `assets/Icons/file.svg` |
| gear.svg | `assets/Icons/gear.svg` |
| clock.svg | `assets/Icons/clock.svg` |
| eye.svg | `assets/Icons/eye.svg` |
| eye-off.svg | `assets/Icons/eye-off.svg` |
| play.svg | `assets/Icons/play.svg` |
| copy.svg | `assets/Icons/copy.svg` |
