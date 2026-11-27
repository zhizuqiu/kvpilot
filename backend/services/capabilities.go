package services

import (
	"context"
	"fmt"
	"sync"
	"time"
	"tinyrdm/backend/types"
	redis2 "tinyrdm/backend/utils/redis"

	"github.com/redis/go-redis/v9"
)

// redisCapabilities 是连接建立后探测到的功能能力。
// 版本未知时 Version 为空，后端守卫会放行并依赖服务端错误兜底。
type redisCapabilities struct {
	Version      string `json:"version"`
	Mixed        bool   `json:"mixed,omitempty"`
	ACL          bool   `json:"acl"`
	ACLDryRun    bool   `json:"aclDryRun"`
	MemoryUsage  bool   `json:"memoryUsage"`
	ClientInfo   bool   `json:"clientInfo"`
	ClusterSlots bool   `json:"clusterSlots"`
	MigrateAuth2 bool   `json:"migrateAuth2"`
}

// capabilitiesForVersion 按项目约定的最低版本计算功能能力：
// 核心 2.8+、集群 3.0.6+、ACL 6.0+、ACL DRYRUN 7.0+、MEMORY USAGE 4.0+。
func capabilitiesForVersion(version redis2.Version) redisCapabilities {
	return redisCapabilities{
		Version:      version.Raw,
		ACL:          version.AtLeast(6, 0, 0),
		ACLDryRun:    version.AtLeast(7, 0, 0),
		MemoryUsage:  version.AtLeast(4, 0, 0),
		ClientInfo:   version.AtLeast(6, 2, 0),
		ClusterSlots: version.AtLeast(3, 0, 6),
		MigrateAuth2: version.AtLeast(6, 0, 0),
	}
}

// clusterMinVersion 读取所有主节点的版本并取最低值；集群混合版本时统一按最低版本判断能力。
func (b *browserService) clusterMinVersion(ctx context.Context, cc *redis.ClusterClient, seed string) (redis2.Version, bool) {
	versions := make([]redis2.Version, 0)
	if v := redis2.ParseVersion(seed); !v.IsZero() {
		versions = append(versions, v)
	}
	var mu sync.Mutex
	_ = cc.ForEachMaster(ctx, func(ctx context.Context, node *redis.Client) error {
		subCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		text, err := node.Info(subCtx, "server").Result()
		if err != nil {
			return nil
		}
		info := b.parseInfo(text)
		serverInfo := info["Server"]
		raw := serverInfo["valkey_version"]
		if raw == "" {
			raw = serverInfo["redis_version"]
		}
		v := redis2.ParseVersion(raw)
		if v.IsZero() {
			return nil
		}
		mu.Lock()
		versions = append(versions, v)
		mu.Unlock()
		return nil
	})
	return minVersionOf(versions)
}

// minVersionOf 返回最低版本以及是否存在版本差异；供集群混合版本判断和单元测试使用。
func minVersionOf(versions []redis2.Version) (redis2.Version, bool) {
	if len(versions) == 0 {
		return redis2.Version{}, false
	}
	min := versions[0]
	mixed := false
	for _, v := range versions[1:] {
		if v.Compare(min) != 0 {
			mixed = true
		}
		if v.Compare(min) < 0 {
			min = v
		}
	}
	return min, mixed
}

// checkCapability 在能力已知且不支持时返回统一错误；版本未知时放行，由服务端错误兜底。
func (b *browserService) checkCapability(item *connectionItem, supported bool, feature, required string) (resp types.JSResp, ok bool) {
	if item.capabilities.Version == "" || supported {
		return resp, true
	}
	resp.Msg = fmt.Sprintf("%s requires Redis %s or later (current %s)", feature, required, item.capabilities.Version)
	return resp, false
}

// connectionUsername 读取连接使用的 ACL 用户名；用于判断 MIGRATE 是否需要 AUTH2。
func connectionUsername(client redis.UniversalClient) string {
	switch c := client.(type) {
	case *redis.ClusterClient:
		return c.Options().Username
	case *redis.Client:
		return c.Options().Username
	default:
		return ""
	}
}
