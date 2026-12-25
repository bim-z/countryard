package model

import "time"

// Image is a local OS image selected by the user.
type Image struct {
	Path           string
	SizeBytes      int64
	IsohybridValid bool
}

// Drive is a detected removable storage target.
type Drive struct {
	Identifier  string
	Name        string
	SizeBytes   int64
	IsRemovable bool
}

// JobState is the lifecycle state of a flash operation.
type JobState string

const (
	AwaitingConfirmation JobState = "AwaitingConfirmation"
	InProgress           JobState = "InProgress"
	Succeeded            JobState = "Succeeded"
	Failed               JobState = "Failed"
)

// Job links one image to one removable drive.
type Job struct {
	Image             Image
	Target            Drive
	State             JobState
	BytesWritten      int64
	TotalBytes        int64
	ProgressUpdatedAt time.Time
}

// Result is the final user-facing outcome of a flash operation.
type Result struct {
	State          JobState
	Message        string
	TargetUnusable bool
}
