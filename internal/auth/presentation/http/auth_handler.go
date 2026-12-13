package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fn121/hayugawe/internal/auth/application/commands"
	"github.com/fn121/hayugawe/internal/auth/domain/auth"
	"github.com/google/uuid"
)

type AuthServer struct {
	registerHandler *commands.RegisterHandler
}

func NewAuthServer(registerHandler *commands.RegisterHandler) *AuthServer {
	if registerHandler == nil {
		panic("nil register handler")
	}
	return &AuthServer{
		registerHandler: registerHandler,
	}
}

// Memastikan AuthServer mengimplementasikan ServerInterface pada waktu kompilasi
var _ ServerInterface = (*AuthServer)(nil)

func (s *AuthServer) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, r, Problem{
			Type:   "https://hayugawe.com",
			Title:  "Bad Request",
			Status: http.StatusBadRequest,
			Detail: "Invalid JSON payload",
		})
		return
	}

	cmd := commands.RegisterCommand{
		Email:           string(req.Email),
		Password:        req.Password,
		ConfirmPassword: req.ConfirmPassword,
	}

	res, err := s.registerHandler.Handle(r.Context(), cmd)
	if err != nil {
		s.handleRegisterError(w, r, err)
		return
	}

	parsedUUID, err := uuid.Parse(string(res.UserID))
	if err != nil {
		writeProblem(w, r, Problem{
			Type:   "https://hayugawe.com",
			Title:  "Internal Server Error",
			Status: http.StatusInternalServerError,
			Detail: "Failed to format user identifier",
		})
		return
	}

	writeJSON(w, http.StatusCreated, RegisterResponse{
		UserId: parsedUUID,
	})
}

// Implementasi method lain dari ServerInterface
func (s *AuthServer) Login(w http.ResponseWriter, r *http.Request) {
	// TODO: implementasi login
	w.WriteHeader(http.StatusNotImplemented)
}

// --- Error Mapping & Response Helpers ---

func (s *AuthServer) handleRegisterError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, commands.ErrPasswordMismatch):
		writeProblem(w, r, Problem{
			Type:   "https://hayugawe.com",
			Title:  "Password Mismatch",
			Status: http.StatusBadRequest,
			Detail: "Password and confirm password do not match",
		})

	case errors.Is(err, auth.ErrInvalidUser):
		writeProblem(w, r, Problem{
			Type:   "https://hayugawe.com",
			Title:  "Invalid User Data",
			Status: http.StatusBadRequest,
			Detail: err.Error(),
		})

	case errors.Is(err, auth.ErrEmailAlreadyExists):
		writeProblem(w, r, Problem{
			Type:   "https://hayugawe.com",
			Title:  "Email Already Registered",
			Status: http.StatusConflict,
			Detail: "A user with this email address already exists",
		})

	default:
		writeProblem(w, r, Problem{
			Type:   "https://hayugawe.com",
			Title:  "Internal Server Error",
			Status: http.StatusInternalServerError,
			Detail: "An unexpected error occurred while processing registration",
		})
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func writeProblem(w http.ResponseWriter, r *http.Request, problem Problem) {
	if problem.Instance == "" {
		problem.Instance = r.URL.Path
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(problem.Status)
	_ = json.NewEncoder(w).Encode(problem)
}
