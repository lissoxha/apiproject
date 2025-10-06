SHELL := /bin/bash

run:
\tAIR_TMP_DIR=. go run ./cmd

dev-db:
\tdocker compose up -d db

down:
\tdocker compose down -v

fmt:
\tgofmt -w .

swagger:
\tswag init -g ./cmd/main.go -o ./pkg/docs

test:
\tgo test ./...

seed:
\tpsql \"postgres://app:app@localhost:5432/taskdb?sslmode=disable\" -f ./pkg/seed/seed.sql
EOF
