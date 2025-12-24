-- +goose Up
CREATE TABLE lessons (
  id UUID PRIMARY KEY,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  lesson_time TIMESTAMP NOT NULL,
  email TEXT NOT NULL UNIQUE,
  first_name TEXT NOT NULL,
  last_name TEXT NOT NULL,
  teacher TEXT NOT NULL,
  user_id UUID NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE lessons;
