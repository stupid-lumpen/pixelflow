.PHONY: run-gateway run-processor build-gateway build-processor build clean test

-include .env
export

BUILD_DIR = bin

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
