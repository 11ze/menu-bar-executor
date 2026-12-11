# search 包（Swift CommandSearchMatcher 移植）

对应 `Sources/App/CommandSearchMatcher.swift`（1.10.2）。行为契约以本包测试为准。

## 与 Swift 的差异

- 拼音：Go 无 `NSString`/`CFStringTransform`，改用生成文件 `pinyin_gen.go` 的 `pinyinTable`。表是逐字、单读音、去声调，只覆盖 `isCJK` 的三个区间；多音字取导出时的默认读音（如「重」= zhong）。
- 分词：Swift 按 `Character`（字素簇），Go 按 rune。ASCII/CJK 文本两者一致；组合字符、emoji ZWJ 序列会拆成多个 token。
- 小写：Swift `lowercased()` 与 Go `strings.ToLower` 在极少数特殊字符上不同（如 U+0130 İ）；常见中英文无差异。
- 高亮范围：Swift 返回 `Range<String.Index>`，Go 返回 rune 索引区间 `[][2]int`（左闭右开）。调用方按 rune 切片即可。
- 非 ASCII+CJK 文本的直接子串高亮：Swift 用 Foundation `.caseInsensitive`，Go 用逐 rune `unicode.SimpleFold`；ß/ss 这类完整大小写折叠可能不同。
- 匹配过滤语义完全对齐：ASCII 掩码预筛、字节子串、uint64 位集子序列、m≥64 的 DP；高亮 DP 是 Swift 逐行直译（奖励 10/8/4/12/28/6、跳过 -4、相邻 token 合并），只影响高亮不影响过滤。
- 缓存：编译后的名称放入全局 LRU-less 缓存（上限 4096，满则清空），查询用 `Prepared` 复用；拼音直接查表，无 CFStringTransform 缓存。
- `Filter(names, q)` 只按名称过滤并保持输入顺序，返回下标；隐藏命令/分组/组序由调用方处理（`search` 包不感知 `Command`）。
- 空查询匹配一切且 `Ranges` 返回 nil；测试覆盖大小写/空白、子序列、拼音与高亮范围。

## 结构

- `Prepare`/`Empty`/`Matches`/`MatchesName` 负责查询预编译与判定；`Ranges` 返回 rune 高亮区间；`Filter` 只按名称过滤且保持输入顺序。
- 过滤走 ASCII/非 ASCII 掩码预筛、字节子串和 uint64 位集子序列；`fuzzyRanges` 的打分 DP 仅服务高亮，不影响过滤结果。
- 名称编译结果进程内缓存，无第三方依赖；基准 12 条命令约 0.24µs/次、1 次分配。
