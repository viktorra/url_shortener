.PHONY: build run test lint clean

BINARY_NAME=url-shortener
BUILD_DIR=./bin
MAIN_PATH=./cmd/server

build:
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

run: build
	$(BUILD_DIR)/$(BINARY_NAME)

test:
	go test -v ./...

lint:
	golangci-lint run

clean:
	rm -rf $(BUILD_DIR)

deps:
	go mod tidy

fmt:
	gofmt -s -w .

help:
	@echo "Available targets:"
	@echo "  build  - Build the binary"
	@echo "  run    - Build and run the server"
	@echo "  test   - Run tests"
	@echo "  lint   - Run linter"
	@echo "  clean  - Clean build artifacts"
	@echo "  deps   - Download dependencies"
	@echo "  fmt    - Format code"