package main

import (
	"log/slog"
	defaultHTTP "net/http"
	"os"

	"github.com/fn121/hayugawe/internal/auth/common/auth"
	"github.com/fn121/hayugawe/internal/auth/presentation/http"
	httpservice "github.com/fn121/hayugawe/internal/auth/presentation/http"
	"github.com/fn121/hayugawe/internal/auth/service"
	"github.com/fn121/hayugawe/internal/common/config"
	"github.com/fn121/hayugawe/internal/common/server"
	"github.com/getkin/kin-openapi/openapi3filter"
	middleware "github.com/oapi-codegen/nethttp-middleware"
)

func main() {
	cfg := config.New()

	spec, errGetSpec := httpservice.GetSpec()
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
	validator := middleware.OapiRequestValidatorWithOptions(spec, &middleware.Options{
		Options: openapi3filter.Options{
			AuthenticationFunc: authM.NewAuthFunc(),
		},
	})

	app := service.NewApplication()
	apiMux := defaultHTTP.NewServeMux()
	handler := http.HandlerFromMux(http.NewHttpServer(app), apiMux)

	server.RunHTTPServer(validator(handler))
}