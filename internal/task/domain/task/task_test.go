package task_test

import (
	"testing"
	"time"

	"github.com/fn121/hayugawe/internal/task/domain/task"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTask(t *testing.T) {
	id := uuid.NewString()
	userID := task.UserID(uuid.NewString())
	title := "Add feature: task project"
	isDone := false

	before := time.Now()
	gotTask, err := task.NewTask(id, userID, title, isDone)
	after := time.Now()

	require.NoError(t, err)
	assert.Equal(t, id, gotTask.ID())
	assert.Equal(t, userID, gotTask.UserID())
	assert.Equal(t, title, gotTask.Title())
	assert.Equal(t, isDone, gotTask.IsDone())

	assert.False(t, gotTask.CreatedAt().IsZero())
	assert.False(t, gotTask.UpdatedAt().IsZero())
	assert.Equal(t, gotTask.CreatedAt(), gotTask.UpdatedAt())
	assert.WithinRange(t, gotTask.CreatedAt(), before, after)
}

func TestNewTask_invalid(t *testing.T) {
	t.Run("empty ID", func(t *testing.T) {
		_, err := task.NewTask("", task.UserID(uuid.NewString()), "Valid title", false)
		require.Error(t, err)
	})

	t.Run("empty UserID", func(t *testing.T) {
		_, err := task.NewTask(uuid.NewString(), "", "Valid title", false)
		require.Error(t, err)
	})

	t.Run("empty Title", func(t *testing.T) {
		_, err := task.NewTask(uuid.NewString(), task.UserID(uuid.NewString()), "", false)
		require.Error(t, err)
	})
}

func TestTask_MarkDone(t *testing.T) {
	gotTask := newExampleTaskTodo()
	initialUpdatedAt := gotTask.UpdatedAt()

	time.Sleep(time.Millisecond)
	gotTask.MarkDone()

	assert.True(t, gotTask.IsDone())
	assert.True(t, gotTask.UpdatedAt().After(initialUpdatedAt))
	assert.Equal(t, gotTask.CreatedAt(), initialUpdatedAt)
}

func TestTask_MarkTodo(t *testing.T) {
	gotTask := newExampleTaskDone()
	initialUpdatedAt := gotTask.UpdatedAt()

	time.Sleep(time.Millisecond)
	gotTask.MarkTodo()

	assert.False(t, gotTask.IsDone())
	assert.True(t, gotTask.UpdatedAt().After(initialUpdatedAt))
	assert.Equal(t, gotTask.CreatedAt(), initialUpdatedAt)
}

func TestTask_ToggleStatus(t *testing.T) {
	gotTask := newExampleTaskTodo()
	initialUpdatedAt := gotTask.UpdatedAt()

	time.Sleep(time.Millisecond)
	gotTask.ToggleStatus()

	assert.True(t, gotTask.IsDone())
	assert.True(t, gotTask.UpdatedAt().After(initialUpdatedAt))
}

func TestTask_ChangeTitle(t *testing.T) {
	gotTask := newExampleTaskTodo()
	initialUpdatedAt := gotTask.UpdatedAt()
	newTitle := "Updated task title"

	time.Sleep(time.Millisecond)
	gotTask.ChangeTitle(newTitle)

	assert.Equal(t, newTitle, gotTask.Title())
	assert.True(t, gotTask.UpdatedAt().After(initialUpdatedAt))
	assert.Equal(t, gotTask.CreatedAt(), initialUpdatedAt)
}

func newExampleTaskTodo() *task.Task {
	return task.MustNewTask(uuid.NewString(), task.UserID(uuid.NewString()), "basic example task", false)
}

func newExampleTaskDone() *task.Task {
	return task.MustNewTask(uuid.NewString(), task.UserID(uuid.NewString()), "basic example task", true)
}
