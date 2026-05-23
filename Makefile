.PHONY: build run clean dev install-deps

APP_NAME=Yutyrannus
BUILD_DIR=./bin

# Install dependencies
install-deps:
	@echo "Installing dependencies..."
	go mod tidy
	go mod download

# Development run
dev:
	go run cmd/Yutyrannus/main.go

# Build for current platform
build:
	@echo "Building $(APP_NAME)..."
	go build -o $(BUILD_DIR)/$(APP_NAME) cmd/Yutyrannus/main.go

# Clean build artifacts
clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)

# Run tests
test:
	go test ./... -v -cover

# Run linter
lint:
	golangci-lint run ./...

# Format code
fmt:
	go fmt ./...

# Run everything
run: clean build
	./$(BUILD_DIR)/$(APP_NAME)
