package redis

import (
	"strconv"
	"strings"
)

// Version 表示 Redis 兼容服务的版本号，允许只包含主/次版本。
type Version struct {
	Major int
	Minor int
	Patch int
	Raw   string
}

// ParseVersion 解析 "7.2.14"、"v6.0"、"8.0.0-rc1" 这类版本字符串。
// 无法解析时返回零值，调用方应按“能力未知”处理。
func ParseVersion(raw string) Version {
	v := Version{Raw: strings.TrimSpace(raw)}
	s := strings.TrimPrefix(v.Raw, "v")
	if idx := strings.IndexAny(s, "-+ "); idx >= 0 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	nums := [3]int{}
	for i := 0; i < len(parts) && i < len(nums); i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil || n < 0 {
			return Version{}
		}
		nums[i] = n
	}
	v.Major, v.Minor, v.Patch = nums[0], nums[1], nums[2]
	return v
}

// IsZero 表示版本未知。
func (v Version) IsZero() bool {
	return v.Major == 0 && v.Minor == 0 && v.Patch == 0
}

// AtLeast 判断版本是否不低于指定版本。
func (v Version) AtLeast(major, minor, patch int) bool {
	if v.Major != major {
		return v.Major > major
	}
	if v.Minor != minor {
		return v.Minor > minor
	}
	return v.Patch >= patch
}

// Compare 返回 -1/0/1。
func (v Version) Compare(other Version) int {
	if v.Major != other.Major {
		if v.Major < other.Major {
			return -1
		}
		return 1
	}
	if v.Minor != other.Minor {
		if v.Minor < other.Minor {
			return -1
		}
		return 1
	}
	if v.Patch != other.Patch {
		if v.Patch < other.Patch {
			return -1
		}
		return 1
	}
	return 0
}

// MinVersion 返回更低的版本。
func MinVersion(a, b Version) Version {
	if a.Compare(b) <= 0 {
		return a
	}
	return b
}
