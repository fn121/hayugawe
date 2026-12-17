package tests_test

import (
	"testing"

	"github.com/fn121/hayugawe/internal/common/client/auth"
	"github.com/fn121/hayugawe/internal/common/tests"
	"github.com/fn121/hayugawe/internal/task/domain/task"
	"github.com/google/uuid"
	"github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// run directly access the container
func TestRegisterLoginThenCreateTask(t *testing.T) {
	authclient := tests.NewAuthHTTPClient(t)

	userData := auth.RegisterRequest{
		Email: types.Email(uuid.NewString()+"@test.test"),
		Password: "Secret@123",
		ConfirmPassword: "Secret@123",
	}
	authclient.Register(t, userData)
	accessToken := authclient.Login(t, auth.UserLoginRequest{Email: userData.Email, Password: userData.Password})
	require.NotEqual(t, "", accessToken)

	taskclient := tests.NewTaskHTTPClient(t, accessToken)

	taskID := taskclient.CreateTask(t, "makan siang gratis")
	require.NotEqual(t, "", taskID)

	tasks := taskclient.GetTaskList(t)

	var ourTask task.Task

	for _, ot := range tasks {
		if ot.Id == taskID {
			ourTask = *task.MustNewTask(ot.Id, task.UserID(ot.UserId), ot.Title, ot.IsDone)
			break
		}
	}

	assert.Equal(t, taskID, ourTask.ID())
}