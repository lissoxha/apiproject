-- Seed users (password bcrypt for "password")
INSERT INTO users (email, password, created_at, updated_at)
VALUES (test@example.com, a, now(), now())
ON CONFLICT DO NOTHING;

-- Seed tasks for user id 1
INSERT INTO tasks (user_id, title, description, status, created_at, updated_at)
VALUES
(1, Learn
