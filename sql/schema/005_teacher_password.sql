-- +goose Up
ALTER TABLE teachers
ADD COLUMN hashed_password TEXT NOT NULL
DEFAULT 'unset';

-- +goose Down
ALTER TABLE teachers
DROP COLUMN hashed_password;