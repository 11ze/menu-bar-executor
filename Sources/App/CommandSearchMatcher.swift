import Foundation

/// 命令名称搜索匹配器：优先连续子串，其次支持中文拼音（全拼/简拼/混合）与英文子序列匹配。
/// 仅匹配传入文本本身，不扩展到命令原文或分组名。
enum CommandSearchMatcher {

    /// 预编译查询：在批量过滤中只解析一次，避免每条命令重复 trim / lowercase。
    struct PreparedQuery {
        let trimmed: String
        let lowerUTF8: [UInt8]
        let queryBytes: [UInt8]
        let queryChars: [Character]
        let isASCII: Bool
        let asciiMask: UInt64
        let nonASCIIMask: UInt64

        var isEmpty: Bool { trimmed.isEmpty }

        init(_ raw: String) {
            let trimmed = raw.trimmingCharacters(in: .whitespacesAndNewlines)
            self.trimmed = trimmed
            guard !trimmed.isEmpty else {
                (lowerUTF8, queryBytes, queryChars, isASCII, asciiMask, nonASCIIMask) = ([], [], [], true, 0, 0)
                return
            }

            var allASCII = true
            var trimmedBytes: [UInt8] = []
            var fuzzyBytes: [UInt8] = []
            var aMask: UInt64 = 0
            var nMask: UInt64 = 0
            trimmedBytes.reserveCapacity(trimmed.utf8.count)
            fuzzyBytes.reserveCapacity(trimmed.utf8.count)

            for b in trimmed.utf8 {
                if b >= 0x80 { allASCII = false; break }
                let lower = (b >= 65 && b <= 90) ? (b &+ 32) : b
                trimmedBytes.append(lower)
                if lower != 32 && lower != 9 && lower != 10 && lower != 13 {
                    fuzzyBytes.append(lower)
                    aMask |= CommandSearchMatcher.asciiBit(lower)
                }
            }

            if allASCII {
                (isASCII, lowerUTF8, queryBytes, queryChars, asciiMask, nonASCIIMask) =
                    (true, trimmedBytes, fuzzyBytes, [], aMask, 0)
            } else {
                let lowerStr = trimmed.lowercased()
                var chars: [Character] = []
                chars.reserveCapacity(lowerStr.count)
                for ch in lowerStr where !ch.isWhitespace {
                    chars.append(ch)
                    if let ascii = ch.asciiValue { aMask |= CommandSearchMatcher.asciiBit(ascii) }
                    else if let s = ch.unicodeScalars.first { nMask |= CommandSearchMatcher.nonASCIIBit(s.value) }
                }
                (isASCII, lowerUTF8, queryBytes, queryChars, asciiMask, nonASCIIMask) =
                    (false, Array(lowerStr.utf8), [], chars, aMask, nMask)
            }
        }
    }

    /// 紧凑扁平布局的已编译文本索引：固定生命周期连续缓冲区，热路径零闭包、零 ARC、零 NSString 桥接。
    private final class CompiledText {
        let text: String
        let lowerUTF8Ptr: UnsafeMutablePointer<UInt8>
        let lowerUTF8Count: Int
        let hasOnlyASCIIAndCJK: Bool
        let literalASCIIMask: UInt64
        let allASCIIMask: UInt64
        let nonASCIIMask: UInt64

        let tokenCount: Int
        let tokenRanges: [Range<String.Index>]
        let litPtr: UnsafeMutablePointer<UInt8>
        let pyOffPtr: UnsafeMutablePointer<UInt16>
        let pyLenPtr: UnsafeMutablePointer<UInt8>
        let boundPtr: UnsafeMutablePointer<UInt8>
        let poolPtr: UnsafeMutablePointer<UInt8>
        let nonASCIITokens: [Int: [Character]]

