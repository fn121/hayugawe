package task

import "errors"
var (
	ErrTaskNotFound = errors.New("task not found")
	ErrTaskInvalid = errors.New("task invalid")
)