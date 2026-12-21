package command

import (
	"context"
	"fmt"
	"log"

	"github.com/fn121/hayugawe/internal/task/domain/task"
)

type DeleteTask struct {
	UserID task.UserID
	TaskID string
}

type DeleteTaskHandler struct {
	repo task.Repository
}

func NewDeleteTaskHandler(repo task.Repository) DeleteTaskHandler {
	if repo == nil {
		panic("nil repo")
	}

	return DeleteTaskHandler{repo}
}

func (h DeleteTaskHandler) Handle(ctx context.Context, cmd DeleteTask) error {
	log.Printf("delete task command userid: %s, taskid: %s", cmd.UserID, cmd.TaskID)

	if err := h.repo.DeleteTask(ctx, cmd.TaskID, cmd.UserID); err != nil {
		return fmt.Errorf("fail to delete task: %w", err)
	}

	return nil
}
