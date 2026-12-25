package search

import (
	"fmt"
	"reflect"
	"testing"
)

// ---------------------------------------------------------------------------
// Targeted behavior tests

func pieces(text, query string) []string {
	r := []rune(text)
	out := make([]string, 0, 4)
	for _, span := range Prepare(query).Ranges(text) {
		out = append(out, string(r[span[0]:span[1]]))
	}
	return out
}

func TestCaseInsensitiveAndTrim(t *testing.T) {
	cases := []struct {
		text, query string
		want        bool
	}{
		{"Zsh 配置", "ZSH", true},
		{"Git 状态", "git", true},
		{"git 状态", "GIT", true},
		{"Deploy 生产", "  deploy  ", true},
		{"Git 状态", "  git  ", true},
		{"启动 Docker 服务", "docker", true},
		{"xyz", "xyz", true},
		{"Git 状态", "xyz", false},
		{"", "", true},
	}
	for _, c := range cases {
		if got := Prepare(c.query).Matches(c.text); got != c.want {
			t.Errorf("Matches(%q, %q) = %v, want %v", c.text, c.query, got, c.want)
		}
	}
}

func TestInitialsAndFullPinyin(t *testing.T) {
	cases := []struct {
		text, query string
		want        bool
		wantPieces  []string
	}{
		{"工具：格式化 JSON", "gongju", true, []string{"工具"}},
		{"工具：格式化 JSON", "gj", true, []string{"工具"}},
		{"清理构建缓存", "gj", true, []string{"构建"}},
		{"启动 Docker 服务", "qd", true, []string{"启动"}},
		{"刷新 DNS 缓存", "sxhc", true, []string{"刷新", "缓存"}},
		{"启动 Docker 服务", "qidong", true, []string{"启动"}},
		{"查看 Git 分支", "gitfz", true, []string{"Git", "分支"}},
		{"刷新 DNS 缓存", "sx dns", true, []string{"刷新", "DNS"}},
		{"启动 Docker 服务", "qddocker", true, []string{"启动", "Docker"}},
		{"启动 Docker 服务", "dckr", true, []string{"D", "ck", "r"}},
	}
	for _, c := range cases {
		if got := Prepare(c.query).Matches(c.text); got != c.want {
			t.Errorf("Matches(%q, %q) = %v, want %v", c.text, c.query, got, c.want)
		}
		if got := pieces(c.text, c.query); !reflect.DeepEqual(got, c.wantPieces) {
			t.Errorf("Ranges(%q, %q) = %v, want %v", c.text, c.query, got, c.wantPieces)
		}
	}
}

func TestNoMatch(t *testing.T) {
	for _, q := range []string{"xyz", "命令", "zzzz", "gongjux"} {
		for _, name := range []string{"Git 状态", "工具：格式化 JSON", "清理构建缓存"} {
			if Prepare(q).Matches(name) {
				t.Errorf("Matches(%q, %q) = true, want false", name, q)
			}
			if r := Prepare(q).Ranges(name); len(r) != 0 {
				t.Errorf("Ranges(%q, %q) = %v, want empty", name, q, r)
			}
		}
	}
}

func TestDirectSubstringAllOccurrences(t *testing.T) {
	text, query := "命令面板 面板命令", "面板"
	want := [][2]int{{2, 4}, {5, 7}}
	if got := Prepare(query).Ranges(text); !reflect.DeepEqual(got, want) {
		t.Fatalf("Ranges(%q, %q) = %v, want %v", text, query, got, want)
	}
	if got := pieces(text, query); !reflect.DeepEqual(got, []string{"面板", "面板"}) {
		t.Fatalf("pieces = %v", got)
	}
}

func TestEmptyQuery(t *testing.T) {
	p := Prepare("   \t\n")
	if !p.Empty() {
		t.Fatal("whitespace query should be empty")
	}
	if !p.Matches("任意命令") {
		t.Error("empty query must match")
	}
	if r := p.Ranges("任意命令"); r != nil {
		t.Errorf("empty query ranges = %v, want nil", r)
	}
	names := []string{"b", "a", "c"}
	if got := Filter(names, p); !reflect.DeepEqual(got, []int{0, 1, 2}) {
		t.Errorf("Filter empty query = %v, want [0 1 2]", got)
	}
}

func TestFilterPreservesInputOrder(t *testing.T) {
	names := []string{
		"Git 拉取", "清理构建缓存", "打开项目目录", "工具：格式化 JSON", "Zsh 配置",
	}
	got := Filter(names, Prepare("g"))
	want := []int{0, 1, 3}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Filter = %v, want %v", got, want)
	}
	for i := 1; i < len(got); i++ {
		if got[i-1] >= got[i] {
			t.Fatalf("indices not ascending: %v", got)
		}
	}
}

func TestUnicodeTextOutsideASCIIAndCJK(t *testing.T) {
	if !Prepare("CAFÉ").Matches("Café 菜单") {
		t.Error("case-insensitive match for accented text failed")
	}
	if got := pieces("Café 菜单", "CAFÉ"); !reflect.DeepEqual(got, []string{"Café"}) {
		t.Errorf("pieces = %v, want [Café]", got)
	}
	if Prepare("cafe").Matches("Café 菜单") {
		t.Error("unaccented ASCII query should not match accented text")
	}
}

