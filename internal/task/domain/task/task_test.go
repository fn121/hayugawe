package task_test

import (
	"testing"
	"time"

	"github.com/fn121/hayugawe/internal/common/clock"
	"github.com/fn121/hayugawe/internal/task/domain/task"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTask(t *testing.T) {
	id := uuid.NewString()
	userID := task.UserID(uuid.NewString())
	title := "Add feature: task project"

	before := clock.Now()
	gotTask, err := task.NewTask(id, userID, title)
	after := clock.Now()

	require.NoError(t, err)
	assert.Equal(t, id, gotTask.ID())
	assert.Equal(t, userID, gotTask.UserID())
	assert.Equal(t, title, gotTask.Title())
	assert.False(t, gotTask.IsDone())
	assert.Equal(t, gotTask.CreatedAt(), gotTask.UpdatedAt())
	assert.WithinRange(t, gotTask.CreatedAt(), before, after)
}

func TestNewTask_invalid(t *testing.T) {
	t.Run("empty ID", func(t *testing.T) {
		_, err := task.NewTask("", task.UserID(uuid.NewString()), "Valid title")
		require.ErrorIs(t, err, task.ErrTaskInvalid)
	})

	t.Run("empty UserID", func(t *testing.T) {
		_, err := task.NewTask(uuid.NewString(), "", "Valid title")
		require.ErrorIs(t, err, task.ErrTaskInvalid)
	})

	t.Run("empty Title", func(t *testing.T) {
		_, err := task.NewTask(uuid.NewString(), task.UserID(uuid.NewString()), "")
		require.ErrorIs(t, err, task.ErrTaskInvalid)
	})
}

func TestBuildTask(t *testing.T) {
	id := uuid.NewString()
	userID := task.UserID(uuid.NewString())
	title := "Existing task"
	createdAt := clock.Now().Add(-2 * time.Hour)
	updatedAt := clock.Now().Add(-1 * time.Hour)

	gotTask, err := task.BuildTask(id, userID, title, true, createdAt, updatedAt)

	require.NoError(t, err)
	assert.Equal(t, id, gotTask.ID())
	assert.Equal(t, userID, gotTask.UserID())
	assert.Equal(t, title, gotTask.Title())
	assert.True(t, gotTask.IsDone())
	assert.Equal(t, createdAt, gotTask.CreatedAt())
	assert.Equal(t, updatedAt, gotTask.UpdatedAt())
}

func TestBuildTask_invalidTimestamps(t *testing.T) {
	now := clock.Now()

	t.Run("zero CreatedAt", func(t *testing.T) {
		_, err := task.BuildTask(uuid.NewString(), task.UserID(uuid.NewString()), "Title", false, time.Time{}, now)
		require.ErrorIs(t, err, task.ErrTaskInvalid)
	})

	t.Run("zero UpdatedAt", func(t *testing.T) {
		_, err := task.BuildTask(uuid.NewString(), task.UserID(uuid.NewString()), "Title", false, now, time.Time{})
		require.ErrorIs(t, err, task.ErrTaskInvalid)
	})
}

func TestTask_MarkDone(t *testing.T) {
	past := clock.Now().Add(-1 * time.Hour)
	gotTask := newPastTask(false, past)

	gotTask.MarkDone()

	assert.True(t, gotTask.IsDone())
	assert.Equal(t, past, gotTask.CreatedAt())
	assert.True(t, gotTask.UpdatedAt().After(past))
}

func TestTask_MarkDone_idempotent(t *testing.T) {
	past := clock.Now().Add(-1 * time.Hour)
	gotTask := newPastTask(true, past)

	gotTask.MarkDone()

	assert.True(t, gotTask.IsDone())
	assert.Equal(t, past, gotTask.UpdatedAt())
}

func TestTask_MarkTodo(t *testing.T) {
	past := clock.Now().Add(-1 * time.Hour)
	gotTask := newPastTask(true, past)

	gotTask.MarkTodo()

	assert.False(t, gotTask.IsDone())
	assert.Equal(t, past, gotTask.CreatedAt())
	assert.True(t, gotTask.UpdatedAt().After(past))
}

func TestTask_MarkTodo_idempotent(t *testing.T) {
	past := clock.Now().Add(-1 * time.Hour)
	gotTask := newPastTask(false, past)

	gotTask.MarkTodo()

	assert.False(t, gotTask.IsDone())
	assert.Equal(t, past, gotTask.UpdatedAt())
}

func TestTask_ToggleStatus(t *testing.T) {
	past := clock.Now().Add(-1 * time.Hour)
	gotTask := newPastTask(false, past)

	gotTask.ToggleStatus()

	assert.True(t, gotTask.IsDone())
	assert.Equal(t, past, gotTask.CreatedAt())
	assert.True(t, gotTask.UpdatedAt().After(past))
}

func TestTask_ChangeTitle(t *testing.T) {
	past := clock.Now().Add(-1 * time.Hour)
	gotTask := newPastTask(false, past)

	err := gotTask.ChangeTitle("Updated title")

	require.NoError(t, err)
	assert.Equal(t, "Updated title", gotTask.Title())
	assert.Equal(t, past, gotTask.CreatedAt())
	assert.True(t, gotTask.UpdatedAt().After(past))
}

func TestTask_ChangeTitle_invalidAndIdempotent(t *testing.T) {
	past := clock.Now().Add(-1 * time.Hour)
	gotTask := newPastTask(false, past)

	t.Run("empty title returns error and does not touch updatedAt", func(t *testing.T) {
		err := gotTask.ChangeTitle("")
		require.ErrorIs(t, err, task.ErrTaskInvalid)
		assert.Equal(t, past, gotTask.UpdatedAt())
	})

	t.Run("same title does not touch updatedAt", func(t *testing.T) {
		err := gotTask.ChangeTitle(gotTask.Title())
		require.NoError(t, err)
		assert.Equal(t, past, gotTask.UpdatedAt())
	})
}

func newPastTask(isDone bool, timestamp time.Time) *task.Task {
	return task.MustBuildTask(
		uuid.NewString(),
		task.UserID(uuid.NewString()),
		"basic example task",
		isDone,
		timestamp,
		timestamp,
	)
}
