PROJECT_NAME := meapi

.PHONY: dev run build test

default: help

dev:
	@go run main.go

run: build
	@out/$(PROJECT_NAME)

build: clean
	@mkdir -p out
	@go build -o out/$(PROJECT_NAME)

test:
	@go test -v ./...

clean:
	@rm -rf out

help:
	@echo "Project: $(PROJECT_NAME)"
	@echo "Usage: make [target]"
	@echo "dev - Starts the dev server"
	@echo "run - Starts the production server"
	@echo "build - Builds the binary"
	@echo "test - Runs tests"
