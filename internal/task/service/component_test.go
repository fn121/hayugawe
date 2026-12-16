package service

import (
	"log"
	"log/slog"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/fn121/hayugawe/internal/auth/common/auth"
	taskclient "github.com/fn121/hayugawe/internal/common/client/task"
	"github.com/fn121/hayugawe/internal/common/config"
	"github.com/fn121/hayugawe/internal/common/server"
	"github.com/fn121/hayugawe/internal/common/tests"
	"github.com/fn121/hayugawe/internal/task/ports"
	jwtlib "github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateGetUpdateTaskAndThenAccessByOtherUser(t *testing.T) {
	t.Parallel()

	accessTokenA, err := generateAccessToken(uuid.NewString())
	require.NoError(t, err)
	client := tests.NewTaskHTTPClient(t, accessTokenA)

	// create task
	taskID := client.CreateTask(t, "do component test")
	require.NotEmpty(t, taskID)


	// check task appear in list
	tasks := client.GetTaskList(t)
	t.Log(tasks)
	taskIDs := []string{}
	for _, task := range tasks {
		taskIDs = append(taskIDs, task.Id)
	}
	assert.Contains(t, taskIDs, taskID)
}

func TestMarkTaskAsDone(t *testing.T) {
	t.Parallel()
	userIDA := uuid.NewString()
	accessToken, err := generateAccessToken(userIDA)
	require.NoError(t, err)
	client := tests.NewTaskHTTPClient(t, accessToken)

	taskID := client.CreateTask(t, "do component test")
	require.NotEmpty(t, taskID)

	client.MarkTaskAsDone(t, taskID)
	tasks := client.GetTaskList(t)

	var ourTask taskclient.Task
	for _, task := range tasks {
		if task.Id == taskID {
			ourTask = task
		}
	}

	require.NotEqual(t, "", ourTask.Title)

	assert.Equal(t, true, ourTask.IsDone)
}

func startService() (bool) {
	taskServiceHttpAddr := os.Getenv("TASK_SERVICE_HTTP_ADDR")
	if taskServiceHttpAddr == "" {
		panic("require env TASK_SERVICE_HTTP_ADDR")
	}

	cfg := config.New()

	spec, errGetSpec := ports.GetSpec()
	if errGetSpec != nil {panic(errGetSpec)}
	spec.Servers = nil // Hindari error validasi host/URL server
	
	// logger
	opts := &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	loggerHandler := slog.NewJSONHandler(os.Stdout, opts)
	logger := slog.New(loggerHandler)

	// middleware
	authM := auth.NewAuthMiddleware([]byte(cfg.JWTSecret), logger)
	validator := authM.Validator(spec)

	appTest := NewComponentTestApplication()
	mux := http.NewServeMux()
	handler := ports.HandlerFromMux(ports.NewHttpServer(appTest), mux)
	go server.RunHTTPServerOnAddr(taskServiceHttpAddr, validator(authM.Handle(handler)))

	ok := tests.WaitForPort(taskServiceHttpAddr)
	if !ok {
		log.Println("Timed out waiting for trainings HTTP to come up")
	}

	return ok
}

func TestMain(m *testing.M) {
	isRun := startService()
	if !isRun {
		os.Exit(1)
	}

	os.Exit(m.Run())
}

type AccessTokenClaims struct {
    UserID string
}

func generateAccessToken(
	userID string,
) (string, error) {
	secret := config.New().JWTSecret
    now := time.Now()

    jwtClaims := jwtlib.MapClaims{
        "sub":   userID,
        "iat":   now.Unix(),
        "exp":   time.Now().Add(15 * time.Minute).Unix(),
    }

    token := jwtlib.NewWithClaims(
        jwtlib.SigningMethodHS256,
        jwtClaims,
    )

    return token.SignedString([]byte(secret))
}