        init(text: String) {
            self.text = text
            let approx = text.count
            var ranges: [Range<String.Index>] = []
            var litBytes: [UInt8] = []
            var pyOffsets: [UInt16] = []
            var pyLens: [UInt8] = []
            var boundaries: [UInt8] = []
            var pool: [UInt8] = []
            var lowerBytes: [UInt8] = []
            var sparseLower: [Int: [Character]] = [:]
            ranges.reserveCapacity(approx); litBytes.reserveCapacity(approx)
            pyOffsets.reserveCapacity(approx); pyLens.reserveCapacity(approx)
            boundaries.reserveCapacity(approx); lowerBytes.reserveCapacity(text.utf8.count)

            var onlyASCIIAndCJK = true
            var litMask: UInt64 = 0
            var allMask: UInt64 = 0
            var nMask: UInt64 = 0
            var index = text.startIndex
            var tokenIdx = 0
            var prevWasSeparator = true

            while index < text.endIndex {
                let nextIndex = text.index(after: index)
                let char = text[index]
                ranges.append(index..<nextIndex)

                if let rawASCII = char.asciiValue {
                    let lower = (rawASCII >= 65 && rawASCII <= 90) ? (rawASCII &+ 32) : rawASCII
                    lowerBytes.append(lower)
                    let bit = CommandSearchMatcher.asciiBit(lower)
                    litMask |= bit; allMask |= bit
                    litBytes.append(lower); pyOffsets.append(0); pyLens.append(0)
                    boundaries.append((prevWasSeparator || (rawASCII >= 65 && rawASCII <= 90)) ? 1 : 0)
                    prevWasSeparator = rawASCII == 32 || rawASCII == 9 || rawASCII == 10 || rawASCII == 13
                        || rawASCII == 45 || rawASCII == 95 || rawASCII == 47 || rawASCII == 46
                } else {
                    let isCJKChar = CommandSearchMatcher.isCJK(char)
                    if !isCJKChar { onlyASCIIAndCJK = false }
                    if isCJKChar {
                        lowerBytes.append(contentsOf: text[index..<nextIndex].utf8)
                        if let s = char.unicodeScalars.first { nMask |= CommandSearchMatcher.nonASCIIBit(s.value) }
                        sparseLower[tokenIdx] = [char]
                    } else {
                        let lowerStr = String(char).lowercased()
                        lowerBytes.append(contentsOf: lowerStr.utf8)
                        let lowerChars = Array(lowerStr)
                        sparseLower[tokenIdx] = lowerChars
                        for lc in lowerChars {
                            if let a = lc.asciiValue { let bit = CommandSearchMatcher.asciiBit(a); litMask |= bit; allMask |= bit }
                            else if let s = lc.unicodeScalars.first { nMask |= CommandSearchMatcher.nonASCIIBit(s.value) }
                        }
                    }

                    litBytes.append(0)
                    let pinyin = isCJKChar ? CommandSearchMatcher.pinyinBytes(for: char) : []
                    if !pinyin.isEmpty && pool.count + pinyin.count <= Int(UInt16.max) {
                        pyOffsets.append(UInt16(pool.count))
                        pyLens.append(UInt8(min(pinyin.count, 255)))
                        for pb in pinyin { pool.append(pb); allMask |= CommandSearchMatcher.asciiBit(pb) }
                    } else {
                        pyOffsets.append(0); pyLens.append(0)
                    }
                    boundaries.append((prevWasSeparator || !pinyin.isEmpty || char.isUppercase) ? 1 : 0)
                    prevWasSeparator = char.isWhitespace
                }
                tokenIdx &+= 1
                index = nextIndex
            }

            func allocCopy<T>(_ array: [T]) -> UnsafeMutablePointer<T> {
                let ptr = UnsafeMutablePointer<T>.allocate(capacity: max(1, array.count))
                if !array.isEmpty { array.withUnsafeBufferPointer { ptr.initialize(from: $0.baseAddress!, count: $0.count) } }
                return ptr
            }
            self.lowerUTF8Count = lowerBytes.count
            self.lowerUTF8Ptr = allocCopy(lowerBytes)
            self.tokenCount = tokenIdx
            self.tokenRanges = ranges
            self.litPtr = allocCopy(litBytes)
            self.pyOffPtr = allocCopy(pyOffsets)
            self.pyLenPtr = allocCopy(pyLens)
            self.boundPtr = allocCopy(boundaries)
            self.poolPtr = allocCopy(pool)
            self.hasOnlyASCIIAndCJK = onlyASCIIAndCJK
            self.literalASCIIMask = litMask
            self.allASCIIMask = allMask
            self.nonASCIIMask = nMask
            self.nonASCIITokens = sparseLower
        }

