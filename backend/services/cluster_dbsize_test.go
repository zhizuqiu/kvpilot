package services

import (
	"errors"
	"testing"
)

func TestSummarizeClusterDBSizesReturnsExactTotalWhenEveryMasterResponds(t *testing.T) {
	// 验证所有主节点都响应时，初始数据库列表可使用完整的键总数。
	got, complete := summarizeClusterDBSizes([]clusterDBSizeResult{
		{keys: 40},
		{keys: 60},
	}, nil)
	if !complete || got != 100 {
		t.Fatalf("summary = (%d, %v), want (100, true)", got, complete)
	}
}

func TestSummarizeClusterDBSizesMarksCountUnknownWhenAnyMasterFails(t *testing.T) {
	// 验证部分主节点不可达时不把部分数量当成完整总数。
	got, complete := summarizeClusterDBSizes([]clusterDBSizeResult{
		{keys: 40},
		{err: errors.New("node timeout")},
		{keys: 60},
	}, nil)
	if complete || got != -1 {
		t.Fatalf("summary = (%d, %v), want (-1, false)", got, complete)
	}
}

func TestSummarizeClusterDBSizesMarksCountUnknownWhenMasterDiscoveryFails(t *testing.T) {
	// 验证主节点枚举失败时，即使拿到局部结果也不能标记为完整。
	got, complete := summarizeClusterDBSizes([]clusterDBSizeResult{{keys: 40}}, errors.New("cluster state unavailable"))
	if complete || got != -1 {
		t.Fatalf("summary = (%d, %v), want (-1, false)", got, complete)
	}
}
