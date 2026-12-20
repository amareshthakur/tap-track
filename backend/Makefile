.PHONY: help run build test tidy audit db/start db/stop db/psql migrate/new migrate/up migrate/down migrate/version

# Load .env if it exists (the leading "-" means: no error if missing)
# and export every variable to the commands below.
-include .env
export

# bin/api on Linux and macOs, bin/api.exe on Windows
BINARY := bin/api$(shell go env GOEXE)
# Running just 'make' will print help
.DEFAULT_GOAL := help

## help: show this help
help:
	@echo 'Usage: make <target>'
	@echo ''
	@grep -E "^## " Makefile | sed -e 's/^## / /'

## run: start the API server
run:
	go run ./cmd/api

## build: compile the API server into bin
build:
	go build -o $(BINARY) ./cmd/api

## test: run all tests with the race detector
test:
	go test -race -count=1 ./...

## tidy: format all code and tidy go.mod and go.sum
tidy:
	go fmt ./...
	go mod tidy

## audit: run every quality check (run this before each commit)
audit:
	@echo '--> Checking formatting'
	@test -z "$$(gofmt -l .)" || (echo 'These files need gofmt:'; gofmt -l .; exit 1)
	@echo '--> Verifying dependencies'
	go mod verify
	@echo '--> Vetting code'
	go vet ./...
	@echo '--> Linting code'
	golangci-lint run ./...
	@echo '--> Running tests'
	go test -race -count=1 ./...
	
## db/start: start PostgreSQL in Docker and wait until it is ready
db/start:
	docker compose up -d --wait postgres

## db/stop: stop PostgreSQL (the data is kept)
db/stop:
	docker compose stop postgres

## db/psql: open psql inside the database container
db/psql:
	docker compose exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

## migrate/new name=<name>: create a new pair of up/down migration files
migrate/new:
	@test -n "$(name)" || (echo 'usage: make migrate/new name=create_xxx'; exit 1)
	migrate create -seq -ext sql -dir ./migrations $(name)

## migrate/up: apply every migration that has not run yet
migrate/up:
	migrate -path ./migrations -database "$(DB_DSN)" up

## migrate/down: undo only the last migration
migrate/down:
	migrate -path ./migrations -database "$(DB_DSN)" down 1

## migrate/version: show which migration the database is at
migrate/version:
	migrate -path ./migrations -database "$(DB_DSN)" version
