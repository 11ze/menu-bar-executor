# Tokens

Every token is a CSS custom property defined by `tokens.css`.

## Colors

Themes: `light` (浅色), `dark` (深色).

| Token | 浅色 | 深色 | Usage |
|---|---|---|---|
| `--surface` | `#fdfdfe` | `#292b30` | 窗口底色与列表行底色；text、item、body 的阅读底。 |
| `--chrome` | `#eff1f4` | `#25272c` | 窗口底栏、设置标签槽的底色；主按钮之外的次级操作区。 |
| `--subtle` | `#f5f6f8` | `#222429` | 悬停行、通用设置内容区、命令原文与输出代码块底色。 |
| `--material` | `#f6f8fb` | `#25272c` | 标题区、工具栏、面板搜索区、执行历史左栏的底色；比 surface 低一档的材质层。 |
| `--line` | `#dce0e6` | `#404249` | 1px 分隔线与控件描边；不用于文字。 |
| `--text` | `#24262b` | `#f0f1f4` | 主文字；在 surface、chrome、material、subtle 上均满足 4.5:1。 |
| `--muted` | `#626772` | `#acb1ba` | 辅助文字、说明、时间戳、图标；在 surface、chrome、subtle、material 上均满足 4.5:1。 |
| `--accent` | `#0068e8` | `#0068e8` | 主按钮填充与选中标记；两个主题同值，按钮文字用 on-accent。 |
| `--accent-pressed` | `#005ac9` | `#005ac9` | 主按钮与开关的悬停、按下态填充。 |
| `--accent-text` | `#0068e8` | `#83b9ff` | 可点文字、链接、按钮悬停文字、搜索命中高亮；在 surface、chrome、material 上满足 4.5:1。 |
| `--selected-text` | `#005ecb` | `#83b9ff` | 选中行文字（含行内自动执行结果）；在 selection 底上 5.14:1（浅色）与 6.9:1（深色）。 |
| `--selection` | `#e4edfa` | `#30455f` | 选中行、悬停按钮、行内快捷操作高亮的底色。 |
| `--on-accent` | `#ffffff` | `#ffffff` | accent / accent-pressed 填充上的文字与图标；不要用 text 代替。 |
| `--success` | `#267748` | `#8cd9ac` | 执行成功的状态文字与圆点；在 surface 上 5.4:1（浅色）。 |
| `--failure` | `#be3c36` | `#ff9d97` | 执行失败的文字、圆点与危险操作；失败另带“失败”字样，不只靠颜色区分。 |
| `--switch-off` | `#7d8188` | `#7d8188` | 开关关闭态填充；开启态用 accent，滑块用 on-accent。 |
| `--panel-outline` | `#0000001f` | `#ffffff24` | 浮动面板（命令面板、结果浮层）的 1px 半透明外轮廓；与桌面背景自然分离，不参与文字对比。 |
| `--traffic-close` | `#ff6058` | `#ff6058` | 窗口左上三个交通灯中的关闭红；仅标题区使用。 |
| `--traffic-minimize` | `#febc2e` | `#febc2e` | 交通灯的最小化黄。 |
| `--traffic-zoom` | `#29c840` | `#29c840` | 交通灯的缩放绿。 |
| `--desktop` | `#f4f4f4` | `#171717` | 演示页最外层桌面底；只在对外演示外壳里，不属于软件窗口内部。 |
| `--rail` | `#f1f2f5` | `#191a1d` | 演示页左侧 238px 常驻导航底；不属于软件窗口内部。 |
| `--work` | `#f7f7f9` | `#141518` | 演示页右侧工作区底与底部信息条。 |
| `--canvas` | `#eceef2` | `#0f1013` | 演示页画布底，承载窗口与点阵；窗口投影落在它上面。 |
| `--canvas-dot` | `#24262b17` | `#f0f1f412` | 画布点阵（18px 间距 1px 点）；写在 radial-gradient 里，不作为填充。 |
| `--scrim` | `#111a224d` | `#111a224d` | 模态遮罩；覆盖在窗口上，配合 5px 背景模糊。 |

## Text styles

| Class | Family | Size / line height | Weight | Usage |
|---|---|---|---|---|
| `.display-18` | var(--font-sans) | 18px / 27px | 600 | 执行历史详情里记录名称的标题。 |
| `.display-16` | var(--font-sans) | 16px / 24px | 600 | 编辑命令表单的标题。 |
| `.window-title` | var(--font-sans) | 13px / 20px | 600 | 窗口标题区里的“设置”“执行历史”。 |
| `.body` | var(--font-sans) | 13px / 20px | 400 | 默认正文；窗口内部绝大多数文字都从这里继承。 |
| `.item` | var(--font-sans) | 13px / 20px | 500 | 列表行名称：命令名、设置项名称。 |
| `.field-text` | var(--font-sans) | 13px / 20px | 400 | 编辑表单单行输入框里的值。 |
| `.group-nav` | var(--font-sans) | 12.5px / 18px | 500 | 命令管理左侧分组名。 |
| `.subbar` | var(--font-sans) | 12.5px / 18px | 600 | 命令管理右侧子栏标题（当前分组名）。 |
| `.label` | var(--font-sans) | 12px / 18px | 500 | 表单字段名、行内按钮、工具栏按钮。 |
| `.body-small` | var(--font-sans) | 12px / 18px | 400 | 按钮、列表辅助信息、执行历史时间。 |
| `.settings-label` | var(--font-sans) | 12px / 18px | 550 | 通用设置分区标题与开关行名称。 |
| `.meta` | var(--font-sans) | 12px / 18.6px | 400 | 设置项说明、空态说明、表单提示等成段辅助文字。 |
| `.micro` | var(--font-sans) | 11px / 16px | 400 | 键帽、标签、极少量辅助信息。 |
| `.micro-strong` | var(--font-sans) | 11px / 16px | 600 | 左侧栏分区标题“分组”“默认”，字距 0.08em。 |
| `.rail-label` | var(--font-sans) | 10px / 14px | 600 | 演示页导航分区标签；不属于软件窗口内部。 |
| `.command` | var(--font-mono) | 12px / 18px | 400 | 命令原文：列表行第二行、执行历史里的命令块。 |
| `.output` | var(--font-mono) | 12px / 21.6px | 400 | 命令输出：结果浮层与执行历史输出框。 |
| `.command-edit` | var(--font-mono) | 13px / 20.8px | 400 | 编辑表单的多行命令框。 |

