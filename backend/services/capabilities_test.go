package services

import "testing"
import redis2 "tinyrdm/backend/utils/redis"

// 验证功能能力按约定的最低版本计算：核心 2.8+、集群 3.0.6+、ACL 6.0+、DRYRUN 7.0+。
func TestCapabilitiesForVersion(t *testing.T) {
	cases := []struct {
		version      string
		acl          bool
		aclDryRun    bool
		memoryUsage  bool
		clientInfo   bool
		clusterSlots bool
		migrateAuth2 bool
	}{
		{"2.8.0", false, false, false, false, false, false},
		{"3.0.5", false, false, false, false, false, false},
		{"3.0.6", false, false, false, false, true, false},
		{"4.0.0", false, false, true, false, true, false},
		{"5.0.14", false, false, true, false, true, false},
		{"6.0.0", true, false, true, false, true, true},
		{"6.2.6", true, false, true, true, true, true},
		{"7.0.0", true, true, true, true, true, true},
		{"7.2.14", true, true, true, true, true, true},
		{"", false, false, false, false, false, false},
	}
	for _, c := range cases {
		got := capabilitiesForVersion(redis2.ParseVersion(c.version))
		if got.ACL != c.acl || got.ACLDryRun != c.aclDryRun || got.MemoryUsage != c.memoryUsage ||
			got.ClientInfo != c.clientInfo || got.ClusterSlots != c.clusterSlots || got.MigrateAuth2 != c.migrateAuth2 {
			t.Fatalf("capabilitiesForVersion(%q) = %+v, want %+v", c.version, got, c)
		}
	}
}

// 验证零版本返回空 Version，调用方据此走“能力未知，依赖服务端错误”的分支。
func TestCapabilitiesUnknownVersion(t *testing.T) {
	got := capabilitiesForVersion(redis2.Version{})
	if got.Version != "" {
		t.Fatalf("unknown version should have empty Version, got %q", got.Version)
	}
}

// 验证混合版本取最低版本作为统一能力基准。
func TestMinVersionOf(t *testing.T) {
	min, mixed := minVersionOf([]redis2.Version{
		redis2.ParseVersion("7.2.14"),
		redis2.ParseVersion("6.0.9"),
		redis2.ParseVersion("7.0.0"),
	})
	if min.Raw != "6.0.9" || !mixed {
		t.Fatalf("min=%q mixed=%v, want 6.0.9 true", min.Raw, mixed)
	}

	min, mixed = minVersionOf([]redis2.Version{
		redis2.ParseVersion("7.2.14"),
		redis2.ParseVersion("7.2.14"),
	})
	if min.Raw != "7.2.14" || mixed {
		t.Fatalf("min=%q mixed=%v, want 7.2.14 false", min.Raw, mixed)
	}
}
