package task

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

type Task struct {
	ID string `json:"id"`
	Title string `json:"title"`
	IsDone bool `json:"is_done"`
}

func(t *Task) MarkDone() {
	t.IsDone = true
}

func(t *Task) MarkTodo() {
	t.IsDone = false
}

func(t *Task) ToggleStatus() {
	t.IsDone = !t.IsDone
}

func (t *Task) Validate() error {
	var err error
	if t.ID == "" {
		err = errors.New("empty ID")
	}

	if t.Title == "" {
		err = errors.New("empty Title")
	}

	if err != nil {
		return fmt.Errorf("%w: %w", ErrTaskInvalid, err )
	}
	
	return nil
}


type TaskService struct {
	list []Task
}

type PostTask struct {
	Title string `json:"title"`
}

func NewTask(taskData PostTask) (*Task, error){
	task := Task{
		ID: uuid.NewString(),
		Title: taskData.Title,
		IsDone: false,
	}

	err := task.Validate();
	if err != nil {
		return nil, err
	}
	return &task, nil
}


func MustNewTask(taskData PostTask) (*Task){

	newTask, err := NewTask(taskData)

	if err != nil {
		panic(err)
	}

	return newTask
}
