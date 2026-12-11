package update

import "testing"

func TestParse(t *testing.T) {
	cases := []struct {
		in                  string
		major, minor, patch int
	}{
		{"1.2.3", 1, 2, 3},
		{"v2.0.0", 2, 0, 0},
		{"3", 3, 0, 0},
		{"1.5", 1, 5, 0},
		{"1.2.3.4.5", 1, 2, 3},
		{"", 0, 0, 0},
		{"1.beta.3", 1, 0, 3},
		{"100.200.300", 100, 200, 300},
		{"v1.2.3-beta.1", 1, 2, 3},
		{"1.2.3+build.7", 1, 2, 3},
	}
	for _, c := range cases {
		ma, mi, pa := Parse(c.in)
		if ma != c.major || mi != c.minor || pa != c.patch {
			t.Fatalf("Parse(%q) = %d.%d.%d, want %d.%d.%d", c.in, ma, mi, pa, c.major, c.minor, c.patch)
		}
	}
}

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"1.2.3", "1.2.3", 0},
		{"2.0.0", "1.9.9", 1},
		{"1.9.9", "2.0.0", -1},
		{"1.3.0", "1.2.9", 1},
		{"1.2.3", "1.2.4", -1},
		{"v1.2.0", "v1.2.1", -1},
		{"1.2.0", "v1.2.1", -1},
		{"0.0.0", "0.0.0", 0},
		{"1.0.0", "1.0.0", 0},
		{"1.0.0-alpha", "1.0.0", -1},
		{"1.0.0", "1.0.0-alpha", 1},
		{"1.0.0-alpha", "1.0.0-beta", -1},
		{"1.0.0-alpha.1", "1.0.0-alpha.2", -1},
		{"1.0.0-alpha.2", "1.0.0-alpha.10", -1},
		{"1.0.0-alpha", "1.0.0-alpha.1", -1},
		{"1.0.0-1", "1.0.0-alpha", -1},
		{"1.0.0-rc.1", "1.0.0", -1},
		{"v1.0.0-rc.1+build", "1.0.0-rc.1", 0},
	}
	for _, c := range cases {
		if got := Compare(c.a, c.b); got != c.want {
			t.Fatalf("Compare(%q,%q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}
