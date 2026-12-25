//go:build windows

package device

import (
	"encoding/json"
	"os/exec"
	"strings"

	"github.com/bim-z/countryard/cmd/model"
)

type windrive struct {
	DeviceID string `json:"DeviceID"`
	Model    string `json:"Model"`
	Size     int64  `json:"Size"`
}

func drives() ([]model.Drive, error) {
	command := `Get-CimInstance Win32_DiskDrive | Where-Object { $_.MediaType -eq 'Removable Media' } | Select-Object DeviceID, Model, Size | ConvertTo-Json`
	output, err := exec.Command("powershell", "-NoProfile", "-Command", command).Output()
	if err != nil {
		return []model.Drive{}, err
	}
	text := strings.TrimSpace(string(output))
	if text == "" {
		return []model.Drive{}, nil
	}

	var raw []windrive
	if strings.HasPrefix(text, "{") {
		var one windrive
		if err := json.Unmarshal([]byte(text), &one); err != nil {
			return []model.Drive{}, err
		}
		raw = []windrive{one}
	} else if err := json.Unmarshal([]byte(text), &raw); err != nil {
		return []model.Drive{}, err
	}

	var result []model.Drive
	for _, item := range raw {
		if item.Size <= 0 {
			continue
		}
		result = append(result, model.Drive{
			Identifier:  item.DeviceID,
			Name:        strings.TrimSpace(item.Model),
			SizeBytes:   item.Size,
			IsRemovable: true,
		})
	}
	return result, nil
}
