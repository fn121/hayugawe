-- +goose Up
-- 1. Tambah kolom sebagai nullable dulu
ALTER TABLE tasks
ADD COLUMN user_id UUID;

-- 2. Isi data lama dengan default user_id tertentu (misalnya ID default user)
UPDATE tasks
SET user_id = '00000000-0000-0000-0000-000000000000'
WHERE user_id IS NULL;

-- 3. Ubah menjadi NOT NULL dan pasang index
ALTER TABLE tasks
ALTER COLUMN user_id SET NOT NULL;

CREATE INDEX idx_tasks_user_id ON tasks(user_id);

-- +goose Down
DROP INDEX IF EXISTS idx_tasks_user_id;

ALTER TABLE tasks
DROP COLUMN IF EXISTS user_id;
