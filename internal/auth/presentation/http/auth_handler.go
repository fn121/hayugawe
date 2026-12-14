package http

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/fn121/hayugawe/internal/auth/application"
	"github.com/fn121/hayugawe/internal/auth/application/commands"
	authcommon "github.com/fn121/hayugawe/internal/auth/common/auth"
	"github.com/fn121/hayugawe/internal/auth/domain/auth"
	"github.com/google/uuid"
	"github.com/oapi-codegen/runtime/types"
)

type HttpServer struct {
	app *application.Application
}

func NewHttpServer(app *application.Application) *HttpServer {
	if app == nil {
		panic("nil register handler")
	}
	return &HttpServer{ app: app}
}

// Memastikan HttpServer mengimplementasikan ServerInterface pada waktu kompilasi
var _ ServerInterface = (*HttpServer)(nil)

func (s *HttpServer) Register(w http.ResponseWriter, r *http.Request) {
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

	res, err := s.app.Commands.Register.Handle(r.Context(), cmd)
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

	writeJSON(w, http.StatusCreated, UserRegisterResponse{
		UserId: parsedUUID,
	})
}

// Implementasi method lain dari ServerInterface
func (s *HttpServer) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginJSONRequestBody
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeProblem(w, r, Problem{
			Type:   "https://hayugawe.com",
			Title:  "Bad Request",
			Status: http.StatusBadRequest,
			Detail: "Invalid JSON payload",
		})
		return
	}

	// do login
	cmd := commands.LoginCommand{
		Email: auth.Email(req.Email),
		Password: auth.Password(req.Password),
	}
	result, errLogin := s.app.Commands.Login.Handle(r.Context(), cmd)
	if errLogin != nil {
		s.handleLoginError(w, r, errLogin)
		return
	}

	writeJSON(w, http.StatusOK, UserLoginResponse{
		AccessToken: result.AccessToken,
	})
}

func (s *HttpServer) GetProfile(w http.ResponseWriter, r *http.Request) {
	
	user, errGetUserFromCtx := authcommon.GetUserFromCtx(r.Context())
	if errGetUserFromCtx != nil {
		s.handleError(w, r, errGetUserFromCtx)
	}

	u, errGetProfile := s.app.Queries.Profile.Handle(r.Context(), auth.UserID(user.ID))
	if errGetProfile != nil {
		s.handleError(w, r, errGetProfile)
		return
	}

	writeJSON(w, http.StatusOK, UserProfileResponse{
		Id: uuid.MustParse(u.UserID.String()),
		Email: types.Email(u.Email),
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	})
}

// --- Error Mapping & Response Helpers ---

func (s *HttpServer) handleError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, auth.ErrUserNotFound):
		writeProblem(w, r, Problem{
			Type:   "https://hayugawe.com",
			Title:  "user not found",
			Status: http.StatusNotFound,
			Detail: "user not found",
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

func (s *HttpServer) handleRegisterError(w http.ResponseWriter, r *http.Request, err error) {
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

func (s *HttpServer) handleLoginError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, commands.ErrWrongEmailOrPassword):
		writeProblem(w, r, Problem{
			Type:   "https://hayugawe.com",
			Title:  "wrong email or password",
			Status: http.StatusBadRequest,
			Detail: "Password and confirm password do not match",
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
