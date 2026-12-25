package flash

import (
	"errors"
	"fmt"
	"io"
	"os"
	"time"
)

const chunk = 1024 * 1024

// Run writes job.Image to job.Target after all safety checks pass.
func Run(job Job, callback func(Job)) (Result, error) {
	if job.State != AwaitingConfirmation {
		return Result{State: Failed}, errors.New("this flash was not confirmed")
	}
	if !job.Image.IsohybridValid || job.Image.SizeBytes <= 0 {
		return Result{State: Failed}, errors.New("the image is not a valid isohybrid image")
	}
	if !job.Target.IsRemovable || job.Target.Identifier == "" {
		return Result{State: Failed}, errors.New("no removable target was selected")
	}
	if job.Target.SizeBytes < job.Image.SizeBytes {
		return Result{State: Failed}, fmt.Errorf("the target is too small: %d bytes available for a %d byte image", job.Target.SizeBytes, job.Image.SizeBytes)
	}

	src, err := os.Open(job.Image.Path)
	if err != nil {
		return Result{State: Failed}, fmt.Errorf("cannot read the image: %w", err)
	}
	defer src.Close()

	dst, err := os.OpenFile(job.Target.Identifier, os.O_WRONLY, 0)
	if err != nil {
		return Result{State: Failed, Message: "cannot open the target device"}, fmt.Errorf("cannot write to %s: %w", job.Target.Identifier, err)
	}
	defer dst.Close()

	job.State = InProgress
	job.TotalBytes = job.Image.SizeBytes
	job.BytesWritten = 0
	job.ProgressUpdatedAt = time.Now()
	if callback != nil {
		callback(job)
	}

	buf := make([]byte, chunk)
	for {
		count, rerr := src.Read(buf)
		if count > 0 {
			if _, werr := dst.Write(buf[:count]); werr != nil {
				return Result{State: Failed, Message: "writing to the target failed", TargetUnusable: true},
					fmt.Errorf("write to %s failed: %w", job.Target.Identifier, werr)
			}
			job.BytesWritten += int64(count)
			if time.Since(job.ProgressUpdatedAt) >= 2*time.Second || job.BytesWritten >= job.TotalBytes {
				job.ProgressUpdatedAt = time.Now()
				if callback != nil {
					callback(job)
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return Result{State: Failed, Message: "reading the image failed", TargetUnusable: true},
				fmt.Errorf("read from %s failed: %w", job.Image.Path, rerr)
		}
	}
	if err := dst.Sync(); err != nil {
		return Result{State: Failed, Message: "finishing the write failed", TargetUnusable: true},
			fmt.Errorf("sync of %s failed: %w", job.Target.Identifier, err)
	}

	job.State = Succeeded
	return Result{State: Succeeded, Message: "Flash complete. It is safe to remove the target."}, nil
}
