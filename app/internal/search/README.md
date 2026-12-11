# search 包（Swift 版 CommandSearchMatcher 的移植）

行为契约以本包测试为准。下面只记照搬不了的地方和因此做的取舍。

- 拼音：Go 没有 `CFStringTransform`，改用生成文件 `pinyin_gen.go` 的 `pinyinTable`。表是逐字、单读音、去声调，只覆盖 `isCJK` 的三个区间；多音字取导出时的默认读音（如「重」= zhong）。
- 分词：Swift 按 `Character`（字素簇），Go 按 rune。ASCII/CJK 两者一致；组合字符、emoji ZWJ 序列会拆成多个 token。
- 转小写与忽略大小写比较：`strings.ToLower`、`unicode.SimpleFold` 在个别字符上与 Foundation 不同（U+0130 İ、ß/ss）。
- 高亮范围返回 rune 索引区间 `[][2]int`（左闭右开），调用方按 rune 切片即可。
- `Filter` 只按名称过滤、保持输入顺序并返回下标；隐藏命令、分组与组序由调用方处理。