        deinit {
            lowerUTF8Ptr.deallocate(); litPtr.deallocate(); pyOffPtr.deallocate()
            pyLenPtr.deallocate(); boundPtr.deallocate(); poolPtr.deallocate()
        }
    }

    private static let cacheLock = NSLock()
    private static var pinyinCache: [UInt32: [UInt8]] = [:]
    private static var compiledCache: [String: CompiledText] = [:]
    private static let maxCompiledCacheCount = 4096
    private static var lastBatchCommands: [Command] = []
    private static var lastBatchBufferAddress: UnsafeRawPointer?
    private static var lastBatchNames: [String] = []
    private static var lastBatchCompiled: [CompiledText] = []
    private static var lastPreparedRaw: String?
    private static var lastPreparedQuery: PreparedQuery?
    private static let emptyCompiled = CompiledText(text: "")

    @inline(__always)
    private static func asciiBit(_ lowerByte: UInt8) -> UInt64 {
        if lowerByte >= 97 && lowerByte <= 122 { return UInt64(1) &<< UInt64(lowerByte &- 97) }
        if lowerByte >= 48 && lowerByte <= 57 { return UInt64(1) &<< UInt64(26 &+ (lowerByte &- 48)) }
        return UInt64(1) &<< UInt64(36 &+ (lowerByte & 15))
    }

    @inline(__always)
    private static func nonASCIIBit(_ scalarValue: UInt32) -> UInt64 {
        UInt64(1) &<< UInt64((scalarValue &* 2654435761) >> 26)
    }

    // MARK: - 公开入口

    static func matches(_ text: String, query: String) -> Bool {
        let prepared = preparedQuery(for: query)
        guard !prepared.isEmpty else { return true }
        return matchesCompiled(compiledText(for: text), query: prepared)
    }

    static func filterCommands(
        _ commands: [Command],
        query: String,
        where extraFilter: ((Command) -> Bool)? = nil
    ) -> [Command] {
        let prepared = preparedQuery(for: query)
        guard !prepared.isEmpty else {
            return extraFilter.map { commands.filter($0) } ?? commands
        }
        let compiledList = compiledTexts(for: commands)
        var result: [Command] = []
        result.reserveCapacity(min(commands.count, 32))
        for i in 0..<commands.count {
            let cmd = commands[i]
            if (extraFilter?(cmd) ?? true) && matchesCompiled(compiledList[i], query: prepared) {
                result.append(cmd)
            }
        }
        return result
    }

    static func matchRanges(in text: String, query: String) -> [Range<String.Index>] {
        let prepared = preparedQuery(for: query)
        guard !prepared.isEmpty else { return [] }
        let compiled = compiledText(for: text)

        if compiled.hasOnlyASCIIAndCJK {
            if (prepared.asciiMask & ~compiled.allASCIIMask) != 0 { return [] }
            if !prepared.isASCII && (prepared.nonASCIIMask & ~compiled.nonASCIIMask) != 0 { return [] }
            if (prepared.asciiMask & ~compiled.literalASCIIMask) == 0 {
                let direct = utf8DirectRanges(in: compiled, needle: prepared.lowerUTF8)
                if !direct.isEmpty { return direct }
            }
        } else {
            let direct = text.ranges(of: prepared.trimmed, options: .caseInsensitive)
            if !direct.isEmpty { return direct }
        }

        return fuzzyRanges(in: compiled, query: prepared)
    }

    // MARK: - 缓存

    private static func preparedQuery(for raw: String) -> PreparedQuery {
        cacheLock.lock()
        if lastPreparedRaw == raw, let prev = lastPreparedQuery {
            cacheLock.unlock(); return prev
        }
        cacheLock.unlock()
        let created = PreparedQuery(raw)
        cacheLock.lock()
        lastPreparedRaw = raw; lastPreparedQuery = created
        cacheLock.unlock()
        return created
    }

