package query

import (
	"context"
	"fmt"
	"log"

	taskdomain "github.com/fn121/hayugawe/internal/task/domain/task"
)

// define read model interface. update. atm use repo instead
// type GetTaskListReadModel interface {
// 	GetTaskList(ctx context.Context) ([]Task, error)
// }

func NewGetTaskListHandler(readModel taskdomain.Repository) GetTaskListHandler {
	return GetTaskListHandler{readModel}
}

// kind of required data for the query
type GetTaskList struct {
	UserID taskdomain.UserID
}

type TaskDTO struct {
	ID string
	UserID taskdomain.UserID
	Title string
	IsDone bool

}

type GetTaskListHandler struct {
	readModel taskdomain.Repository
}

func (h GetTaskListHandler) Handle(ctx context.Context, query GetTaskList ) ([]TaskDTO, error) {
	log.Printf("gettasklist userid: %s", query.UserID)
	tasks, err := h.readModel.FindTask(ctx, query.UserID )
	if err != nil {
		return []TaskDTO{}, fmt.Errorf("failed to get task list: %w", err)
	}

	var tasksDTO []TaskDTO
	
	for _, t := range tasks {
		tasksDTO = append(tasksDTO, TaskDTO{
			ID: t.ID(),
			UserID: t.UserID(),
			Title: t.Title(),
			IsDone: t.IsDone(),
		})

	}
	return tasksDTO, nil
}