package command

import (
	"context"
	"fmt"
	"log"

	"github.com/fn121/hayugawe/internal/task/domain/task"
	"github.com/google/uuid"
)

type CreateTask struct {
	UserID   task.UserID
	TaskData task.PostTask
}

type CreateTaskHandler struct {
	repo task.Repository
}

func NewCreateTaskHandler(repo task.Repository) CreateTaskHandler {
	if repo == nil {
		panic("nil repo")
	}

	return CreateTaskHandler{repo}
}

func (h CreateTaskHandler) Handle(ctx context.Context, cmd CreateTask) (taskID string, err error) {
	log.Printf("create task command userid: %s", cmd.UserID)
	newTask, err := task.NewTask(uuid.NewString(), cmd.UserID, cmd.TaskData.Title, false)
	if err != nil {
		return "", fmt.Errorf("fail to create task: %w", err)
	}

	errSave := h.repo.AddTask(ctx, *newTask)
	if errSave != nil {
		return "", fmt.Errorf("fail to save: %w", errSave)
	}
	return newTask.ID(), nil
}
