package main

import (
	"log"
	"log/slog"
	"net/http"
	"os"

	"github.com/fn121/hayugawe/internal/auth/common/auth"
	"github.com/fn121/hayugawe/internal/common/config"
	"github.com/fn121/hayugawe/internal/common/server"
	"github.com/fn121/hayugawe/internal/task/ports"
	"github.com/fn121/hayugawe/internal/task/service"
)

func RunHTTPServer(handler http.Handler) {
	log.Print("starting server...")

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
		log.Printf("defaulting port to %s", port)
	}

	log.Printf("listening on port %s", port)
	log.Panic(http.ListenAndServe(":"+port, handler))
}

func main() {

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

	app := service.NewApplication()
	apiMux := http.NewServeMux()
	handler := ports.HandlerFromMux(ports.NewHttpServer(app), apiMux)

	server.RunHTTPServer(validator(authM.Handle(handler)))
}
