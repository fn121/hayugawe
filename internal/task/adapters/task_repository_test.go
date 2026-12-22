package adapters_test

import (
	"context"
	"testing"
	"time"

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

			t.Run("testTaskRepository_UpdateTask_cannot_updated_by_other_user", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_UpdateTask_failed_to_update_other_user_task(t, r.Repo)
			})

			t.Run("testTaskRepository_UpdateTask_not_exist_return_error", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_UpdateTask_not_exist_return_error(t, r.Repo)
			})

			t.Run("testTaskRepository_UpdateTask_updates_updatedAt", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_UpdateTask_updates_updatedAt(t, r.Repo)
			})


			t.Run("testTaskRepository_FindTaskByID_return_error_if_accessed_by_other_user", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_FindTaskByID_return_error_if_accessed_by_other_user(t, r.Repo)
			})

			t.Run("testTaskRepository_FindTasks", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_FindTasks(t, r.Repo)
			})

			t.Run("testTaskRepository_DeleteTask", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_DeleteTask(t, r.Repo)
			})

			t.Run("testTaskRepository_DeleteTask_not_exist_return_error", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_DeleteTask_not_exist_return_error(t, r.Repo)
			})

			t.Run("testTaskRepository_DeleteTask_cannot_deleted_by_other_user", func(t *testing.T) {
				t.Parallel()
				testTaskRepository_DeleteTask_cannot_deleted_by_other_user(t, r.Repo)
			})
		})
	}
}

func testTaskRepository_AddTask(t *testing.T, r task.Repository) {
	t.Helper()

	userID := uuid.NewString()
	newTask := newTask(userID)
	ctx := context.Background()
	err := r.AddTask(ctx, *newTask)
	require.NoError(t, err)

	assertTaskInRepository(t, r, newTask, task.UserID(userID))
}

func testTaskRepository_UpdateTask(t *testing.T, r task.Repository) {
	t.Helper()
	userID := uuid.NewString()
	nt := newTask(userID)
	nt.MarkTodo()
	ctx := context.Background()

	// add task
	r.AddTask(ctx, *nt)

	// update
	nt.MarkDone()
	errUpdate := r.UpdateTask(ctx, nt.ID(), *nt, nt.UserID())
	require.NoError(t, errUpdate)

	// assert
	assertTaskInRepository(t, r, nt, task.UserID(userID))
}

func testTaskRepository_UpdateTask_invalid_task(t *testing.T, r task.Repository) {
	t.Helper()
	invalidTask := task.Task{}
	ctx := context.Background()

	// update
	errUpdate := r.UpdateTask(ctx, invalidTask.ID(), invalidTask, invalidTask.UserID())
	require.Error(t, errUpdate)
	assert.ErrorIs(t, errUpdate, task.ErrTaskInvalid )
}

func testTaskRepository_UpdateTask_failed_to_update_other_user_task(t *testing.T, r task.Repository) {
	t.Helper()
	userA := uuid.NewString()
	userB := uuid.NewString()
	nt := newTask(userA)
	nt.MarkTodo()
	ctx := context.Background()

	// add task
	r.AddTask(ctx, *nt)

	// update
	nt.MarkDone()
	errUpdate := r.UpdateTask(ctx, nt.ID(), *nt, task.UserID(userB))
	require.ErrorIs(t, errUpdate, task.ErrForbiddenToSeeTask)

	// assert
	assertTaskNotInRepository(t, r, nt)
}

func testTaskRepository_UpdateTask_not_exist_return_error(t *testing.T, r task.Repository) {
	t.Helper()
	userID := uuid.NewString()
	newTask := newTask(userID)
	ctx := context.Background()

	errUpdate := r.UpdateTask(ctx, newTask.ID(), *newTask, newTask.UserID())
	assert.ErrorIs(t, errUpdate, task.ErrTaskNotFound)
}

func testTaskRepository_UpdateTask_updates_updatedAt(t *testing.T, r task.Repository) {
	t.Helper()
	ctx := context.Background()

	userID := task.UserID(uuid.NewString())
	past := time.Now().Add(-1 * time.Hour).UTC().Truncate(time.Microsecond)

	// 1. Buat task dengan timestamp di masa lalu & simpan ke repo
	existingTask := task.MustBuildTask(
		uuid.NewString(),
		userID,
		"Initial title",
		false,
		past,
		past,
	)
	errAdd := r.AddTask(ctx, *existingTask)
	require.NoError(t, errAdd)

	// 2. Lakukan perubahan pada domain (otomatis memperbarui UpdatedAt ke time.Now())
	errChange := existingTask.ChangeTitle("Updated title")
	require.NoError(t, errChange)

	// 3. Simpan perubahan ke repository
	errUpdate := r.UpdateTask(ctx, existingTask.ID(), *existingTask, userID)
	require.NoError(t, errUpdate)

	// 4. Ambil kembali dari repository dan verifikasi timestamp
	fromRepo, errFind := r.FindTaskByID(ctx, existingTask.ID(), userID)
	require.NoError(t, errFind)

	assert.Equal(t, "Updated title", fromRepo.Title())
	assert.True(t, past.Equal(fromRepo.CreatedAt()), "CreatedAt tidak boleh berubah")
	assert.True(t, fromRepo.UpdatedAt().After(past), "UpdatedAt harus lebih baru dari waktu awal")
	assert.WithinDuration(t, existingTask.UpdatedAt(), fromRepo.UpdatedAt(), time.Microsecond)
}


