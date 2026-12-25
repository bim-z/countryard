package device

import "github.com/bim-z/countryard/cmd/model"

// List returns only removable drives; system disks are never included.
func List() ([]model.Drive, error) {
	return drives()
}
