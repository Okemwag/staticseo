.PHONY: help dev build test lint migrate migrate-up migrate-down seed clean

help: 
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

dev: 
	docker-compose up -d postgres redis minio
	@echo "Waiting for services to be ready..."
	@sleep 5
	@make migrate-up
	go run cmd/api/main.go

dev-full: 
	docker-compose up --build

build:
	go build -o bin/api cmd/api/main.go
	go build -o bin/worker cmd/worker/main.go

test:
	go test -v -race -coverprofile=coverage.out ./...

test-coverage: test
	go tool cover -html=coverage.out

lint:
	golangci-lint run ./...

migrate:
	@if [ -z "$(name)" ]; then echo "Error: name is required. Usage: make migrate name=create_users_table"; exit 1; fi
	@mkdir -p migrations
	@timestamp=$$(date +%Y%m%d%H%M%S); \
	touch migrations/$${timestamp}_$(name).up.sql; \
	touch migrations/$${timestamp}_$(name).down.sql; \
	echo "Created migrations/$${timestamp}_$(name).up.sql"; \
	echo "Created migrations/$${timestamp}_$(name).down.sql"

migrate-up:
	go run cmd/migrate/main.go up

migrate-down: 
	go run cmd/migrate/main.go down

seed:
	go run cmd/seed/main.go

clean:
	docker-compose down -v
	rm -rf bin/
	rm -f coverage.out

docker-build:
	docker-compose build

docker-logs:
	docker-compose logs -f

docker-ps:
	docker-compose ps
