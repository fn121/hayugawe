package task

import (
	"errors"
	"fmt"
)

type UserID string

type Task struct {
	id     string
	userID UserID
	title  string
	isDone bool
}

// Getters
func (t Task) ID() string     { return t.id }
func (t Task) UserID() UserID { return t.userID }
func (t Task) Title() string  { return t.title }
func (t Task) IsDone() bool   { return t.isDone }

// Behavior / Mutators
func (t *Task) MarkDone()                { t.isDone = true }
func (t *Task) MarkTodo()                { t.isDone = false }
func (t *Task) ToggleStatus()            { t.isDone = !t.isDone }
func (t *Task) ChangeTitle(title string) { t.title = title }

func (t *Task) Validate() error {
	var err error
	if t.id == "" {
		err = errors.New("empty ID")
	}
	if t.userID == "" {
		err = errors.New("empty UserID")
	}
	if t.title == "" {
		err = errors.New("empty Title")
	}
	if err != nil {
		return fmt.Errorf("%w: %w", ErrTaskInvalid, err)
	}
	return nil
}

type TaskService struct {
	list []Task
}

type PostTask struct {
	Title string `json:"title"`
}

func NewTask(id string, userID UserID, title string, isDone bool) (*Task, error) {
	task := Task{
		id:     id,
		userID: userID,
		title:  title,
		isDone: isDone,
	}
	if err := task.Validate(); err != nil {
		return nil, err
	}
	return &task, nil
}

func MustNewTask(id string, userID UserID, title string, isDone bool) *Task {
	newTask, err := NewTask(id, userID, title, isDone)
	if err != nil {
		panic(err)
	}
	return newTask
}

func CanUserSeeTask(user UserID, task Task) error {
	taskOwner := task.userID

	if user != taskOwner {
		return ErrForbiddenToSeeTask
	}
	return nil
}