-- name: CreateTask :exec
INSERT INTO tasks (id, title, is_done) VALUES ($1, $2, $3);