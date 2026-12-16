package task_test

import (
	"testing"

	"github.com/fn121/hayugawe/internal/task/domain/task"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTask(t *testing.T) {
	id := uuid.NewString()
	title := "Add feature: task project"
	isDone := false

	gotTask, err := task.NewTask(id, title, isDone)
	require.NoError(t, err)

	assert.Equal(t, id, gotTask.ID())
	assert.Equal(t, title, gotTask.Title())
	assert.Equal(t, isDone, gotTask.IsDone())
}

func TestNewTask_invalid(t *testing.T) {
	t.Run("empty ID", func(t *testing.T) {
		_, err := task.NewTask("", "Valid title", false)
		require.Error(t, err)
	})

	t.Run("empty Title", func(t *testing.T) {
		_, err := task.NewTask(uuid.NewString(), "", false)
		require.Error(t, err)
	})
}

func TestNewTask_MarkDone(t *testing.T) {
	gotTask := newExampleTaskTodo()

	gotTask.MarkDone()

	assert.True(t, gotTask.IsDone())
}

func TestNewTask_MarkTodo(t *testing.T) {
	gotTask := newExampleTaskDone()

	gotTask.MarkTodo()

	assert.False(t, gotTask.IsDone())
}

func newExampleTaskTodo() *task.Task {
	return task.MustNewTask(uuid.NewString(), "basic example task", false)
}

func newExampleTaskDone() *task.Task {
	return task.MustNewTask(uuid.NewString(), "basic example task", true)
}
