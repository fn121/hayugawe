package task

import "context"

type Repository interface {
	AddTask(ctx context.Context, task Task) error
	UpdateTask(ctx context.Context, taskID string, task Task, userID UserID) error
	FindTaskByID(ctx context.Context, taskID string, userID UserID) (*Task, error)
	FindTask(ctx context.Context, userID UserID) ([]Task, error)
	DeleteTask(ctx context.Context, taskID string, userID UserID) error
}