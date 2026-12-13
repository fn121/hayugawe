package main

import (
	defaultHTTP "net/http"

	"github.com/fn121/hayugawe/internal/auth/presentation/http"
	"github.com/fn121/hayugawe/internal/auth/service"
	"github.com/fn121/hayugawe/internal/common/server"
)

func main() {
	app := service.NewApplication()
	apiMux := defaultHTTP.NewServeMux()
	handler := http.HandlerFromMux(http.NewHttpServer(app), apiMux)

	server.RunHTTPServer(handler)
}