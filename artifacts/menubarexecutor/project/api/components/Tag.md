# Tag

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

状态标签：默认 `var(--subtle)` 底的小标签，暂停态换成虚线描边，失败/成功态去掉底色只留文字。原生里是命令名称后的 `Text`。

调用方提供：标签文字与状态（`auto` / `paused` / `inheritedPaused` / `hidden` / `success` / `failure`）。

## 用法

- 自动执行标签固定写「自动执行」；命令被隐藏时写「自动执行 · 已暂停」，所属分组隐藏时写「自动执行 · 随组暂停」。
- 失败必须同时有文字「失败」或「执行失败」，不允许只放红点。
- 隐藏标签写「已隐藏」，与整行降淡（`opacity .52`）同时出现。
- 标签不换行；行宽不够时优先截断命令原文，不截断标签。

## 不要

- 不要用标签承载可点操作。
- 不要新增第四种自动执行状态文案；状态只有「生效 / 已暂停 / 随组暂停」三种。

Preview: `components/Tag/preview.html`.
