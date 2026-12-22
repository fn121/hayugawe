package ports

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/fn121/hayugawe/internal/auth/common/auth"
	"github.com/fn121/hayugawe/internal/task/app"
	"github.com/fn121/hayugawe/internal/task/app/command"
	"github.com/fn121/hayugawe/internal/task/app/query"
	"github.com/fn121/hayugawe/internal/task/domain/task"
)

func NewHttpServer(app app.Application) HttpServer{
	return HttpServer{app: app}
}

type HttpServer struct {
	app app.Application
}

// GetTaskList Get task list
// (GET /tasks)
func (h HttpServer) GetTaskList(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromCtx(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(HttpError{Message: "User not in context"})
		return
	}
	
	w.Header().Set("Content-Type", "application/json")

	tasks, err := h.app.Queries.GetTaskList.Handle(r.Context(), query.GetTaskList{UserID: task.UserID(user.ID)})
	
	if err != nil {
		// w.Header().Set("Content-Type", "application/json")
		// send 400 bad request
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(HttpError{Message: "Bad request"})
		return
	}

	response := make([]Task, 0, len(tasks))
	for _, t := range tasks {
		response = append(response, Task{
			Id:     t.ID,    
			Title:  t.Title,
			IsDone: t.IsDone,
			UserId: string(t.UserID),
		})
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)

}

// CreateTask Create a task
// (POST /tasks)
func (h HttpServer) CreateTask(w http.ResponseWriter, r *http.Request) {
	user, err := auth.GetUserFromCtx(r.Context())
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(HttpError{Message: "User not in context"})
		return
	}

	var taskData CreateTaskJSONRequestBody
	if readBodyErr := json.NewDecoder(r.Body).Decode(&taskData); readBodyErr != nil {
		log.Print(readBodyErr)

		w.Header().Set("Content-Type", "application/json")
		// send 400 bad request
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(HttpError{Message: "Bad request"})
		return
	}
	defer r.Body.Close()

	taskID, err := h.app.Commands.CreateTask.Handle(r.Context(), command.CreateTask{
		UserID: task.UserID(user.ID),
		Title: taskData.Title,
	})
	if err != nil {
		log.Print(err)
		w.Header().Set("Content-Type", "application/json")
		// send 400 bad request
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(HttpError{Message: "Bad request"})
		return
	}


	w.Header().Set("Content-Location", "/tasks/"+taskID)
	w.WriteHeader(http.StatusNoContent)
}

// MarkTaskAsDone Mark task as done
// (PATCH /tasks/{taskId}/status/done)
func (h HttpServer) MarkTaskAsDone(w http.ResponseWriter, r *http.Request, taskId string){
	user, errGetContext := auth.GetUserFromCtx(r.Context())
	if errGetContext != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(HttpError{Message: "User not in context"})
		return
	}
	
	err := h.app.Commands.MarkTaskAsDone.Handle(r.Context(), command.MarkTaskAsDone{
		UserID: task.UserID(user.ID),
		TaskID: taskId,
	})

	if err != nil {
		// return task not found
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(HttpError{Message: err.Error()})
	}
	
	w.WriteHeader(http.StatusNoContent)
}

// MarkTaskAsTodo Mark task as todo
// (PATCH /tasks/{taskId}/status/todo)
func (h HttpServer) MarkTaskAsTodo(w http.ResponseWriter, r *http.Request, taskId string){
	user, errGetContext := auth.GetUserFromCtx(r.Context())
	if errGetContext != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(HttpError{Message: "User not in context"})
		return
	}
	
	err := h.app.Commands.MarkTaskAsTodo.Handle(r.Context(), command.MarkTaskAsTodo{
		UserID: task.UserID(user.ID),
		TaskID: taskId,
	})
	
	if err != nil {
		// return task not found
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(HttpError{Message: err.Error()})
	}
	

	w.WriteHeader(http.StatusNoContent)
}
// DeleteTask Delete a task
// (DELETE /tasks/{taskId})
func (h HttpServer) DeleteTask(w http.ResponseWriter, r *http.Request, taskId string) {
	user, err := auth.GetUserFromCtx(r.Context())
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(HttpError{Message: "Unauthorized"})
		return
	}

	err = h.app.Commands.DeleteTask.Handle(r.Context(), command.DeleteTask{
		UserID: task.UserID(user.ID),
		TaskID: taskId,
	})
	if err != nil {
		if errors.Is(err, task.ErrTaskNotFound) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(HttpError{Message: "Task not found"})
			return
		}

		log.Printf("failed to delete task %s: %v", taskId, err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(HttpError{Message: "Internal server error"})
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// TestCICD Test CI/CD deployment
// (GET /testcicd)
func (h HttpServer) TestCICD(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(`{"message": "build and deploy pipeline success"}`)
}