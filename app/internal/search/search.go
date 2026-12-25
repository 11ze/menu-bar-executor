// Package search ports Sources/App/CommandSearchMatcher.swift.
//
// Matching order is: case-insensitive contiguous substring, then pinyin
// (full/initials/mixed) and ASCII subsequence matching. Filtering preserves
// input order; there is no relevance re-ordering. The package only matches the
// text passed in — callers are responsible for hidden-command/group filtering.
package search

import (
	"bytes"
	"math/bits"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// Prepared is a pre-compiled query. Parse a query once and reuse it for a
// whole batch of names.
type Prepared struct {
	trimmed      string
	lowerUTF8    []byte
	queryBytes   []byte // ASCII query with whitespace removed
	queryChars   []rune // non-ASCII query with whitespace removed
	isASCII      bool
	asciiMask    uint64
	nonASCIIMask uint64
}

// Prepare trims a raw query and pre-computes the forms used by matching.
func Prepare(raw string) Prepared {
	trimmed := strings.TrimSpace(raw)
	p := Prepared{trimmed: trimmed, isASCII: true}
	if trimmed == "" {
		return p
	}

	var lower []byte
	var fuzzy []byte
	var aMask uint64
	allASCII := true
	lower = make([]byte, 0, len(trimmed))
	fuzzy = make([]byte, 0, len(trimmed))

	for i := 0; i < len(trimmed); i++ {
		b := trimmed[i]
		if b >= 0x80 {
			allASCII = false
			break
		}
		lowerByte := b
		if b >= 'A' && b <= 'Z' {
			lowerByte = b + 32
		}
		lower = append(lower, lowerByte)
		if lowerByte != ' ' && lowerByte != '\t' && lowerByte != '\n' && lowerByte != '\r' {
			fuzzy = append(fuzzy, lowerByte)
			aMask |= asciiBit(lowerByte)
		}
	}

	if allASCII {
		p.lowerUTF8 = lower
		p.queryBytes = fuzzy
		p.asciiMask = aMask
		return p
	}

	lowerStr := strings.ToLower(trimmed)
	p.isASCII = false
	p.lowerUTF8 = []byte(lowerStr)
	p.queryChars = make([]rune, 0, len(lowerStr))
	var nMask uint64
	for _, r := range lowerStr {
		if unicode.IsSpace(r) {
			continue
		}
		p.queryChars = append(p.queryChars, r)
		if r < utf8.RuneSelf {
			aMask |= asciiBit(byte(r))
		} else {
			nMask |= nonASCIIBit(r)
		}
	}
	p.asciiMask = aMask
	p.nonASCIIMask = nMask
	return p
}

// Empty reports whether the trimmed query is empty. An empty query matches
// every name and produces no highlight ranges.
func (p Prepared) Empty() bool { return p.trimmed == "" }

// Matches reports whether text matches the prepared query.
func (p Prepared) Matches(text string) bool {
	if p.Empty() {
		return true
	}
	return matchesCompiled(compiledText(text), p)
}

// Filter returns the indices of names that match q, in input order.
func Filter(names []string, q Prepared) []int {
	if q.Empty() {
		out := make([]int, len(names))
		for i := range names {
			out[i] = i
		}
		return out
	}
	out := make([]int, 0, len(names))
	for i, name := range names {
		if matchesCompiled(compiledText(name), q) {
			out = append(out, i)
		}
	}
	return out
}

// Token is one compiled rune of a name.
type Token struct {
	Lit       byte   // lowercase ASCII byte, 0 for CJK/other
	Rune      rune   // single lowercase non-ASCII rune, 0 otherwise
	Pinyin    string // pinyin bytes, CJK only (slices into static pinyinData)
	Boundary  bool   // token starts a word (separator / uppercase / CJK with pinyin)
	LowerRune []rune // lowercased runes, multi-rune non-ASCII expansions only
	Start     int    // rune index, inclusive
	End       int    // rune index, exclusive
}

// CompiledText is the cached, per-name compiled form.
type CompiledText struct {
	text             string
	lowerUTF8        []byte
	onlyASCIIAndCJK  bool
	literalASCIIMask uint64
	allASCIIMask     uint64
	nonASCIIMask     uint64
	tokens           []Token
}

// Ranges returns the highlight ranges for text as rune-index intervals
// [start, end). An empty query returns nil. Adjacent matched tokens are merged.
func (p Prepared) Ranges(text string) [][2]int {
	if p.Empty() {
		return nil
	}
	c := compiledText(text)

	if c.onlyASCIIAndCJK {
		if p.asciiMask&^c.allASCIIMask != 0 {
			return nil
		}
		if !p.isASCII && p.nonASCIIMask&^c.nonASCIIMask != 0 {
			return nil
		}
		if p.asciiMask&^c.literalASCIIMask == 0 {
			if direct := directRanges(c, p.lowerUTF8); len(direct) > 0 {
				return direct
			}
		}
	} else if direct := caseInsensitiveRanges(text, p.trimmed); len(direct) > 0 {
		return direct
	}

	return fuzzyRanges(c, p)
}

// ---------------------------------------------------------------------------
// Compiled-text cache

const maxCompiledCacheCount = 4096

var compiledCache = struct {
	sync.RWMutex
	m map[string]*CompiledText
}{m: make(map[string]*CompiledText)}

func compiledText(text string) *CompiledText {
	compiledCache.RLock()
	c := compiledCache.m[text]
	compiledCache.RUnlock()
	if c != nil {
		return c
	}

	c = compileText(text)
	compiledCache.Lock()
	if len(compiledCache.m) >= maxCompiledCacheCount {
		compiledCache.m = make(map[string]*CompiledText)
	}
	compiledCache.m[text] = c
	compiledCache.Unlock()
	return c
}

func compileText(text string) *CompiledText {
	c := &CompiledText{
		text:            text,
		lowerUTF8:       make([]byte, 0, len(text)),
		tokens:          make([]Token, 0, utf8.RuneCountInString(text)),
		onlyASCIIAndCJK: true,
	}
	prevWasSeparator := true
	runeIndex := 0

	for _, r := range text {
		tok := Token{Start: runeIndex, End: runeIndex + 1}

		if r < utf8.RuneSelf {
			raw := byte(r)
			lowerByte := raw
			if raw >= 'A' && raw <= 'Z' {
				lowerByte = raw + 32
			}
			tok.Lit = lowerByte
			c.lowerUTF8 = append(c.lowerUTF8, lowerByte)

			bit := asciiBit(lowerByte)
			c.literalASCIIMask |= bit
			c.allASCIIMask |= bit

			tok.Boundary = prevWasSeparator || (raw >= 'A' && raw <= 'Z')
			prevWasSeparator = raw == ' ' || raw == '\t' || raw == '\n' || raw == '\r' ||
				raw == '-' || raw == '_' || raw == '/' || raw == '.'
		} else {
			isCJKChar := isCJK(r)
			if !isCJKChar {
				c.onlyASCIIAndCJK = false
			}

			if isCJKChar {
				c.lowerUTF8 = utf8.AppendRune(c.lowerUTF8, r)
				c.nonASCIIMask |= nonASCIIBit(r)
				tok.Rune = r
			} else {
				lowerStr := strings.ToLower(string(r))
				c.lowerUTF8 = append(c.lowerUTF8, lowerStr...)
				lr := []rune(lowerStr)
				if len(lr) == 1 {
					tok.Rune = lr[0]
				} else {
					tok.LowerRune = lr
				}
				for _, lc := range lr {
					if lc < utf8.RuneSelf {
						bit := asciiBit(byte(lc))
						c.literalASCIIMask |= bit
						c.allASCIIMask |= bit
					} else {
						c.nonASCIIMask |= nonASCIIBit(lc)
					}
				}
			}

			tok.Lit = 0
			if isCJKChar {
				tok.Pinyin = lookupPinyin(r)
			}
			for i := 0; i < len(tok.Pinyin); i++ {
				c.allASCIIMask |= asciiBit(tok.Pinyin[i])
			}
			tok.Boundary = prevWasSeparator || len(tok.Pinyin) > 0 || unicode.IsUpper(r)
			prevWasSeparator = unicode.IsSpace(r)
		}

		c.tokens = append(c.tokens, tok)
		runeIndex++
	}
	return c
}

// ---------------------------------------------------------------------------
// Bit helpers

func asciiBit(lowerByte byte) uint64 {
	if lowerByte >= 'a' && lowerByte <= 'z' {
		return uint64(1) << uint(lowerByte-'a')
	}
	if lowerByte >= '0' && lowerByte <= '9' {
		return uint64(1) << uint(26+(lowerByte-'0'))
	}
	return uint64(1) << uint(36+(lowerByte&15))
}

func nonASCIIBit(scalar rune) uint64 {
	return uint64(1) << uint((uint32(scalar)*2654435761)>>26)
}

// ---------------------------------------------------------------------------
// Boolean matching

func matchesCompiled(c *CompiledText, q Prepared) bool {
	if c.onlyASCIIAndCJK {
		if q.asciiMask&^c.allASCIIMask != 0 {
			return false
		}
		if !q.isASCII && q.nonASCIIMask&^c.nonASCIIMask != 0 {
			return false
		}
		if q.asciiMask&^c.literalASCIIMask == 0 && bytes.Contains(c.lowerUTF8, q.lowerUTF8) {
			return true
		}
	} else if bytes.Contains(c.lowerUTF8, q.lowerUTF8) {
		return true
	}

	m := len(q.queryBytes)
	if !q.isASCII {
		m = len(q.queryChars)
	}
	if m == 0 || len(c.tokens) == 0 {
		return false
	}
	if m < 64 {
		if q.isASCII {
			return canFuzzyMatchASCIIBitset(c, q.queryBytes)
		}
		return canFuzzyMatchGeneralBitset(c, q.queryChars)
	}
	return len(fuzzyRanges(c, q)) > 0
}

func canFuzzyMatchASCIIBitset(c *CompiledText, queryBytes []byte) bool {
	n := len(c.tokens)
	m := len(queryBytes)
	goal := uint64(1) << uint(m)
	reachable := uint64(1)

	for i := 0; i < n; i++ {
		t := &c.tokens[i]
		switch {
		case t.Lit != 0:
			next := reachable
			live := reachable
			for live != 0 {
				j := bits.TrailingZeros64(live)
				live &= live - 1
				if queryBytes[j] == t.Lit {
					next |= uint64(1) << uint(j+1)
				}
			}
			reachable = next
			if reachable&goal != 0 {
				return true
			}
		case len(t.Pinyin) > 0:
			py := t.Pinyin
			next := reachable
			live := reachable
			for live != 0 {
				j := bits.TrailingZeros64(live)
				live &= live - 1
				if queryBytes[j] != py[0] {
					continue
				}
				maxLen := len(py)
				if m-j < maxLen {
					maxLen = m - j
				}
				matched := 1
				for matched < maxLen && queryBytes[j+matched] == py[matched] {
					matched++
				}
				next |= ((uint64(1) << uint(matched)) - 1) << uint(j+1)
			}
			reachable = next
			if reachable&goal != 0 {
				return true
			}
		}
	}
	return false
}

func canFuzzyMatchGeneralBitset(c *CompiledText, queryChars []rune) bool {
	n := len(c.tokens)
	m := len(queryChars)
	goal := uint64(1) << uint(m)
	reachable := uint64(1)

	for i := 0; i < n; i++ {
		t := &c.tokens[i]
		next := reachable
		live := reachable
		for live != 0 {
			j := bits.TrailingZeros64(live)
			live &= live - 1
			rem := m - j

			if t.Lit != 0 {
				if queryChars[j] < utf8.RuneSelf && byte(queryChars[j]) == t.Lit {
					next |= uint64(1) << uint(j+1)
				}
			} else if t.Rune != 0 {
				if queryChars[j] == t.Rune {
					next |= uint64(1) << uint(j+1)
				}
			} else if lr := t.LowerRune; len(lr) > 0 && rem >= len(lr) {
				ok := true
				for k, lc := range lr {
					if queryChars[j+k] != lc {
						ok = false
						break
					}
				}
				if ok {
					next |= uint64(1) << uint(j+len(lr))
				}
			}

			if len(t.Pinyin) > 0 {
				py := t.Pinyin
				maxLen := len(py)
				if rem < maxLen {
					maxLen = rem
				}
				matched := 0
				for matched < maxLen && queryChars[j+matched] < utf8.RuneSelf &&
					byte(queryChars[j+matched]) == py[matched] {
					matched++
				}
				if matched > 0 {
					next |= ((uint64(1) << uint(matched)) - 1) << uint(j+1)
				}
			}
		}
		reachable = next
		if reachable&goal != 0 {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Direct (contiguous substring) ranges

func directRanges(c *CompiledText, needle []byte) [][2]int {
	n := len(c.lowerUTF8)
	m := len(needle)
	if m == 0 || m > n {
		return nil
	}

	// Only called for ASCII+CJK text, where lowerUTF8 and text have identical
	// UTF-8 byte layout, so we count runes incrementally with zero map allocations.
	needleRunes := utf8.RuneCount(needle)
	var ranges [][2]int
	pos := 0
	prevByte := 0
	prevRune := 0
	limit := n - m
	for pos <= limit {
		rel := bytes.Index(c.lowerUTF8[pos:], needle)
		if rel < 0 {
			break
		}
		start := pos + rel
		end := start + m
		startRune := prevRune + utf8.RuneCount(c.lowerUTF8[prevByte:start])
		endRune := startRune + needleRunes
		ranges = append(ranges, [2]int{startRune, endRune})
		prevByte = end
		prevRune = endRune
		pos = end
	}
	return ranges
}

// caseInsensitiveRanges returns every non-overlapping case-insensitive
// occurrence, as rune-index intervals.
func caseInsensitiveRanges(text, query string) [][2]int {
	q := []rune(query)
	if len(q) == 0 {
		return nil
	}
	t := []rune(text)
	var out [][2]int
	for i := 0; i+len(q) <= len(t); {
		ok := true
		for k := range q {
			if !runeEqualFold(t[i+k], q[k]) {
				ok = false
				break
			}
		}
		if ok {
			out = append(out, [2]int{i, i + len(q)})
			i += len(q)
		} else {
			i++
		}
	}
	return out
}

func runeEqualFold(a, b rune) bool {
	if a == b {
		return true
	}
	if unicode.ToLower(a) == unicode.ToLower(b) {
		return true
	}
	for r := unicode.SimpleFold(a); r != a; r = unicode.SimpleFold(r) {
		if r == b {
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------------------
// Scored DP used only for highlight ranges (never for filtering)

const impossibleScore = -1 << 60

func fuzzyRanges(c *CompiledText, q Prepared) [][2]int {
	n := len(c.tokens)
	m := len(q.queryBytes)
	if !q.isASCII {
		m = len(q.queryChars)
	}
	if n == 0 || m == 0 {
		return nil
	}
	if m < 64 {
		ok := false
		if q.isASCII {
			ok = canFuzzyMatchASCIIBitset(c, q.queryBytes)
		} else {
			ok = canFuzzyMatchGeneralBitset(c, q.queryChars)
		}
		if !ok {
			return nil
		}
	}

	const strideJ = 3
	strideI := (m + 1) * strideJ
	total := (n + 1) * strideI

	var dpStack [512]int
	var choiceStack [512]int16
	var dp []int
	var choice []int16
	if total <= len(dpStack) {
		dp = dpStack[:total]
		choice = choiceStack[:total]
	} else {
		dp = make([]int, total)
		choice = make([]int16, total)
	}
	for i := range dp {
		dp[i] = impossibleScore
	}
	for i := 0; i <= n; i++ {
		base := i*strideI + m*strideJ
		dp[base] = 0
		dp[base+1] = 0
		dp[base+2] = 0
	}

	for i := n - 1; i >= 0; i-- {
		t := &c.tokens[i]
		lit := t.Lit
		pyLen := len(t.Pinyin)
		baseBonus := 10
		if t.Boundary {
			baseBonus += 8
		}
		if i < 64 {
			baseBonus += (64 - i) >> 4
		}
		rowCur := i * strideI
		rowNext := (i + 1) * strideI

		for j := 0; j < m; j++ {
			remaining := m - j
			litLen := 0
			pyPrefix := 0

			if q.isASCII {
				qb := q.queryBytes
				if lit != 0 && qb[j] == lit {
					litLen = 1
				}
				if pyLen > 0 && qb[j] == t.Pinyin[0] {
					maxLen := pyLen
					if remaining < maxLen {
						maxLen = remaining
					}
					pyPrefix = 1
					for pyPrefix < maxLen && qb[j+pyPrefix] == t.Pinyin[pyPrefix] {
						pyPrefix++
					}
				}
			} else {
				qc := q.queryChars
				if lit != 0 {
					if qc[j] < utf8.RuneSelf && byte(qc[j]) == lit {
						litLen = 1
					}
				} else if t.Rune != 0 {
					if qc[j] == t.Rune {
						litLen = 1
					}
				} else if lr := t.LowerRune; len(lr) > 0 && remaining >= len(lr) {
					ok := true
					for k := 0; k < len(lr); k++ {
						if qc[j+k] != lr[k] {
							ok = false
							break
						}
					}
					if ok {
						litLen = len(lr)
					}
				}
				if pyLen > 0 {
					maxLen := pyLen
					if remaining < maxLen {
						maxLen = remaining
					}
					for pyPrefix < maxLen && qc[j+pyPrefix] < utf8.RuneSelf &&
						byte(qc[j+pyPrefix]) == t.Pinyin[pyPrefix] {
						pyPrefix++
					}
				}
			}

			if litLen == 0 && pyPrefix == 0 {
				idx := rowCur + j*strideJ
				nxt := rowNext + j*strideJ
				dp[idx] = dp[nxt]
				v := impossibleScore
				if s2 := dp[nxt+2]; s2 > impossibleScore {
					v = s2 - 4
				}
				dp[idx+1] = v
				dp[idx+2] = v
				continue
			}

			for mode := 0; mode < 3; mode++ {
				idx := rowCur + j*strideJ + mode
				adjBonus := 0
				if mode == 1 {
					adjBonus = 28
				}
				bestScore := impossibleScore
				var bestChoice int16

				if litLen > 0 {
					rest := dp[rowNext+(j+litLen)*strideJ+1]
					if rest > impossibleScore {
						cand := rest + baseBonus + 12 + adjBonus
						if cand > bestScore {
							bestScore = cand
							bestChoice = int16(litLen)
						}
					}
				}
				if pyPrefix > 0 {
					for l := pyPrefix; l >= 1; l-- {
						if l == litLen {
							continue
						}
						rest := dp[rowNext+(j+l)*strideJ+1]
						if rest > impossibleScore {
							cand := rest + baseBonus + adjBonus
							if l == pyLen {
								cand += 6
							}
							if cand > bestScore {
								bestScore = cand
								bestChoice = int16(l)
							}
						}
					}
				}

				skipped := dp[rowNext+j*strideJ]
				if mode != 0 {
					skipped = dp[rowNext+j*strideJ+2]
				}
				if skipped > impossibleScore {
					cand := skipped
					if mode != 0 {
						cand -= 4
					}
					if cand > bestScore {
						bestScore = cand
						bestChoice = 0
					}
				}

				dp[idx] = bestScore
				choice[idx] = bestChoice
			}
		}
	}

	if dp[0] <= impossibleScore {
		return nil
	}

	var ranges [][2]int
	ri, rj, rMode := 0, 0, 0
	for ri < n && rj < m {
		step := int(choice[ri*strideI+rj*strideJ+rMode])
		if step > 0 {
			r := [2]int{c.tokens[ri].Start, c.tokens[ri].End}
			if len(ranges) > 0 && ranges[len(ranges)-1][1] == r[0] {
				ranges[len(ranges)-1][1] = r[1]
			} else {
				ranges = append(ranges, r)
			}
			rj += step
			rMode = 1
		} else if rMode != 0 {
			rMode = 2
		}
		ri++
	}
	return ranges
}

// ---------------------------------------------------------------------------
// CJK

func isCJK(r rune) bool {
	switch {
	case r >= 0x4E00 && r <= 0x9FFF,
		r >= 0x3400 && r <= 0x4DBF,
		r >= 0xF900 && r <= 0xFAFF:
		return true
	default:
		return false
	}
}
