# Task Manager API (Go)

Golang + Gin + GORM + PostgreSQL + JWT + Swagger.

## Run
1. Start DB: `docker compose up -d db`
2. Generate Swagger: `go install github.com/swaggo/swag/cmd/swag@v1.8.12 && $(go env GOPATH)/bin/swag init -g ./cmd/main.go -o ./pkg/docs`
3. Run API: `go run ./cmd`
4. Seed DB: `psql "postgres://app:app@localhost:5432/taskdb?sslmode=disable" -f ./pkg/seed/seed.sql`

Env:
- `PORT=8080`
- `DATABASE_URL=postgres://app:app@localhost:5432/taskdb?sslmode=disable`
- `JWT_SECRET=change-me`

Auth:
- POST `/users/register`
- POST `/users/login` -> `{ token }`

Tasks (Authorization: Bearer <token>):
- POST `/tasks`
- GET `/tasks?status=new|in_progress|done&q=search`
- GET `/tasks/{id}`
- PUT `/tasks/{id}`
- DELETE `/tasks/{id}`

Swagger: GET `/swagger/index.html`
