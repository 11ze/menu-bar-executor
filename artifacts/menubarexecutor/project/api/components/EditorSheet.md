# EditorSheet

This component has no runtime bundle. Use its documented guidelines to implement it.

## Notes

编辑命令的表单：620 宽、最大高 740，标题区固定，主体滚动，底栏固定。原生对应 `CommandEditorView`，表单控件由 `InterfaceTextField`、`InterfaceTextEditor`、`InterfaceCheckboxToggleStyle` 组成。

调用方提供：命令名称、命令原文、分组、工作目录、三个自动执行相关开关与隐藏开关、保存 / 取消 / 删除 / 试跑回调。

## 用法

- 标题区 `var(--material)` 底、16px 标题 + 一句说明；主体 `var(--space-16)` 上下、`var(--space-24)` 左右留白，字段间距 `var(--space-12)`。
- 单行输入 36 高、`var(--radius-7)`、`var(--line)` 描边；聚焦只把描边换成 `var(--accent-text)`，不加外发光。
- 多行命令框 86 高、`command-edit` 等宽 13px、行高 1.6；关闭智能引号与破折号替换。
- 分组与工作目录按 1 : 1.4 分宽（`gap` `var(--space-16)`）；分组是「输入框 + 下拉」，箭头是 28px 宽的独立命中区。
- 复选框 15px、`var(--radius-4)`，选中填 `var(--accent)` 加白色勾；整行（含说明）都是命中区。
- 「可选」跟在字段名后，与字段名同一行；说明文字只在需要解释代价时出现。
- 自动执行暂不生效时，在选项区下方给一行 `hint`，句首加粗「自动执行暂不生效：」。
- 底栏顺序：取消 → 试跑（quiet）→ 删除命令…（danger，仅编辑既有命令时）→ 保存命令（primary，靠右）。

## 不要

- 不要新增字段或把开关挪到底栏。
- 不要禁用「保存命令」后再给额外提示；只含空白的名称或内容直接不可保存。

Preview: `components/EditorSheet/preview.html`.
