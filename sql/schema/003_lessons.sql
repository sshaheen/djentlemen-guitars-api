-- +goose Up
CREATE TABLE lessons (
  id UUID PRIMARY KEY,
  created_at TIMESTAMP NOT NULL,
  updated_at TIMESTAMP NOT NULL,
  lesson_time TIMESTAMP NOT NULL,
  email TEXT NOT NULL REFERENCES users(email),
  first_name TEXT NOT NULL,
  last_name TEXT NOT NULL,
  teacher TEXT NOT NULL,
  user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  teacher_id UUID NOT NULL REFERENCES teachers(id) ON DELETE CASCADE
);

-- +goose Down
DROP TABLE lessons;
