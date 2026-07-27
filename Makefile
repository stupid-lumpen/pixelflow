.PHONY: run test build clean

HTTP_HOST ?= 127.0.0.1
HTTP_PORT ?= 3000
ENV ?= development

BUILD_DIR = bin

run:
	HTTP_HOST=$(HTTP_HOST) HTTP_PORT=$(HTTP_PORT) ENV=$(ENV) go run ./cmd/api-gateway

build:
	go build -o $(BUILD_DIR)/api-gateway ./cmd/api-gateway

clean:
	rm -rf $(BUILD_DIR)
