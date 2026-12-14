package main_test

import (
	"log"
	"net/http"
	"os"
	"testing"

	apphttp "github.com/fn121/hayugawe/internal/auth/presentation/http"
	"github.com/fn121/hayugawe/internal/auth/service"
	authclient "github.com/fn121/hayugawe/internal/common/client/auth"
	"github.com/fn121/hayugawe/internal/common/server"
	"github.com/fn121/hayugawe/internal/common/tests"
	"github.com/google/uuid"
	"github.com/oapi-codegen/runtime/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRegisterThenLoginThenAccessProfile(t *testing.T) {
	t.Parallel()
	// register
	authClient := tests.NewAuthHTTPClient(t)

	userData := authclient.RegisterRequest{
		Email: types.Email(uuid.NewString()+"@example.com"),
		Password: "secret123",	
		ConfirmPassword: "secret123",	
	}

	authClient.Register(t, userData)

	accessToken := authClient.Login(t, authclient.UserLoginRequest{
		Email: userData.Email,
		Password: userData.Password,
	})
	require.NotEqual(t, "", accessToken)

	u := authClient.GetProfile(t, accessToken)

	assert.Equal(t, userData.Email, u.Email )
}


func startService() (bool) {
	authServiceHttpAddr := os.Getenv("AUTH_SERVICE_HTTP_ADDR")
	if authServiceHttpAddr == "" {
		panic("require env AUTH_SERVICE_HTTP_ADDR")
	}
	
	appTest := service.NewComponentTestApplication()
	mux := http.NewServeMux()
	handler := apphttp.HandlerFromMux(apphttp.NewHttpServer(appTest), mux)
	go server.RunHTTPServerOnAddr(authServiceHttpAddr, handler)

	ok := tests.WaitForPort(authServiceHttpAddr)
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