package main_test

import (
	"log"
	"net/http"
	"os"
	"testing"

	apphttp "github.com/fn121/hayugawe/internal/auth/presentation/http"
	"github.com/fn121/hayugawe/internal/auth/service"
	"github.com/fn121/hayugawe/internal/common/server"
	"github.com/fn121/hayugawe/internal/common/tests"
)

func TestRegisterThenLoginThenAccessPrivate(t *testing.T) {
	// register
	// login
	// access private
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