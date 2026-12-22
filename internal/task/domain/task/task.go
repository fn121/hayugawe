package task

import (
	"errors"
	"fmt"
	"time"

	"github.com/fn121/hayugawe/internal/common/clock"
)

type UserID string

type Task struct {
	id        string
	userID    UserID
	title     string
	isDone    bool
	createdAt time.Time
	updatedAt time.Time
}

// Getters
func (t Task) ID() string           { return t.id }
func (t Task) UserID() UserID       { return t.userID }
func (t Task) Title() string        { return t.title }
func (t Task) IsDone() bool         { return t.isDone }
func (t Task) CreatedAt() time.Time { return t.createdAt }
func (t Task) UpdatedAt() time.Time { return t.updatedAt }

// Behavior / Mutators
func (t *Task) MarkDone() {
	if t.isDone {
		return
	}
	t.isDone = true
	t.touch()
}

func (t *Task) MarkTodo() {
	if !t.isDone {
		return
	}
	t.isDone = false
	t.touch()
}

func (t *Task) ToggleStatus() {
	t.isDone = !t.isDone
	t.touch()
}

func (t *Task) ChangeTitle(title string) error {
	if title == "" {
		return fmt.Errorf("%w: empty Title", ErrTaskInvalid)
	}
	if t.title == title {
		return nil
	}
	t.title = title
	t.touch()
	return nil
}

func (t *Task) touch() {
	t.updatedAt = clock.Now()
}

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
	if t.createdAt.IsZero() {
		err = errors.New("zero CreatedAt")
	}
	if t.updatedAt.IsZero() {
		err = errors.New("zero UpdatedAt")
	}
	if err != nil {
		return fmt.Errorf("%w: %w", ErrTaskInvalid, err)
	}
	return nil
}

// NewTask creates a brand new Task with default state (isDone = false, timestamps = now)
func NewTask(id string, userID UserID, title string) (*Task, error) {
	now := clock.Now()
	return BuildTask(id, userID, title, false, now, now)
}

func MustNewTask(id string, userID UserID, title string) *Task {
	newTask, err := NewTask(id, userID, title)
	if err != nil {
		panic(err)
	}
	return newTask
}

// BuildTask reconstructs an existing Task (e.g., from database rows)
func BuildTask(id string, userID UserID, title string, isDone bool, createdAt, updatedAt time.Time) (*Task, error) {
	t := Task{
		id:        id,
		userID:    userID,
		title:     title,
		isDone:    isDone,
		createdAt: createdAt.UTC(),
		updatedAt: updatedAt.UTC(),
	}

	if err := t.Validate(); err != nil {
		return nil, err
	}

	return &t, nil
}

func MustBuildTask(id string, userID UserID, title string, isDone bool, createdAt, updatedAt time.Time) *Task {
	t, err := BuildTask(id, userID, title, isDone, createdAt, updatedAt)
	if err != nil {
		panic(err)
	}
	return t
}

func CanUserSeeTask(user UserID, task Task) error {
	if user != task.userID {
		return ErrForbiddenToSeeTask
	}
	return nil
}