    private static func compiledText(for text: String) -> CompiledText {
        cacheLock.lock()
        if let hit = compiledCache[text] { cacheLock.unlock(); return hit }
        cacheLock.unlock()
        let created = CompiledText(text: text)
        cacheLock.lock()
        if compiledCache.count >= maxCompiledCacheCount { compiledCache.removeAll(keepingCapacity: true) }
        compiledCache[text] = created
        cacheLock.unlock()
        return created
    }

    private static func compiledTexts(for commands: [Command]) -> [CompiledText] {
        let count = commands.count
        guard count > 0 else { return [] }
        let bufAddr: UnsafeRawPointer? = commands.withUnsafeBufferPointer { $0.baseAddress.map(UnsafeRawPointer.init) }

        cacheLock.lock()
        if let bufAddr, bufAddr == lastBatchBufferAddress, lastBatchCompiled.count == count {
            let hit = lastBatchCompiled; cacheLock.unlock(); return hit
        }
        if lastBatchCompiled.count == count, (0..<count).allSatisfy({ lastBatchNames[$0] == commands[$0].name }) {
            lastBatchCommands = commands; lastBatchBufferAddress = bufAddr
            let hit = lastBatchCompiled; cacheLock.unlock(); return hit
        }

        var result: [CompiledText] = []
        var missing: [(Int, String)] = []
        var names: [String] = []
        result.reserveCapacity(count); names.reserveCapacity(count)
        for i in 0..<count {
            let name = commands[i].name
            names.append(name)
            if let existing = compiledCache[name] { result.append(existing) }
            else { result.append(emptyCompiled); missing.append((i, name)) }
        }
        cacheLock.unlock()

        let built = missing.map { ($0.0, $0.1, CompiledText(text: $0.1)) }
        cacheLock.lock()
        if compiledCache.count + built.count > maxCompiledCacheCount { compiledCache.removeAll(keepingCapacity: true) }
        for (idx, name, item) in built { compiledCache[name] = item; result[idx] = item }
        lastBatchCommands = commands; lastBatchBufferAddress = bufAddr
        lastBatchNames = names; lastBatchCompiled = result
        cacheLock.unlock()
        return result
    }

    // MARK: - 极速布尔匹配与字节子串扫描

    private static func matchesCompiled(_ compiled: CompiledText, query: PreparedQuery) -> Bool {
        if compiled.hasOnlyASCIIAndCJK {
            if (query.asciiMask & ~compiled.allASCIIMask) != 0 { return false }
            if !query.isASCII && (query.nonASCIIMask & ~compiled.nonASCIIMask) != 0 { return false }
            if (query.asciiMask & ~compiled.literalASCIIMask) == 0,
               containsByteSubarray(compiled.lowerUTF8Ptr, compiled.lowerUTF8Count, needle: query.lowerUTF8) {
                return true
            }
        } else if compiled.text.range(of: query.trimmed, options: .caseInsensitive) != nil {
            return true
        }

        let m = query.isASCII ? query.queryBytes.count : query.queryChars.count
        guard m > 0, compiled.tokenCount > 0 else { return false }
        if m < 64 {
            return query.isASCII
                ? canFuzzyMatchASCIIBitset(compiled: compiled, queryBytes: query.queryBytes)
                : canFuzzyMatchGeneralBitset(compiled: compiled, queryChars: query.queryChars)
        }
        return !fuzzyRanges(in: compiled, query: query).isEmpty
    }

    private static func containsByteSubarray(_ h: UnsafePointer<UInt8>, _ n: Int, needle: [UInt8]) -> Bool {
        let m = needle.count
        if m == 0 { return true }
        if m > n { return false }
        return needle.withUnsafeBufferPointer { nBuf in
            guard let p = nBuf.baseAddress else { return false }
            let first = p[0]; let limit = n &- m; var i = 0
            while i <= limit {
                if h[i] == first {
                    var k = 1; while k < m && h[i &+ k] == p[k] { k &+= 1 }
                    if k == m { return true }
                }
                i &+= 1
            }
            return false
        }
    }

