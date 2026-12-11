package inputsource

import (
	"reflect"
	"testing"
)

// 数据取自 macOS 上 TISCreateInputSourceList 的实际输出。
func TestSelectable(t *testing.T) {
	in := []candidate{
		{ID: "com.apple.keylayout.ABC", Name: "ABC", Category: CategoryKeyboard, SelectCapable: true},
		{ID: "com.apple.CharacterPaletteIM", Name: "Emoji & Symbols", Category: "TISCategoryPaletteInputSource", SelectCapable: true},
		{ID: "com.apple.PressAndHold", Name: "com.apple.PressAndHold", Category: "TISCategoryPaletteInputSource", SelectCapable: true},
		{ID: "com.tencent.inputmethod.wetype.pinyin", Name: "微信输入法", Category: CategoryKeyboard, SelectCapable: true},
		{ID: "com.tencent.inputmethod.wetype", Name: "微信输入法", Category: CategoryKeyboard, SelectCapable: false},
	}
	want := []Source{
		{ID: "com.apple.keylayout.ABC", Name: "ABC"},
		{ID: "com.tencent.inputmethod.wetype.pinyin", Name: "微信输入法"},
	}
	if got := selectable(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("selectable = %#v, want %#v", got, want)
	}
}

func TestSelectableDedupAndEmpty(t *testing.T) {
	in := []candidate{
		{ID: "a", Name: "同名", Category: CategoryKeyboard, SelectCapable: true},
		{ID: "b", Name: "同名", Category: CategoryKeyboard, SelectCapable: true},
		{ID: "a", Name: "同名", Category: CategoryKeyboard, SelectCapable: true},
		{ID: "", Name: "空 ID", Category: CategoryKeyboard, SelectCapable: true},
	}
	want := []Source{{ID: "a", Name: "同名"}}
	if got := selectable(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("selectable = %#v, want %#v", got, want)
	}
	if got := selectable(nil); len(got) != 0 {
		t.Fatalf("selectable(nil) = %#v, want empty", got)
	}
}
