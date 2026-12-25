package flash_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/bim-z/countryard/cmd/flash"
	"github.com/bim-z/countryard/cmd/image"
	"github.com/bim-z/countryard/cmd/model"
)

func isohybrid(t *testing.T, ok bool) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.iso")
	data := make([]byte, 0x8006)
	if ok {
		data[510] = 0x55
		data[511] = 0xAA
		copy(data[0x8001:], "CD001")
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestValidateIsohybrid(t *testing.T) {
	if _, err := image.Validate(isohybrid(t, true)); err != nil {
		t.Fatalf("valid isohybrid rejected: %v", err)
	}
	if _, err := image.Validate(isohybrid(t, false)); err == nil {
		t.Fatal("non-isohybrid image was accepted")
	}
}

func TestRunRequiresConfirmationAndRemovableTarget(t *testing.T) {
	img, err := image.Validate(isohybrid(t, true))
	if err != nil {
		t.Fatal(err)
	}
	target := model.Drive{Identifier: filepath.Join(t.TempDir(), "missing"), SizeBytes: img.SizeBytes}
	job := model.Job{Image: img, Target: target, State: model.AwaitingConfirmation}
	if _, err := flash.Run(job, nil); err == nil {
		t.Fatal("flash proceeded without a removable target")
	}
	job.State = model.InProgress
	if _, err := flash.Run(job, nil); err == nil {
		t.Fatal("flash proceeded without confirmation")
	}
}
