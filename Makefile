.PHONY: migrate-up migration-down

migrate-up:
	@go run ./cmd/migrate up

migrate-down:
	@go run ./cmd/migrate down

run:
	@go run ./cmd/api

run-worker:
	@go run ./cmd/worker
