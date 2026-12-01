MenuBarExecutor 是 macOS 菜单栏里的命令执行器：全局快捷键呼出面板，输入名称或拼音就执行 Shell 命令。界面只做一件事——让「找到命令 → 执行 → 看结果」这条路径短到不用想。凡是拖慢这条路径的装饰都不要，凡是这条路径需要的信息都必须一眼可见。

## 视觉基调

原生、克制、可长期盯。窗口是中性灰底的浮层，不是彩色卡片；层次靠材质差（`surface` → `material` → `chrome` → `subtle`）和 1px `line` 分隔，不靠阴影堆叠。品牌色只有一个：系统蓝 `accent`，而且只出现在主按钮、开关开启态和选中标记上；可点文字与链接用 `accent-text`，选中行文字用 `selected-text`，两者在深色下同为 `#83b9ff`，浅色下 `selected-text` 比 `accent-text` 更深一档以保证 5.14:1。

状态色只用两个语义：`success` 与 `failure`。失败永远同时给出圆点和「失败」字样，不允许只靠红绿区分。窗口投影只用 `shadow-window`；浮层用 `shadow-popover`，两者同一层次，页面上任何时刻只允许一层投影落在 `canvas` 上。

不做渐变、不做彩色卡片、不做左侧色条强调。深色主题是中性灰（`surface` `#292b30`），不是纯黑；纯黑会把 1px `line` 吞掉。

## 字体

界面字体就是系统字体：`sans` = `-apple-system, "SF Pro Text", "PingFang SC"`，`mono` = `ui-monospace, "SF Mono", Menlo`。不引入网络字体，也不打包字体文件——中文回退到苹方，数字与快捷键字符回退到 SF Mono。

文字层级只有三组。`display-18` / `display-16` / `window-title` 负责标题；`body`(13/400) 是默认正文，`item`(13/500) 是列表行名称，`label`(12/500) 是字段名与按钮，`body-small`(12/400) 是辅助信息，`meta`(12/400/1.55) 是成段说明，`micro`(11/400) 只给键帽和标签。命令原文一律 `command`(12 等宽)，输出一律 `output`(12 等宽/1.8)，编辑表单的多行命令框用 `command-edit`(13 等宽/1.6)。正文不小于 12px；10px 的 `rail-label` 只在演示页导航出现，不进窗口。

## 间距、圆角与阴影

以 4pt 网格为准：`space-2`/`space-4`/`space-8`/`space-12`/`space-16`/`space-20`/`space-24`/`space-30` 是阶梯值，新组件只用这些。`space-3`、`space-5`、`space-7`、`space-9`、`space-11`、`space-14`、`space-15`、`space-18`、`space-19`、`space-22` 是原型里保留的历史微调，逐个换成最近阶梯之前不要扩散到新地方。

圆角按控件尺寸递进：键帽与复选框 `radius-4`，按钮、列表行、输入框 `radius-7`，工具栏搜索框与标签槽 `radius-8`，分区与浮层 `radius-11`，表单 sheet `radius-14`，应用窗口 `radius-15`，开关 `radius-pill`。同一控件在悬停、选中、焦点三态下圆角不变。

## 状态与命中区

- 悬停：底色换 `selection`，文字换 `accent-text`。不位移、不放大、不加边框宽度。
- 选中：底色 `selection`，文字 `selected-text`，行内图标同色。
- 键盘焦点：2px `accent-text` 焦点环，偏移 0，圆角与被聚焦控件一致；不用系统默认蓝色光晕。
- 禁用：整体 40% 不透明，不改底色。
- 隐藏：整行 `opacity .52`，名称后加 `micro` 的 `eye-off` 图标与「已隐藏」字样；不隐藏入口本身。
- 所有可点控件的留白必须纳入命中区（`contentShape(Rectangle())` / 整行 button）；行内图标按钮静止时不可见但仍在 Tab 链中。

## 布局

