PROJECT_NAME := meapi

.PHONY: dev run build test

default: dev

dev:
	@go run main.go

run: build
	@out/$(PROJECT_NAME)

build-dev: clean
	@go build -o out/$(PROJECT_NAME)

build: clean
	@chmod +x check.sh && ./check.sh
	@mkdir -p out
	@CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o out/$(PROJECT_NAME)
	@upx --best --lzma out/$(PROJECT_NAME)

build-lambda: clean
	@mkdir -p out
	@GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o out/bootstrap 
	@cd out && zip functions.zip bootstrap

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
