-- name: CreateTask :exec
INSERT INTO tasks (id, title, is_done, user_id) VALUES ($1, $2, $3, $4);

-- name: UpdateTask :one
UPDATE tasks
SET 
    title = $2, 
    is_done = $3
WHERE id = $1
RETURNING id;

-- name: FindTasks :many
SELECT * 
FROM tasks
WHERE user_id = $1;

-- name: FindTaskByID :one
SELECT * 
FROM tasks 
WHERE id = $1;

-- name: DeleteTask :execrows
DELETE FROM tasks
WHERE id = $1 AND user_id = $2;
