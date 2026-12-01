# SettingsRow

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

通用设置里的一行：左侧「名称 + 一句说明」，右侧一个控件（按钮、下拉、开关），行与行之间 1px `var(--line)` 分隔。原生见 `GeneralSettingsView`。

调用方提供：名称、说明、右侧控件、是否为配置文件路径行。整行最小高 52，上下留白 `var(--space-8)`，说明最多两行。

## 用法

- 名称 `settings-label`(12/550)；说明 `meta`(12/400/1.55)，颜色 `var(--muted)`。
- 开关：31×19 胶囊，关闭 `var(--switch-off)`，开启 `var(--accent)`，悬停开启态转 `var(--accent-pressed)`；滑块 15px、`var(--on-accent)`、`var(--shadow-knob)`。
- 下拉用原生控件外观（高 26、`var(--radius-7)`、`var(--line)` 描边），不要自绘菜单。
- 配置文件路径用 `command` 等宽 12px，右侧「在 Finder 中显示」是 quiet 按钮。
- 分区之间用 `var(--space-14)`，分区标题距内容 `var(--space-6)`。

## 不要

- 不要把说明写成两段以上；超过两句就删到一句。
- 不要在行右侧放两个以上同级按钮。
- 不要给设置项加卡片投影或彩色图标。

Preview: `components/SettingsRow/preview.html`.
