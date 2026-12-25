//go:build linux

package device

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bim-z/countryard/cmd/model"
)

func drives() ([]model.Drive, error) {
	entries, err := os.ReadDir("/sys/block")
	if err != nil {
		return []model.Drive{}, err
	}

	var result []model.Drive
	for _, entry := range entries {
		base := filepath.Join("/sys/block", entry.Name())
		raw, err := os.ReadFile(filepath.Join(base, "removable"))
		if err != nil || strings.TrimSpace(string(raw)) != "1" {
			continue
		}
		size, err := os.ReadFile(filepath.Join(base, "size"))
		if err != nil {
			continue
		}
		sectors, err := strconv.ParseInt(strings.TrimSpace(string(size)), 10, 64)
		if err != nil || sectors <= 0 {
			continue
		}
		id := "/dev/" + entry.Name()
		name := entry.Name()
		if dev, err := os.ReadFile(filepath.Join(base, "device", "model")); err == nil {
			if text := strings.TrimSpace(string(dev)); text != "" {
				name = text
			}
		}
		result = append(result, model.Drive{
			Identifier:  id,
			Name:        name,
			SizeBytes:   sectors * 512,
			IsRemovable: true,
		})
	}
	return result, nil
}
