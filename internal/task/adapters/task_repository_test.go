package adapters_test

import (
	"context"
	"testing"

	"github.com/fn121/hayugawe/internal/task/adapters"
	"github.com/fn121/hayugawe/internal/task/domain/task"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// we use this form to support multi repository implementations test in one place
func TestRepository(t *testing.T) {
	t.Parallel()
	
	repositories := newRepositories(t)

	for _, r := range repositories {
		t.Run(r.Name, func(t *testing.T) {
			t.Parallel()
			t.Run("TestTaskRepository_AddTask", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_AddTask(t, r.Repo)
			})

			t.Run("testTaskRepository_UpdateTask", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_UpdateTask(t, r.Repo)
			})

			t.Run("testTaskRepository_UpdateTask_invalid_task", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_UpdateTask_invalid_task(t, r.Repo)
			})

			t.Run("testTaskRepository_UpdateTask_not_exist_return_error", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_UpdateTask_not_exist_return_error(t, r.Repo)
			})
		})
	}
}

func testTaskRepository_AddTask(t *testing.T, r task.Repository) {
	t.Helper()

	newTask := newTask()
	ctx := context.Background()
	err := r.AddTask(ctx, *newTask)
	require.NoError(t, err)

	assertTaskInRepository(t, r, newTask)
}

func testTaskRepository_UpdateTask(t *testing.T, r task.Repository) {
	t.Helper()
	task := newTask()
	task.MarkTodo()
	ctx := context.Background()

	// add task
	r.AddTask(ctx, *task)

	// update
	task.MarkDone()
	errUpdate := r.UpdateTask(ctx, task.ID(), *task)
	require.NoError(t, errUpdate)

	// assert
	assertTaskInRepository(t, r, task)
}

func testTaskRepository_UpdateTask_invalid_task(t *testing.T, r task.Repository) {
	t.Helper()
	nt := newTask()
	ctx := context.Background()

	// update
	nt.ChangeTitle("")
	errUpdate := r.UpdateTask(ctx, nt.ID(), *nt)
	require.Error(t, errUpdate)
	assert.ErrorIs(t, errUpdate, task.ErrTaskInvalid )
}

func testTaskRepository_UpdateTask_not_exist_return_error(t *testing.T, r task.Repository) {
	t.Helper()
	newTask := newTask()
	ctx := context.Background()

	errUpdate := r.UpdateTask(ctx, newTask.ID(), *newTask)
	assert.ErrorIs(t, errUpdate, task.ErrTaskNotFound)
}

func newTask() *task.Task {
	return task.MustNewTask(uuid.NewString(), "Do home work", false)
}


// helper
func assertTaskInRepository(t *testing.T, repo task.Repository, task *task.Task) {
	require.NotNil(t, task)

	ctx := context.Background()
	taskFromRepo, err := repo.FindTaskByID(ctx, task.ID())
	require.NoError(t, err)

	assert.Equal(t, task, taskFromRepo)
}

type Repository struct {
	Name string
	Repo task.Repository
}

func newRepositories(t *testing.T)[]Repository {
	t.Helper()
	var repositories []Repository

	taskPostgresRepo, postgresErr := adapters.NewTaskPostgresRepository()
	require.NoError(t, postgresErr)

	repositories = append(repositories, Repository{Name: "inmemory", Repo: adapters.NewMemoryTaskRepository(adapters.TaskList{})})
	repositories = append(repositories, Repository{Name: "postgres", Repo: taskPostgresRepo})

	return repositories
}