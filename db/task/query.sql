-- name: CreateTask :exec
INSERT INTO tasks (id, title, is_done) VALUES ($1, $2, $3);

-- name: UpdateTask :one
UPDATE tasks
SET 
    title = $2, 
    is_done = $3
WHERE id = $1
RETURNING id;

-- name: FindTasks :many
SELECT * 
FROM tasks;

-- name: FindTaskByID :one
SELECT * 
FROM tasks 
WHERE id = $1;