func TestPinyinTableInvariants(t *testing.T) {
	ranges := [][2]rune{
		{0x3400, 0x4DBF},
		{0x4E00, 0x9FFF},
		{0xF900, 0xFAFF},
	}
	count := 0
	for _, rg := range ranges {
		for r := rg[0]; r <= rg[1]; r++ {
			py := lookupPinyin(r)
			if py == "" {
				continue
			}
			count++
			if !isCJK(r) {
				t.Errorf("lookupPinyin key U+%04X (%q) outside isCJK ranges", r, r)
			}
			for i := 0; i < len(py); i++ {
				b := py[i]
				if !((b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')) {
					t.Errorf("lookupPinyin(%q) = %q contains non-[a-z0-9] byte %q", r, py, b)
					break
				}
			}
		}
	}
	if count != 27166 {
		t.Fatalf("pinyin entry count = %d, want 27166", count)
	}
	if got := lookupPinyin('重'); got != "zhong" {
		t.Errorf("lookupPinyin('重') = %q, want zhong", got)
	}
	if got := lookupPinyin('A'); got != "" {
		t.Errorf("lookupPinyin('A') = %q, want empty", got)
	}
}

func TestRangesUseRuneIntervals(t *testing.T) {
	// Rune-based indexing: combining mark is its own rune, so callers slice []rune(text).
	text := "Cafe\u0301 菜单"
	got := Prepare("菜单").Ranges(text)
	want := [][2]int{{6, 8}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Ranges(%q, %q) = %v, want %v", text, "菜单", got, want)
	}
	r := []rune(text)
	if s := string(r[got[0][0]:got[0][1]]); s != "菜单" {
		t.Fatalf("sliced rune range = %q, want 菜单", s)
	}
}

// matches(text) must agree with Ranges(text) != empty, matching the Swift
// property test: the bitset prefilter and the scored DP must not diverge.
func TestMatchesEquivalentToRanges(t *testing.T) {
	texts := []string{
		"Git 状态", "Git 拉取", "打开项目目录", "清理构建缓存", "工具：格式化 JSON",
		"Deploy 生产", "deploy 预发", "显示隐藏文件", "重启 Dock", "Zsh 配置",
		"启动 Docker 服务", "刷新 DNS 缓存", "查看 Git 分支", "Café 菜单", "",
	}
	queries := []string{
		"", " ", "git", "GIT", "g", "gj", "gongju", "qd", "sxhc", "qidong",
		"gitfz", "sx dns", "qddocker", "dckr", "xyz", "命令", "面板", "café",
		"CAFÉ", "z", "zsh", "-", "_", "gongjux",
	}
	for _, text := range texts {
		for _, query := range queries {
			p := Prepare(query)
			matched := p.Matches(text)
			ranges := p.Ranges(text)
			if p.Empty() {
				if !matched || ranges != nil {
					t.Errorf("empty query text=%q matched=%v ranges=%v", text, matched, ranges)
				}
				continue
			}
			if matched != (len(ranges) > 0) {
				t.Errorf("mismatch text=%q query=%q matches=%v ranges=%v", text, query, matched, ranges)
			}
			prevEnd := 0
			for _, r := range ranges {
				if r[0] < 0 || r[1] > len([]rune(text)) || r[0] >= r[1] || r[0] < prevEnd {
					t.Errorf("bad range %v for text=%q query=%q", r, text, query)
				}
				prevEnd = r[1]
			}
		}
	}
}

func BenchmarkFilterBasic(b *testing.B) {
	names := []string{
		"Git 状态", "Git 拉取", "打开项目目录", "清理构建缓存", "工具：格式化 JSON",
		"Deploy 生产", "deploy 预发", "显示隐藏文件", "重启 Dock", "Zsh 配置",
		"启动 Docker 服务", "刷新 DNS 缓存",
	}
	q := Prepare("gj")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Filter(names, q)
	}
}

func BenchmarkCompileText(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = compileText("工具：格式化 JSON 与清理构建缓存")
	}
}

func BenchmarkRangesDirect(b *testing.B) {
	q := Prepare("面板")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = q.Ranges("命令面板 面板命令")
	}
}

func BenchmarkRangesFuzzy(b *testing.B) {
	q := Prepare("sxhc")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = q.Ranges("刷新 DNS 缓存")
	}
}

func BenchmarkFilter200(b *testing.B) {
	names := make([]string, 200)
	base := []string{
		"Git 状态", "Git 拉取", "打开项目目录", "清理构建缓存", "工具：格式化 JSON",
		"Deploy 生产", "deploy 预发", "显示隐藏文件", "重启 Dock", "Zsh 配置",
		"启动 Docker 服务", "刷新 DNS 缓存",
	}
	for i := range names {
		names[i] = fmt.Sprintf("%s %d", base[i%len(base)], i)
	}
	q := Prepare("gj")
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = Filter(names, q)
	}
}