窗口尺寸是硬约束：命令面板 600px 宽、圆角 15、搜索区 48、行高 36、列表最高 410、底栏 43；命令管理与通用设置 900×640，标题区 55，左侧分组栏 224，命令行 56；编辑表单 620 宽、最大高 740；执行历史 960×680，左栏 280、内容区 520。窄视口按可用宽度收缩，面板最小 360、最大 800。工具栏与底栏固定，只有中段列表滚动。

对话框、sheet、下拉、提示条都浮在 `scrim` 之上，关闭入口用 `xmark` 图标加透明底，不用系统灰色按钮。

## 图标

原生用 SF Symbols（`chevron.right`、`xmark`、`eye`、`eye.slash`、`play.fill`），网页原型用 24 栅格的 1.9 线性图标，两者在 13px 下观感一致。图标单色，跟随 `muted` / `selected-text` / `success` / `failure`，不填充多色。资产组 `Icons` 里是原型实际使用的 SVG，用 `currentColor` 上色。

## 文案

短句、名词短语、动词开头。按钮写动作（「添加命令」「重新执行」「在 Finder 中显示」），不写「确定」「好的」。状态写结果（「已隐藏」「自动执行 · 已暂停」），不写「操作成功」。快捷键统一写成 `⌃⌥Space`、`⌘E`、`⌘↩`。中文与英文、数字之间留空格；不使用感叹号、表情和拟人语气。

## 在 GitHub Pages 上落地

演示页在仓库的 `site/`，也是 Pages 的发布目录：`index.html`、`tokens.css`、`app.css`、`app.js` 四个静态文件，无构建、无外部请求。`site/tokens.css` 就是这份 `tokens.css` 的副本（`:root`、`[data-theme="dark"]` 与间距/圆角/动效三块）；改令牌时重新生成，整块覆盖它，不要就地改 `site/tokens.css`。`app.css` 只引用 `var(--…)`，字面色值只出现在令牌文件里。

主题只切根元素的 `data-theme`，不改组件类名。发布路径固定为 `site/`：`.github/workflows/pages.yml` 直接把该目录交给 `upload-pages-artifact`。不要在目录里加入构建产物或引用本设计系统的 `project/` 路径。

## 与原生保持同源

`Sources/App/Views/InterfaceStyle.swift` 是颜色、材质与控件的唯一真源；这份系统从它和原型提取，值不再分散。改色的顺序固定：先改 `tokens.json`，再同步 `InterfaceStyle.swift`，最后同步 `index.html` 里的内联变量。任何一处单独改都会让设计稿、原型、原生三者分叉。

<!-- open-artifact:usage (generated, do not edit) -->
## Consuming this system (generated — do not edit)

Load the compiled tokens; every token is a CSS custom property and every text style a class:

```html
<link rel="stylesheet" href="tokens.css">
```

Themes: `light`, `dark`. The first applies by default; set `data-theme="<id>"` on any element to switch its subtree.

For example `var(--surface)`, `var(--space-2)`, `var(--radius-4)`.

Text styles are classes: `<h1 class="display-18">`.


## Index (generated — do not edit)

- `api/tokens.md` — Tokens
- `api/components/Button.md` — Button
- `api/components/CommandRow.md` — CommandRow
- `api/components/EditorSheet.md` — EditorSheet
- `api/components/GroupNav.md` — GroupNav
- `api/components/HistoryView.md` — HistoryView
- `api/components/Keycap.md` — Keycap
- `api/components/PaletteRow.md` — PaletteRow
- `api/components/SearchField.md` — SearchField
- `api/components/SettingsRow.md` — SettingsRow
- `api/components/Tag.md` — Tag
- `api/components/WindowHeader.md` — WindowHeader
- `api/assets.md` — Assets
- `api/assets/Icons.md` — Icons
- `api/README.md` — MenuBarExecutor — agent reference
<!-- /open-artifact:usage -->
