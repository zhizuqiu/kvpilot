package services

import (
	"archive/zip"
	"bytes"
	"io"
	"reflect"
	"testing"

	"tinyrdm/backend/types"

	"gopkg.in/yaml.v3"
)

func TestSelectConnectionsForExportKeepsRequestedConnectionsAndGroups(t *testing.T) {
	// 验证跨分组选择时只保留指定连接，并保留原有顶层顺序和分组结构。
	connections := types.Connections{
		{ConnectionConfig: types.ConnectionConfig{Name: "standalone"}},
		{
			ConnectionConfig: types.ConnectionConfig{Name: "prod"},
			Type:             "group",
			Connections: types.Connections{
				{ConnectionConfig: types.ConnectionConfig{Name: "redis-a"}},
				{ConnectionConfig: types.ConnectionConfig{Name: "redis-b"}},
			},
		},
		{
			ConnectionConfig: types.ConnectionConfig{Name: "staging"},
			Type:             "group",
			Connections: types.Connections{
				{ConnectionConfig: types.ConnectionConfig{Name: "redis-c"}},
			},
		},
	}

	got, err := selectConnectionsForExport(connections, []string{"redis-c", "standalone", "redis-a"})
	if err != nil {
		t.Fatalf("selectConnectionsForExport returned error: %v", err)
	}

	want := types.Connections{
		{ConnectionConfig: types.ConnectionConfig{Name: "standalone"}},
		{
			ConnectionConfig: types.ConnectionConfig{Name: "prod"},
			Type:             "group",
			Connections: types.Connections{
				{ConnectionConfig: types.ConnectionConfig{Name: "redis-a"}},
			},
		},
		{
			ConnectionConfig: types.ConnectionConfig{Name: "staging"},
			Type:             "group",
			Connections: types.Connections{
				{ConnectionConfig: types.ConnectionConfig{Name: "redis-c"}},
			},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("selected connections mismatch\n got: %#v\nwant: %#v", got, want)
	}
}

func TestSelectConnectionsForExportRejectsEmptySelection(t *testing.T) {
	// 验证未勾选任何连接时不会生成空的连接备份。
	_, err := selectConnectionsForExport(types.Connections{
		{ConnectionConfig: types.ConnectionConfig{Name: "redis-a"}},
	}, nil)
	if err == nil {
		t.Fatal("expected an error for an empty selection")
	}
}

func TestSelectConnectionsForExportRejectsUnknownConnection(t *testing.T) {
	// 验证选择列表与当前配置不一致时整体失败，避免静默导出不完整内容。
	_, err := selectConnectionsForExport(types.Connections{
		{ConnectionConfig: types.ConnectionConfig{Name: "redis-a"}},
	}, []string{"redis-a", "missing"})
	if err == nil {
		t.Fatal("expected an error for an unknown connection")
	}
}

func TestSelectConnectionsForExportDeduplicatesNames(t *testing.T) {
	// 验证重复勾选同一连接不会在导出结构中产生重复项。
	connections := types.Connections{
		{ConnectionConfig: types.ConnectionConfig{Name: "redis-a"}},
	}
	got, err := selectConnectionsForExport(connections, []string{"redis-a", "redis-a"})
	if err != nil {
		t.Fatalf("selectConnectionsForExport returned error: %v", err)
	}
	if !reflect.DeepEqual(got, connections) {
		t.Fatalf("selected connections mismatch\n got: %#v\nwant: %#v", got, connections)
	}
}

func TestBuildConnectionsArchiveContainsSelectedYaml(t *testing.T) {
	// 验证导出压缩包包含兼容既有导入流程的 connections.yaml。
	want := types.Connections{
		{
			ConnectionConfig: types.ConnectionConfig{Name: "prod"},
			Type:             "group",
			Connections: types.Connections{
				{ConnectionConfig: types.ConnectionConfig{Name: "redis-a", Addr: "redis.internal"}},
			},
		},
	}

	archive, err := buildConnectionsArchive(want)
	if err != nil {
		t.Fatalf("buildConnectionsArchive returned error: %v", err)
	}
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatalf("open exported archive: %v", err)
	}
	if len(reader.File) != 1 || reader.File[0].Name != exportedConnectionsFilename {
		t.Fatalf("unexpected archive entries: %#v", reader.File)
	}

	file, err := reader.File[0].Open()
	if err != nil {
		t.Fatalf("open YAML entry: %v", err)
	}
	content, err := io.ReadAll(file)
	if err != nil {
		_ = file.Close()
		t.Fatalf("read YAML entry: %v", err)
	}
	if err = file.Close(); err != nil {
		t.Fatalf("close YAML entry: %v", err)
	}

	var got types.Connections
	if err = yaml.Unmarshal(content, &got); err != nil {
		t.Fatalf("parse exported YAML: %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("archived connections mismatch\n got: %#v\nwant: %#v", got, want)
	}
}
