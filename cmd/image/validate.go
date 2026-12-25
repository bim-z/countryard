package image

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/bim-z/countryard/cmd/model"
)

const signature = 0x8001

// Validate checks that path is a readable isohybrid image.
func Validate(path string) (model.Image, error) {
	src, err := os.Open(path)
	if err != nil {
		return model.Image{}, fmt.Errorf("cannot read image %q: %w", path, err)
	}
	defer src.Close()

	info, err := src.Stat()
	if err != nil {
		return model.Image{}, fmt.Errorf("cannot read image %q: %w", path, err)
	}
	if info.IsDir() {
		return model.Image{}, fmt.Errorf("%q is a folder, not an image file", path)
	}
	if info.Size() <= 0 {
		return model.Image{}, errors.New("the selected image is empty")
	}

	mbr := make([]byte, 512)
	if _, err := io.ReadFull(src, mbr); err != nil {
		return model.Image{}, fmt.Errorf("cannot read the start of the image: %w", err)
	}
	if mbr[510] != 0x55 || mbr[511] != 0xAA {
		return model.Image{}, errors.New("this image is not a supported isohybrid image (missing master boot record)")
	}

	iso := make([]byte, 5)
	if _, err := src.ReadAt(iso, signature); err != nil {
		return model.Image{}, fmt.Errorf("cannot read the ISO signature: %w", err)
	}
	if string(iso) != "CD001" {
		return model.Image{}, errors.New("this image is not a supported isohybrid image (missing ISO 9660 signature)")
	}

	return model.Image{Path: path, SizeBytes: info.Size(), IsohybridValid: true}, nil
}
