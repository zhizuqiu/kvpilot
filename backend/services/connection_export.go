package services

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"tinyrdm/backend/types"

	"github.com/klauspost/compress/zip"
	"gopkg.in/yaml.v3"
)

const exportedConnectionsFilename = "connections.yaml"

func selectConnectionsForExport(connections types.Connections, names []string) (types.Connections, error) {
	wanted := make(map[string]struct{}, len(names))
	for _, name := range names {
		if name != "" {
			wanted[name] = struct{}{}
		}
	}
	if len(wanted) == 0 {
		return nil, errors.New("select at least one connection to export")
	}

	found := make(map[string]struct{}, len(wanted))
	var filter func(types.Connections) types.Connections
	filter = func(items types.Connections) types.Connections {
		selected := make(types.Connections, 0, len(items))
		for _, item := range items {
			if item.Type == "group" {
				children := filter(item.Connections)
				if len(children) > 0 {
					item.Connections = children
					selected = append(selected, item)
				}
				continue
			}
			if _, ok := wanted[item.Name]; ok {
				found[item.Name] = struct{}{}
				selected = append(selected, item)
			}
		}
		return selected
	}

	selected := filter(connections)
	for _, name := range names {
		if _, ok := wanted[name]; !ok {
			continue
		}
		if _, ok := found[name]; !ok {
			return nil, fmt.Errorf("connection %q not found", name)
		}
	}
	return selected, nil
}

func (c *connectionService) exportConnectionsArchive(names []string) ([]byte, error) {
	selected, err := selectConnectionsForExport(c.conns.GetConnections(), names)
	if err != nil {
		return nil, err
	}
	return buildConnectionsArchive(selected)
}

func buildConnectionsArchive(connections types.Connections) ([]byte, error) {
	content, err := yaml.Marshal(connections)
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	zipWriter := zip.NewWriter(&buffer)
	entry, err := zipWriter.CreateHeader(&zip.FileHeader{
		Name:   exportedConnectionsFilename,
		Method: zip.Deflate,
	})
	if err != nil {
		_ = zipWriter.Close()
		return nil, err
	}
	if _, err = io.Copy(entry, bytes.NewReader(content)); err != nil {
		_ = zipWriter.Close()
		return nil, err
	}
	if err = zipWriter.Close(); err != nil {
		return nil, err
	}
	return buffer.Bytes(), nil
}
