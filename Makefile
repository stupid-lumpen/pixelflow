.PHONY: run-gateway run-processor build-gateway build-processor build clean test

HTTP_HOST ?= 127.0.0.1
HTTP_PORT ?= 3000
ENV ?= development

POSTGRES_HOST ?= localhost
POSTGRES_PORT ?= 5432
POSTGRES_USER ?= pixflow
POSTGRES_PASSWORD ?= secretpassword
POSTGRES_DB ?= pixflow_db
POSTGRES_SSLMODE ?= disable

BUILD_DIR = bin


run-gateway:
	HTTP_HOST=$(HTTP_HOST) HTTP_PORT=$(HTTP_PORT) ENV=$(ENV) go run ./cmd/api-gateway

run-processor:
	POSTGRES_HOST=$(POSTGRES_HOST) \
	POSTGRES_PORT=$(POSTGRES_PORT) \
	POSTGRES_USER=$(POSTGRES_USER) \
	POSTGRES_PASSWORD=$(POSTGRES_PASSWORD) \
	POSTGRES_DB=$(POSTGRES_DB) \
	POSTGRES_SSLMODE=$(POSTGRES_SSLMODE) \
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