## Font families

- `--font-sans`: -apple-system, "SF Pro Text", "PingFang SC", "Helvetica Neue", sans-serif
- `--font-mono`: ui-monospace, "SF Mono", Menlo, monospace

## Shadows

| Token | 浅色 | 深色 | Usage |
|---|---|---|---|
| `--shadow-window` | 0 28px 70px #18181b26, 0 3px 12px #18181b12 | 0 28px 70px #00000055, 0 3px 12px #00000033 | 应用窗口与 sheet 的投影；浅色不带绿调，深色更实。 |
| `--shadow-popover` | 0 28px 70px #18181b26, 0 3px 12px #18181b12 | 0 28px 70px #00000055, 0 3px 12px #00000033 | 结果浮层与分组下拉；与窗口同一层次，不叠两层投影。 |
| `--shadow-tab` | 0 1px 3px #00000011 | 0 1px 3px #00000033 | 选中的设置标签浮起。 |
| `--shadow-knob` | 0 1px 3px #00000033 | 0 1px 3px #00000033 | 开关滑块。 |
| `--shadow-accent` | 0 2px 4px #0068e838 | 0 2px 4px #0068e838 | 主按钮下方的品牌蓝柔光（原生为 SwiftUI radius 2 / y 1，网页按 4px 模糊渲染）。 |
| `--shadow-toast` | 0 4px 20px #00000022 | 0 4px 20px #00000022 | 提示条。 |

## Spacing

| Token | Value | Usage |
|---|---|---|
| `--space-2` | `2px` | 键帽上下留白、开关滑块内边距。 |
| `--space-3` | `3px` | 标签上下留白、命令原文与名称之间的行距。 |
| `--space-4` | `4px` | 标签左右留白、图标与文字之间的最小间距。 |
| `--space-5` | `5px` | 键帽左右留白、行内按钮左右留白。 |
| `--space-6` | `6px` | 面板底栏按钮间距、结果浮层图标间距。 |
| `--space-7` | `7px` | 表单字段名与输入框的间距、行内元素间距。 |
| `--space-8` | `8px` | 最常用的内边距：行内 padding、按钮组间隙、分区标题下边距。 |
| `--space-9` | `9px` | 面板列表左右内边距、工具栏搜索框内间距。 |
| `--space-10` | `10px` | 列表上下内边距、行内左侧留白。 |
| `--space-11` | `11px` | 主按钮左右内边距、提示框内边距。 |
| `--space-12` | `12px` | 工具栏元素间距、表单字段间距、底栏左右留白。 |
| `--space-14` | `14px` | 表单底部操作区上下留白。 |
| `--space-15` | `15px` | 输出框内边距、执行历史详情顶部留白。 |
| `--space-16` | `16px` | 面板搜索区、表单主体与浮层的左右留白。 |
| `--space-18` | `18px` | 命令管理左右栏内边距、设置内容区上下留白。 |
| `--space-19` | `19px` | 窗口标题区左右留白。 |
| `--space-20` | `20px` | 命令名左侧留白、窗口内容上下留白、标题区项目间距。 |
| `--space-22` | `22px` | 设置标签左右留白。 |
| `--space-24` | `24px` | 执行历史详情与编辑表单的四周留白。 |
| `--space-30` | `30px` | 通用设置内容区左右留白。 |

## Radius

| Token | Value | Usage |
|---|---|---|
| `--radius-4` | `4px` | 键帽、复选框、标签。 |
| `--radius-5` | `5px` | 行内重命名输入框。 |
| `--radius-6` | `6px` | 设置标签、底栏按钮、结果按钮焦点环。 |
| `--radius-7` | `7px` | 按钮、列表行、表单输入框、命令块。默认圆角。 |
| `--radius-8` | `8px` | 工具栏搜索框、标签槽容器、历史列表项。 |
| `--radius-9` | `9px` | 提示条（toast）。 |
| `--radius-11` | `11px` | 通用设置分区、结果浮层。 |
| `--radius-14` | `14px` | 编辑表单 sheet。 |
| `--radius-15` | `15px` | 应用窗口。 |
| `--radius-pill` | `20px` | 开关与其它全圆控件。 |

## Motion

| Token | Value | Usage |
|---|---|---|
| `--motion-fast` | `140ms` | 导航与按钮的悬停变色；搜索、选择、滚动不加动画。 |
| `--motion-spin` | `800ms` | 自动执行进行中的圆环旋转一周。 |
| `--motion-toast` | `2.6s` | 提示条自动消失前的停留时间。 |
