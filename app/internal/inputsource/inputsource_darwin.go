//go:build darwin

// Package inputsource 通过 Carbon TIS 切换输入法，复刻旧版 InputSourceHelper。
// 用 purego 调系统框架，不引入 cgo。
package inputsource

import (
	"fmt"

	"github.com/ebitengine/purego"
)

const (
	cfStringEncodingUTF8 = 0x08000100

	// 属性键名必须与 Carbon 常量的真实字符串一致。kTISPropertyLocalizedName
	// 的字符串是 TSMInputSourcePropertyLocalizedName，写成 TISPropertyLocalizedName
	// 查不到值，名称会退回输入源 ID。
	keyInputSourceID = "TISPropertyInputSourceID"
	keyLocalizedName = "TSMInputSourcePropertyLocalizedName"
	keyCategory      = "TISPropertyInputSourceCategory"
	keySelectCapable = "TISPropertyInputSourceIsSelectCapable"
)

var (
	cfStringCreateWithCString func(alloc uintptr, cstr *byte, enc uint32) uintptr
	cfStringGetCString        func(s uintptr, buf *byte, size int64, enc uint32) bool
	cfBooleanGetValue         func(v uintptr) uint8
	cfRelease                 func(ref uintptr)
	cfArrayGetCount           func(arr uintptr) int64
	cfArrayGetValueAtIndex    func(arr uintptr, idx int64) uintptr

	tisCreateInputSourceList    func(props uintptr, includeAll uint8) uintptr
	tisGetInputSourceProperty   func(src, key uintptr) uintptr
	tisCopyCurrentKeyboardInput func() uintptr
	tisSelectInputSource        func(src uintptr) int32

	cfKeyInputSourceID uintptr
	cfKeyLocalizedName uintptr
	cfKeyCategory      uintptr
	cfKeySelectCapable uintptr
)

func init() {
	cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	cb, err := purego.Dlopen("/System/Library/Frameworks/Carbon.framework/Carbon", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		return
	}
	purego.RegisterLibFunc(&cfStringCreateWithCString, cf, "CFStringCreateWithCString")
	purego.RegisterLibFunc(&cfStringGetCString, cf, "CFStringGetCString")
	purego.RegisterLibFunc(&cfBooleanGetValue, cf, "CFBooleanGetValue")
	purego.RegisterLibFunc(&cfRelease, cf, "CFRelease")
	purego.RegisterLibFunc(&cfArrayGetCount, cf, "CFArrayGetCount")
	purego.RegisterLibFunc(&cfArrayGetValueAtIndex, cf, "CFArrayGetValueAtIndex")

	purego.RegisterLibFunc(&tisCreateInputSourceList, cb, "TISCreateInputSourceList")
	purego.RegisterLibFunc(&tisGetInputSourceProperty, cb, "TISGetInputSourceProperty")
	purego.RegisterLibFunc(&tisCopyCurrentKeyboardInput, cb, "TISCopyCurrentKeyboardInputSource")
	purego.RegisterLibFunc(&tisSelectInputSource, cb, "TISSelectInputSource")

	cfKeyInputSourceID = cfstr(keyInputSourceID)
	cfKeyLocalizedName = cfstr(keyLocalizedName)
	cfKeyCategory = cfstr(keyCategory)
	cfKeySelectCapable = cfstr(keySelectCapable)
}

func goStringBuf(s uintptr, buf []byte) string {
	if s == 0 {
		return ""
	}
	if !cfStringGetCString(s, &buf[0], int64(len(buf)), cfStringEncodingUTF8) {
		return ""
	}
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}

func cfstr(v string) uintptr {
	b := append([]byte(v), 0)
	return cfStringCreateWithCString(0, &b[0], cfStringEncodingUTF8)
}

// Current 返回当前键盘输入源 ID。
func Current() string {
	if tisCopyCurrentKeyboardInput == nil {
		return ""
	}
	src := tisCopyCurrentKeyboardInput()
	if src == 0 {
		return ""
	}
	defer cfRelease(src)
	var buf [512]byte
	return goStringBuf(tisGetInputSourceProperty(src, cfKeyInputSourceID), buf[:])
}

// Source 是一个可选输入源。
type Source struct {
	ID   string
	Name string
}

func all() []candidate {
	if tisCreateInputSourceList == nil {
		return nil
	}
	// nil 属性 + includeAllInstalled=false：已启用的输入源。
	arr := tisCreateInputSourceList(0, 0)
	if arr == 0 {
		return nil
	}
	defer cfRelease(arr)

	var buf [512]byte
	n := cfArrayGetCount(arr)
	out := make([]candidate, 0, n)
	for i := int64(0); i < n; i++ {
		src := cfArrayGetValueAtIndex(arr, i)
		if src == 0 {
			continue
		}
		selectCapable := false
		if v := tisGetInputSourceProperty(src, cfKeySelectCapable); v != 0 && cfBooleanGetValue != nil {
			selectCapable = cfBooleanGetValue(v) != 0
		}
		out = append(out, candidate{
			ID:            goStringBuf(tisGetInputSourceProperty(src, cfKeyInputSourceID), buf[:]),
			Name:          goStringBuf(tisGetInputSourceProperty(src, cfKeyLocalizedName), buf[:]),
			Category:      goStringBuf(tisGetInputSourceProperty(src, cfKeyCategory), buf[:]),
			SelectCapable: selectCapable,
		})
	}
	return out
}

// Select 按 ID 切换输入源；want 为空表示不动作。
func Select(want string) error {
	if want == "" || tisSelectInputSource == nil {
		return nil
	}
	arr := tisCreateInputSourceList(0, 0)
	if arr == 0 {
		return fmt.Errorf("输入源列表不可用")
	}
	defer cfRelease(arr)

	var buf [512]byte
	n := cfArrayGetCount(arr)
	for i := int64(0); i < n; i++ {
		src := cfArrayGetValueAtIndex(arr, i)
		if src == 0 {
			continue
		}
		if goStringBuf(tisGetInputSourceProperty(src, cfKeyInputSourceID), buf[:]) != want {
			continue
		}
		if err := tisSelectInputSource(src); err != 0 {
			return fmt.Errorf("TISSelectInputSource 返回 %d", err)
		}
		return nil
	}
	return fmt.Errorf("找不到输入源 %s", want)
}

// Sources 列出设置页可选的键盘输入源，已过滤掉不可切换的条目。
func Sources() []Source {
	return selectable(all())
}