func newTask(userID string) *task.Task {
	return task.MustNewTask(uuid.NewString(), task.UserID(userID), "Do home work")
}


func testTaskRepository_FindTaskByID_return_error_if_accessed_by_other_user(t *testing.T, r task.Repository) {
	t.Helper()
	userA := uuid.NewString()
	userB := uuid.NewString()
	nt := newTask(userA)
	nt.MarkTodo()
	ctx := context.Background()

	// add task
	r.AddTask(ctx, *nt)

	// update
	nt.MarkDone()
	_, errFindTask := r.FindTaskByID(ctx, nt.ID(), task.UserID(userB))
	require.ErrorIs(t, errFindTask, task.ErrForbiddenToSeeTask)

	// assert
	assertTaskNotInRepository(t, r, nt)
}

func testTaskRepository_FindTasks(t *testing.T, r task.Repository) {
	t.Helper()
	userA := uuid.NewString()
	nt := newTask(userA)
	nt.MarkTodo()
	ctx := context.Background()

	// add task
	r.AddTask(ctx, *nt)

	// update
	nt.MarkDone()
	tasks, errFindTask := r.FindTask(ctx, task.UserID(userA))
	require.NoError(t, errFindTask, task.ErrForbiddenToSeeTask)

	t.Log(tasks)
	assert.GreaterOrEqual(t, len(tasks), 1)
}

func testTaskRepository_DeleteTask(t *testing.T, r task.Repository) {
	t.Helper()
	userID := uuid.NewString()
	nt := newTask(userID)
	ctx := context.Background()

	// add task
	errAdd := r.AddTask(ctx, *nt)
	require.NoError(t, errAdd)

	// delete task
	errDelete := r.DeleteTask(ctx, nt.ID(), task.UserID(userID))
	require.NoError(t, errDelete)

	// assert task is deleted
	_, errFind := r.FindTaskByID(ctx, nt.ID(), task.UserID(userID))
	assert.ErrorIs(t, errFind, task.ErrTaskNotFound)
}

func testTaskRepository_DeleteTask_not_exist_return_error(t *testing.T, r task.Repository) {
	t.Helper()
	userID := uuid.NewString()
	nt := newTask(userID)
	ctx := context.Background()

	errDelete := r.DeleteTask(ctx, nt.ID(), nt.UserID())
	assert.ErrorIs(t, errDelete, task.ErrTaskNotFound)
}

func testTaskRepository_DeleteTask_cannot_deleted_by_other_user(t *testing.T, r task.Repository) {
	t.Helper()
	userA := uuid.NewString()
	userB := uuid.NewString()
	nt := newTask(userA)
	ctx := context.Background()

	// add task as user A
	errAdd := r.AddTask(ctx, *nt)
	require.NoError(t, errAdd)

	// attempt delete as user B
	errDelete := r.DeleteTask(ctx, nt.ID(), task.UserID(userB))
	require.ErrorIs(t, errDelete, task.ErrForbiddenToSeeTask)

	// assert task still exists for user A
	assertTaskInRepository(t, r, nt, task.UserID(userA))
}

// helper
// helper
func assertTaskInRepository(t *testing.T, repo task.Repository, expected *task.Task, userID task.UserID) {
	t.Helper()
	require.NotNil(t, expected)

	ctx := context.Background()
	actual, err := repo.FindTaskByID(ctx, expected.ID(), userID)
	require.NoError(t, err)

	assert.Equal(t, expected.ID(), actual.ID())
	assert.Equal(t, expected.UserID(), actual.UserID())
	assert.Equal(t, expected.Title(), actual.Title())
	assert.Equal(t, expected.IsDone(), actual.IsDone())
	assert.WithinDuration(t, expected.CreatedAt(), actual.CreatedAt(), time.Microsecond)
	assert.WithinDuration(t, expected.UpdatedAt(), actual.UpdatedAt(), time.Microsecond)
}

// helper
func assertTaskNotInRepository(t *testing.T, repo task.Repository, expected *task.Task) {
	require.NotNil(t, expected)

	ctx := context.Background()
	actual, err := repo.FindTaskByID(ctx, expected.ID(), expected.UserID())
	require.NoError(t, err)

	// jika salah satunya ada yang gak match, maka true
	if expected.ID() != actual.ID() {assert.NotEqual(t, expected.ID(), actual.ID())}
	if expected.UserID() != actual.UserID() {assert.NotEqual(t, expected.UserID(), actual.UserID())}
	if expected.Title() != actual.Title() {assert.NotEqual(t, expected.Title(), actual.Title())}
	if expected.IsDone() != actual.IsDone() {assert.NotEqual(t, expected.IsDone(), actual.IsDone())}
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

	// repositories = append(repositories, Repository{Name: "inmemory", Repo: adapters.NewMemoryTaskRepository(adapters.TaskList{})})
	repositories = append(repositories, Repository{Name: "postgres", Repo: taskPostgresRepo})

	return repositories
}