    private static func utf8DirectRanges(in compiled: CompiledText, needle: [UInt8]) -> [Range<String.Index>] {
        let h = compiled.lowerUTF8Ptr; let n = compiled.lowerUTF8Count; let m = needle.count
        if m == 0 || m > n { return [] }
        var offsets: [Int] = []
        needle.withUnsafeBufferPointer { nBuf in
            guard let p = nBuf.baseAddress else { return }
            let first = p[0]; let limit = n &- m; var i = 0
            while i <= limit {
                if h[i] == first {
                    var k = 1; while k < m && h[i &+ k] == p[k] { k &+= 1 }
                    if k == m { offsets.append(i); i &+= m; continue }
                }
                i &+= 1
            }
        }
        guard !offsets.isEmpty else { return [] }
        let utf8 = compiled.text.utf8
        return offsets.map { pos in
            let lo = utf8.index(utf8.startIndex, offsetBy: pos)
            return lo..<utf8.index(lo, offsetBy: m)
        }
    }

    private static func canFuzzyMatchASCIIBitset(compiled: CompiledText, queryBytes: [UInt8]) -> Bool {
        let n = compiled.tokenCount; let m = queryBytes.count
        let goal: UInt64 = UInt64(1) &<< UInt64(m)
        let litP = compiled.litPtr; let offP = compiled.pyOffPtr
        let lenP = compiled.pyLenPtr; let poolP = compiled.poolPtr

        return queryBytes.withUnsafeBufferPointer { qBuf in
            guard let qP = qBuf.baseAddress else { return false }
            var reachable: UInt64 = 1; var i = 0
            while i < n {
                let lit = litP[i]; let pyLen = Int(lenP[i])
                if lit != 0 {
                    var next = reachable; var bits = reachable
                    while bits != 0 {
                        let j = bits.trailingZeroBitCount; bits &= bits &- 1
                        if qP[j] == lit { next |= UInt64(1) &<< UInt64(j &+ 1) }
                    }
                    reachable = next
                    if (reachable & goal) != 0 { return true }
                } else if pyLen > 0 {
                    let pyOff = Int(offP[i]); let pyFirst = poolP[pyOff]
                    var next = reachable; var bits = reachable
                    while bits != 0 {
                        let j = bits.trailingZeroBitCount; bits &= bits &- 1
                        if qP[j] == pyFirst {
                            let maxLen = min(pyLen, m &- j); var matched = 1
                            while matched < maxLen && qP[j &+ matched] == poolP[pyOff &+ matched] { matched &+= 1 }
                            next |= ((UInt64(1) &<< UInt64(matched)) &- 1) &<< UInt64(j &+ 1)
                        }
                    }
                    reachable = next
                    if (reachable & goal) != 0 { return true }
                }
                i &+= 1
            }
            return false
        }
    }

    private static func canFuzzyMatchGeneralBitset(compiled: CompiledText, queryChars: [Character]) -> Bool {
        let n = compiled.tokenCount; let m = queryChars.count
        let goal: UInt64 = UInt64(1) &<< UInt64(m)
        var reachable: UInt64 = 1
        for i in 0..<n {
            let lit = compiled.litPtr[i]; let pyLen = Int(compiled.pyLenPtr[i]); let pyOff = Int(compiled.pyOffPtr[i])
            let lowerChars = lit == 0 ? compiled.nonASCIITokens[i] : nil
            var next = reachable; var bits = reachable
            while bits != 0 {
                let j = bits.trailingZeroBitCount; bits &= bits &- 1
                let rem = m &- j
                if lit != 0 {
                    if queryChars[j].asciiValue == lit { next |= UInt64(1) &<< UInt64(j &+ 1) }
                } else if let lowerChars, !lowerChars.isEmpty, rem >= lowerChars.count,
                          (0..<lowerChars.count).allSatisfy({ queryChars[j &+ $0] == lowerChars[$0] }) {
                    next |= UInt64(1) &<< UInt64(j &+ lowerChars.count)
                }
                if pyLen > 0 {
                    let maxLen = min(pyLen, rem); var matched = 0
                    while matched < maxLen && queryChars[j &+ matched].asciiValue == compiled.poolPtr[pyOff &+ matched] { matched &+= 1 }
                    if matched > 0 { next |= ((UInt64(1) &<< UInt64(matched)) &- 1) &<< UInt64(j &+ 1) }
                }
            }
            reachable = next
            if (reachable & goal) != 0 { return true }
        }
        return false
    }

