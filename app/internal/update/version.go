// Package update 移植旧版 UpdateInfo 的版本解析与比较，以及更新检查的共享规则。
//
// 旧实现：Sources/App/UpdateInfo.swift、Sources/App/StringExtensions.swift。
package update

import "strings"

// Clean 去掉前导 v/V，对应旧版 cleanVersionString。
func Clean(v string) string {
	if strings.HasPrefix(v, "v") || strings.HasPrefix(v, "V") {
		return v[1:]
	}
	return v
}

type components struct {
	major, minor, patch int
}

// Parse 解析 "1.2.3"、"v1.2.3"、"1.2.3-beta.1"；非法段按 0。
func Parse(v string) (major, minor, patch int) {
	p := parseComponents(v)
	return p.major, p.minor, p.patch
}

func parseComponents(v string) components {
	v = strings.TrimSpace(Clean(v))
	if i := strings.Index(v, "+"); i >= 0 {
		v = v[:i]
	}
	if i := strings.Index(v, "-"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	at := func(i int) int {
		if i >= len(parts) {
			return 0
		}
		n := 0
		neg := false
		s := parts[i]
		if s == "" {
			return 0
		}
		for j, r := range s {
			if j == 0 && (r == '+' || r == '-') {
				neg = r == '-'
				continue
			}
			if r < '0' || r > '9' {
				return 0
			}
			n = n*10 + int(r-'0')
		}
		if neg {
			n = -n
		}
		return n
	}
	return components{major: at(0), minor: at(1), patch: at(2)}
}

// Compare 比较两个版本，返回 -1（a<b）、0（相等）、1（a>b）。
// 预发布规则与旧版一致：1.0.0-alpha < 1.0.0；数字段小于字母段；前缀相同则短者小。
func Compare(a, b string) int {
	pa, pb := parseComponents(a), parseComponents(b)
	if pa.major != pb.major {
		return cmpInt(pa.major, pb.major)
	}
	if pa.minor != pb.minor {
		return cmpInt(pa.minor, pb.minor)
	}
	if pa.patch != pb.patch {
		return cmpInt(pa.patch, pb.patch)
	}
	preA, hasA := prereleaseOf(a)
	preB, hasB := prereleaseOf(b)
	switch {
	case !hasA && !hasB:
		return 0
	case !hasA && hasB:
		return 1
	case hasA && !hasB:
		return -1
	}
	idsA := strings.Split(preA, ".")
	idsB := strings.Split(preB, ".")
	n := len(idsA)
	if len(idsB) < n {
		n = len(idsB)
	}
	for i := 0; i < n; i++ {
		s1, s2 := idsA[i], idsB[i]
		if s1 == s2 {
			continue
		}
		n1, ok1 := atoiOK(s1)
		n2, ok2 := atoiOK(s2)
		switch {
		case ok1 && ok2:
			return cmpInt(n1, n2)
		case ok1 && !ok2:
			return -1
		case !ok1 && ok2:
			return 1
		default:
			return cmpString(s1, s2)
		}
	}
	return cmpInt(len(idsA), len(idsB))
}

func prereleaseOf(v string) (string, bool) {
	v = strings.TrimSpace(Clean(v))
	if i := strings.Index(v, "+"); i >= 0 {
		v = v[:i]
	}
	if i := strings.Index(v, "-"); i >= 0 {
		return v[i+1:], true
	}
	return "", false
}

func atoiOK(s string) (int, bool) {
	if s == "" {
		return 0, false
	}
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, false
		}
		n = n*10 + int(r-'0')
	}
	return n, true
}

func cmpInt(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func cmpString(a, b string) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}
