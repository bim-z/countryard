package flash

import "github.com/bim-z/countryard/cmd/model"

type Image = model.Image
type Drive = model.Drive
type Job = model.Job
type Result = model.Result
type JobState = model.JobState

const (
	AwaitingConfirmation = model.AwaitingConfirmation
	InProgress           = model.InProgress
	Succeeded            = model.Succeeded
	Failed               = model.Failed
)