    // MARK: - 统一扁平迭代 DP（仅在命中项计算最优高亮范围）

    private static func fuzzyRanges(in compiled: CompiledText, query: PreparedQuery) -> [Range<String.Index>] {
        let n = compiled.tokenCount
        let m = query.isASCII ? query.queryBytes.count : query.queryChars.count
        guard n > 0, m > 0 else { return [] }
        if m < 64 {
            let ok = query.isASCII
                ? canFuzzyMatchASCIIBitset(compiled: compiled, queryBytes: query.queryBytes)
                : canFuzzyMatchGeneralBitset(compiled: compiled, queryChars: query.queryChars)
            if !ok { return [] }
        }

        let impossible = Int.min / 4
        let strideJ = 3; let strideI = (m + 1) * strideJ; let total = (n + 1) * strideI
        let litP = compiled.litPtr; let offP = compiled.pyOffPtr
        let lenP = compiled.pyLenPtr; let boundP = compiled.boundPtr; let poolP = compiled.poolPtr

        return withUnsafeTemporaryAllocation(of: Int.self, capacity: total) { dp in
            withUnsafeTemporaryAllocation(of: Int16.self, capacity: total) { choice in
                dp.initialize(repeating: impossible); choice.initialize(repeating: 0)
                defer { dp.deinitialize(); choice.deinitialize() }
                guard let dpP = dp.baseAddress, let chP = choice.baseAddress else { return [] }

                for i in 0...n {
                    let base = i &* strideI &+ m &* strideJ
                    dpP[base] = 0; dpP[base &+ 1] = 0; dpP[base &+ 2] = 0
                }

                var i = n &- 1
                while i >= 0 {
                    let lit = litP[i]; let pyLen = Int(lenP[i]); let pyOff = Int(offP[i])
                    let lowerChars = (!query.isASCII && lit == 0) ? compiled.nonASCIITokens[i] : nil
                    let baseBonus = 10 &+ (boundP[i] != 0 ? 8 : 0) &+ (i < 64 ? (64 &- i) >> 4 : 0)
                    let rowCur = i &* strideI; let rowNext = (i &+ 1) &* strideI

                    var j = 0
                    while j < m {
                        let remaining = m &- j
                        var litLen = 0
                        var pyPrefix = 0

                        if query.isASCII {
                            let qBytes = query.queryBytes
                            if lit != 0 && qBytes[j] == lit { litLen = 1 }
                            if pyLen > 0 && qBytes[j] == poolP[pyOff] {
                                let maxLen = min(pyLen, remaining); pyPrefix = 1
                                while pyPrefix < maxLen && qBytes[j &+ pyPrefix] == poolP[pyOff &+ pyPrefix] { pyPrefix &+= 1 }
                            }
                        } else {
                            let qChars = query.queryChars
                            if lit != 0 {
                                if qChars[j].asciiValue == lit { litLen = 1 }
                            } else if let lowerChars, !lowerChars.isEmpty, remaining >= lowerChars.count,
                                      (0..<lowerChars.count).allSatisfy({ qChars[j &+ $0] == lowerChars[$0] }) {
                                litLen = lowerChars.count
                            }
                            if pyLen > 0 {
                                let maxLen = min(pyLen, remaining)
                                while pyPrefix < maxLen && qChars[j &+ pyPrefix].asciiValue == poolP[pyOff &+ pyPrefix] { pyPrefix &+= 1 }
                            }
                        }

                        if litLen == 0 && pyPrefix == 0 {
                            let idx = rowCur &+ j &* strideJ; let nxt = rowNext &+ j &* strideJ
                            dpP[idx] = dpP[nxt]
                            let s2 = dpP[nxt &+ 2]
                            let v = s2 > impossible ? (s2 &- 4) : impossible
                            dpP[idx &+ 1] = v; dpP[idx &+ 2] = v
                            j &+= 1
                            continue
                        }

                        var mode = 0
                        while mode < 3 {
                            let idx = rowCur &+ j &* strideJ &+ mode
                            let adjBonus = (mode == 1) ? 28 : 0
                            var bestScore = impossible; var bestChoice: Int16 = 0

                            if litLen > 0 {
                                let rest = dpP[rowNext &+ (j &+ litLen) &* strideJ &+ 1]
                                if rest > impossible {
                                    let cand = rest &+ baseBonus &+ 12 &+ adjBonus
                                    if cand > bestScore { bestScore = cand; bestChoice = Int16(litLen) }
                                }
                            }
                            if pyPrefix > 0 {
                                var len = pyPrefix
                                while len >= 1 {
                                    if len != litLen {
                                        let rest = dpP[rowNext &+ (j &+ len) &* strideJ &+ 1]
                                        if rest > impossible {
                                            let cand = rest &+ baseBonus &+ adjBonus &+ (len == pyLen ? 6 : 0)
                                            if cand > bestScore { bestScore = cand; bestChoice = Int16(len) }
                                        }
                                    }
                                    len &-= 1
                                }
                            }
                            let skipped = dpP[rowNext &+ j &* strideJ &+ (mode == 0 ? 0 : 2)]
                            if skipped > impossible {
                                let cand = skipped &- (mode == 0 ? 0 : 4)
                                if cand > bestScore { bestScore = cand; bestChoice = 0 }
                            }
                            dpP[idx] = bestScore; chP[idx] = bestChoice
                            mode &+= 1
                        }
                        j &+= 1
                    }
                    i &-= 1
                }

                guard dpP[0] > impossible else { return [] }
                var ranges: [Range<String.Index>] = []
                var ri = 0; var rj = 0; var rMode = 0
                while ri < n && rj < m {
                    let step = Int(chP[ri &* strideI &+ rj &* strideJ &+ rMode])
                    if step > 0 {
                        let range = compiled.tokenRanges[ri]
                        if let last = ranges.last, last.upperBound == range.lowerBound {
                            ranges[ranges.count - 1] = last.lowerBound..<range.upperBound
                        } else {
                            ranges.append(range)
                        }
                        rj &+= step; rMode = 1
                    } else {
                        rMode = (rMode == 0) ? 0 : 2
                    }
                    ri &+= 1
                }
                return ranges
            }
        }
    }

    // MARK: - CJK 与拼音查表

    private static func isCJK(_ character: Character) -> Bool {
        guard let scalar = character.unicodeScalars.first else { return false }
        switch scalar.value {
        case 0x4E00...0x9FFF, 0x3400...0x4DBF, 0xF900...0xFAFF: return true
        default: return false
        }
    }

    private static func pinyinBytes(for character: Character) -> [UInt8] {
        guard let scalar = character.unicodeScalars.first else { return [] }
        let key = scalar.value
        cacheLock.lock()
        if let cached = pinyinCache[key] { cacheLock.unlock(); return cached }
        cacheLock.unlock()

        let mutable = NSMutableString(string: String(character)) as CFMutableString
        CFStringTransform(mutable, nil, kCFStringTransformToLatin, false)
        CFStringTransform(mutable, nil, kCFStringTransformStripDiacritics, false)
        var bytes: [UInt8] = []
        for b in (mutable as String).utf8 {
            if (b >= 97 && b <= 122) || (b >= 48 && b <= 57) { bytes.append(b) }
            else if b >= 65 && b <= 90 { bytes.append(b &+ 32) }
        }
        cacheLock.lock()
        pinyinCache[key] = bytes
        cacheLock.unlock()
        return bytes
    }
}
