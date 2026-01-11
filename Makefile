# Makefile for tf-bootstrap

# Variables
BINARY_NAME=tf-bootstrap
GO=go

# Default target
.PHONY: help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@echo "  help      Show this help message"
	@echo "  build     Build the binary"
	@echo "  run       Build and run the binary"
	@echo "  test      Run tests"
	@echo "  clean     Remove the binary and test cache"

# Build the binary
.PHONY: build
build:
	@echo "Building $(BINARY_NAME)..."
	@$(GO) build -o $(BINARY_NAME) main.go

# Run the binary
.PHONY: run
run: build
	@echo "Running $(BINARY_NAME)..."
	@./$(BINARY_NAME)

# Run tests
.PHONY: test
test:
	@echo "Running tests..."
	@$(GO) test ./...

# Clean up
.PHONY: clean
clean:
	@echo "Cleaning up..."
	@rm -f $(BINARY_NAME)
	@$(GO) clean -testcache
