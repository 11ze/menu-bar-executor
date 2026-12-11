package inputsource

// candidate 是系统枚举出的原始输入源，属性尚未过滤。
type candidate struct {
	ID            string
	Name          string
	Category      string
	SelectCapable bool
}

// CategoryKeyboard 是键盘类输入源的分类值。
const CategoryKeyboard = "TISCategoryKeyboardInputSource"

// selectable 过滤出设置页应展示的输入源：
//   - 只保留键盘类输入源，排掉表情与符号面板（com.apple.CharacterPaletteIM）、
//     长按重音（com.apple.PressAndHold）这类非键盘输入源；
//   - 只保留能单独切换的输入源，排掉输入法父项，例如微信输入法的
//     com.tencent.inputmethod.wetype，真正可用的是其 com.tencent.inputmethod.wetype.pinyin；
//   - 同名重复项只保留第一个，避免下拉里出现两个“微信输入法”。
func selectable(in []candidate) []Source {
	out := make([]Source, 0, len(in))
	seenID := make(map[string]struct{}, len(in))
	seenName := make(map[string]struct{}, len(in))
	for _, c := range in {
		if c.ID == "" || c.Category != CategoryKeyboard || !c.SelectCapable {
			continue
		}
		if _, dup := seenID[c.ID]; dup {
			continue
		}
		if c.Name != "" {
			if _, dup := seenName[c.Name]; dup {
				continue
			}
			seenName[c.Name] = struct{}{}
		}
		seenID[c.ID] = struct{}{}
		out = append(out, Source{ID: c.ID, Name: c.Name})
	}
	return out
}
