.PHONY: run-gateway run-processor build-gateway build-processor build clean test migrate-create migrate-up migrate-down

-include .env
export

BUILD_DIR = bin
MIGRATIONS_DIR = db/migrations
DB_URL = "postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@$(POSTGRES_HOST):$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable"

run-gateway:
	go run ./cmd/api-gateway

run-processor:
	go run ./cmd/processor

build-gateway:
	go build -o $(BUILD_DIR)/api-gateway ./cmd/api-gateway

build-processor:
	go build -o $(BUILD_DIR)/processor ./cmd/processor

build: build-gateway build-processor

clean:
	rm -rf $(BUILD_DIR)

test:
	go test -v ./...

migrate-create:
ifndef N
	$(error N is not set. Usage: make migrate-create N=migration_name)
endif
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(N)

migrate-up:
	migrate -path $(MIGRATIONS_DIR) -database $(DB_URL) up $(N)

migrate-down:
	migrate -path $(MIGRATIONS_DIR) -database $(DB_URL) down $(N)
