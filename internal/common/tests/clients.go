package tests

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/fn121/hayugawe/internal/common/client/task"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// server config > auth > serverurl, hostport
type ServerConfigList struct {
	auth serverConfig
	task serverConfig
}

func NewServerConfigList() ServerConfigList {
	return ServerConfigList{
		auth: *newServerConfig("AUTH_SERVICE_HTTP_ADDR"),
		task: *newServerConfig("TASK_SERVICE_HTTP_ADDR"),
	}
}

var (
	serverConfigList = NewServerConfigList()
)

type serverConfig struct {
	ServerUrl string
	hostport string
}

func newServerConfig(env string) *serverConfig {
	taskServiceHttpAddr := os.Getenv(env)
	if taskServiceHttpAddr == "" {
		panic("require env "+env)
	}

	return &serverConfig{
		ServerUrl: fmt.Sprintf("http://%s/api/", taskServiceHttpAddr),
		hostport: taskServiceHttpAddr,
	}
}

type TaskHTTPClient struct {
	client *task.ClientWithResponses
}

func NewTaskHTTPClient(t *testing.T, accessToken string) TaskHTTPClient {
	// Buat RequestEditorFn untuk menyisipkan header Bearer
	bearerAuth := func(ctx context.Context, req *http.Request) error {
		req.Header.Set("Authorization", "Bearer "+accessToken)
		return nil
	}

	// @todo @fix Add token if needed with add optional args
	// see https://github.com/ThreeDotsLabs/wild-workouts-go-ddd-example/blob/8ecfcdf05b1462c4757bd2dcac9086c78e9f7791/internal/common/tests/clients.go#L39
	client, err := task.NewClientWithResponses(
		serverConfigList.task.ServerUrl, 
		task.WithRequestEditorFn(bearerAuth),
	)
	require.NoError(t, err)

	return TaskHTTPClient{
		client: client,
	}
}

func (c TaskHTTPClient) CreateTask(t *testing.T, title string) (taskID string) {
	ctx := context.Background()
	resp, err := c.client.CreateTaskWithResponse(ctx, task.CreateTaskJSONRequestBody{Title: title})
	t.Log(string(resp.Body))
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode())


	contentLocation := resp.HTTPResponse.Header.Get("Content-Location")
	require.NotEmpty(t, contentLocation)

	taskID = lastPathElement(contentLocation)
	require.NotEmpty(t, taskID)

	return taskID
}

func (c TaskHTTPClient) DeleteTask(t *testing.T, taskID string) {
	t.Helper()
	ctx := context.Background()

	resp, err := c.client.DeleteTaskWithResponse(ctx, taskID)
	if err!= nil {
		t.Logf("error in delete task helper test, %s", err)
	}
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode())
}

func (c TaskHTTPClient) GetTaskList(t *testing.T) []task.Task  {
	ctx := context.Background()
	resp, err := c.client.GetTaskListWithResponse(ctx)
	t.Log(resp.StatusCode())
	t.Log(resp.GetJSON200())
	t.Log(string(resp.Body))
	require.NoError(t, err)
	require.Equal(t, http.StatusOK, resp.StatusCode())

	return *resp.GetJSON200()
}

func (c TaskHTTPClient) MarkTaskAsDone(t *testing.T, taskID string) {
	ctx := context.Background()
	resp, err := c.client.MarkTaskAsDoneWithResponse(ctx, taskID)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode())

	assert.Equal(t, http.StatusNoContent, resp.StatusCode())
}

func (c TaskHTTPClient) MarkTaskAsTodo(t *testing.T, taskID string) {
	ctx := context.Background()
	resp, err := c.client.MarkTaskAsTodoWithResponse(ctx, taskID)
	require.NoError(t, err)
	require.Equal(t, http.StatusNoContent, resp.StatusCode())

	assert.Equal(t, http.StatusNoContent, resp.StatusCode())
}

func lastPathElement(path string) string {
	parts := strings.Split(path, "/")
	return parts[len(parts)-1]
}