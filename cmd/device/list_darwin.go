//go:build darwin

package device

import (
	"encoding/xml"
	"os/exec"
	"strconv"
	"strings"

	"github.com/bim-z/countryard/cmd/model"
)

type node struct {
	XMLName  xml.Name
	Children []node `xml:",any"`
	Value    string `xml:",chardata"`
}

func whole(id string) bool {
	num := strings.TrimPrefix(id, "disk")
	if num == "" || num == id {
		return false
	}
	for _, ch := range num {
		if ch < '0' || ch > '9' {
			return false
		}
	}
	return true
}

func next(nodes []node, key string) (node, bool) {
	for i, item := range nodes {
		if item.XMLName.Local == "key" && strings.TrimSpace(item.Value) == key && i+1 < len(nodes) {
			return nodes[i+1], true
		}
	}
	return node{}, false
}

func drives() ([]model.Drive, error) {
	output, err := exec.Command("diskutil", "list", "-plist").Output()
	if err != nil {
		return []model.Drive{}, err
	}
	var root node
	if err := xml.Unmarshal(output, &root); err != nil {
		return []model.Drive{}, err
	}
	disks, ok := next(root.Children, "AllDisksAndPartitions")
	if !ok {
		return []model.Drive{}, nil
	}

	var result []model.Drive
	for _, item := range disks.Children {
		if item.XMLName.Local != "dict" {
			continue
		}
		internal, ok := next(item.Children, "Internal")
		if !ok || internal.XMLName.Local != "false" {
			continue
		}
		id, ok := next(item.Children, "DeviceIdentifier")
		if !ok || !whole(strings.TrimSpace(id.Value)) {
			continue
		}
		disk := strings.TrimSpace(id.Value)
		size, ok := next(item.Children, "Size")
		if !ok {
			continue
		}
		bytes, err := strconv.ParseInt(strings.TrimSpace(size.Value), 10, 64)
		if err != nil || bytes <= 0 {
			continue
		}
		name := disk
		if media, ok := next(item.Children, "MediaName"); ok && strings.TrimSpace(media.Value) != "" {
			name = strings.TrimSpace(media.Value)
		}
		result = append(result, model.Drive{
			Identifier:  "/dev/r" + disk,
			Name:        name,
			SizeBytes:   bytes,
			IsRemovable: true,
		})
	}
	return result, nil
}
