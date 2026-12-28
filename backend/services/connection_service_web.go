//go:build web

package services

import (
	"bytes"
	"io"
	"os"
	"path"
	"time"
	"tinyrdm/backend/consts"
	"tinyrdm/backend/types"

	"github.com/klauspost/compress/zip"
	"github.com/vrischmann/userdir"
)

// ExportConnectionsToBytes exports selected connections as zip bytes for web download.
func (c *connectionService) ExportConnectionsToBytes(names []string) ([]byte, string, error) {
	filename := "connections_" + time.Now().Format("20060102150405") + ".zip"
	data, err := c.exportConnectionsArchive(names)
	if err != nil {
		return nil, "", err
	}
	return data, filename, nil
}

// ImportConnectionsFromBytes imports connections from uploaded zip bytes
func (c *connectionService) ImportConnectionsFromBytes(data []byte) (resp types.JSResp) {
	const connectionFilename = "connections.yaml"

	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		resp.Msg = "invalid zip file"
		return
	}

	var file *zip.File
	for _, f := range reader.File {
		if f.Name == connectionFilename {
			file = f
			break
		}
	}

	if file == nil {
		resp.Msg = "connections.yaml not found in zip"
		return
	}

	zippedFile, err := file.Open()
	if err != nil {
		resp.Msg = "failed to read zip content"
		return
	}
	defer zippedFile.Close()

	outputFile, err := os.Create(path.Join(userdir.GetConfigHome(), consts.APP_DATA_FOLDER, connectionFilename))
	if err != nil {
		resp.Msg = "failed to save connections"
		return
	}
	defer outputFile.Close()

	if _, err = io.Copy(outputFile, zippedFile); err != nil {
		resp.Msg = "failed to write connections"
		return
	}

	resp.Success = true
	return
}
