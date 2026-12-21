package service

import (
	"log"

	"github.com/fn121/hayugawe/internal/task/adapters"
	"github.com/fn121/hayugawe/internal/task/app"
	"github.com/fn121/hayugawe/internal/task/app/command"
	"github.com/fn121/hayugawe/internal/task/app/query"
	"github.com/fn121/hayugawe/internal/task/domain/task"
)

func NewApplication() app.Application {
	taskRepo, err := adapters.NewTaskPostgresRepository()
	if err != nil {
		log.Fatalf("failed to create task repo: %s", err)
	}
	return newApplication(taskRepo, taskRepo)
}

func NewComponentTestApplication() app.Application {
	taskRepo, err := adapters.NewTaskPostgresRepository()
	if err != nil {
		log.Fatalf("failed to create new task repository in component test: %s", err)
	}
	return newApplication(taskRepo, taskRepo)
}

func newApplication(repo task.Repository, queryRepo task.Repository) app.Application {

	return app.Application{
		Commands: app.Commands{
			MarkTaskAsDone: command.NewMarkTaskAsDoneHandler(repo),
			MarkTaskAsTodo: command.NewMarkTaskAsTodoHandler(repo),
			CreateTask: command.NewCreateTaskHandler(repo),
			DeleteTask: command.NewDeleteTaskHandler(repo),
		},
		Queries: app.Queries{
			GetTaskList: query.NewGetTaskListHandler(queryRepo),
		},
	}
}