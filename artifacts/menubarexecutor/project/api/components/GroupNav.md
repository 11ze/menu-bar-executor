# GroupNav

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

命令管理左侧的分组栏：224 点宽、`var(--material)` 底，分组可拖拽排序，底部固定「未分组」与「＋ 新建分组」。原生见 `CommandsListView` 的分组侧栏。

调用方提供：分组列表与顺序、每组命令数、当前选中分组、分组隐藏状态、排序与新建回调。

## 用法

- 选中项：`var(--selection)` 底、`var(--selected-text)` 文字，计数同色；悬停用 `var(--subtle)` 底，文字不变。
- 已隐藏分组：名称与计数降到 `opacity .52`，右侧常驻 `eye.slash` 图标；图标本身不可点，恢复入口放在右侧子栏的横幅里。
- 「未分组」固定排在最后，不参与拖拽排序，计数为实际命令数。
- 拖拽中：被拖项 `opacity .45`；重排落点用 `var(--accent-text)` 2px 顶边/底边；跨组接收时整项换 `var(--selection)` 底 + 虚线描边。
- 行内重命名用 24 高输入框、`var(--radius-5)`、`var(--accent-text)` 描边，回车提交、Esc 取消。

## 不要

- 不要加「全部命令」项：分组栏只列真实分组。
- 不要在左侧重复右侧的隐藏、重命名、删除按钮。

Preview: `components/GroupNav/preview.html`.
