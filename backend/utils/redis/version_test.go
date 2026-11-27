package redis

import "testing"

// 验证常见版本字符串都能解析，且后缀不会影响主版本判断。
func TestParseVersion(t *testing.T) {
	cases := []struct {
		raw                  string
		major, minor, patch int
	}{
		{"7.2.14", 7, 2, 14},
		{"6.0", 6, 0, 0},
		{"v5.0.14", 5, 0, 14},
		{"8.0.0-rc1", 8, 0, 0},
		{"7.2.14-alpine", 7, 2, 14},
		{"255.255.255", 255, 255, 255},
	}
	for _, c := range cases {
		v := ParseVersion(c.raw)
		if v.Major != c.major || v.Minor != c.minor || v.Patch != c.patch {
			t.Fatalf("ParseVersion(%q) = %+v, want %d.%d.%d", c.raw, v, c.major, c.minor, c.patch)
		}
	}
}

// 验证无法解析的版本返回零值，调用方可以据此判断能力未知。
func TestParseVersionInvalid(t *testing.T) {
	for _, raw := range []string{"", "unknown", "7.x.1", "-1.2.3"} {
		if v := ParseVersion(raw); !v.IsZero() {
			t.Fatalf("ParseVersion(%q) = %+v, want zero", raw, v)
		}
	}
}

func TestVersionAtLeast(t *testing.T) {
	cases := []struct {
		raw                  string
		major, minor, patch int
		want                 bool
	}{
		{"7.2.14", 6, 0, 0, true},
		{"6.0.0", 6, 0, 0, true},
		{"5.0.14", 6, 0, 0, false},
		{"3.0.5", 3, 0, 6, false},
		{"3.0.6", 3, 0, 6, true},
		{"7.0.0", 7, 0, 0, true},
		{"6.2.6", 6, 2, 0, true},
		{"6.1.9", 6, 2, 0, false},
	}
	for _, c := range cases {
		if got := ParseVersion(c.raw).AtLeast(c.major, c.minor, c.patch); got != c.want {
			t.Fatalf("%s.AtLeast(%d.%d.%d) = %v, want %v", c.raw, c.major, c.minor, c.patch, got, c.want)
		}
	}
}

func TestMinVersion(t *testing.T) {
	a := ParseVersion("7.2.14")
	b := ParseVersion("6.0.9")
	if got := MinVersion(a, b); got.Raw != "6.0.9" {
		t.Fatalf("MinVersion = %+v, want 6.0.9", got)
	}
}
