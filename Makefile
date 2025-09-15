# Makefile for CodeStash project

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOVET=$(GOCMD) vet
GOFMT=$(GOCMD) fmt

# Binary name
BINARY_NAME=codestash
BINARY_UNIX=$(BINARY_NAME)_unix

# Build
build:
	$(GOBUILD) -o $(BINARY_NAME) -v cmd/main.go

# Clean
clean:
	$(GOCLEAN)
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_UNIX)

# Run
run:
	$(GOBUILD) -o $(BINARY_NAME) -v cmd/main.go
	./$(BINARY_NAME)

# Test
test:
	$(GOTEST) -v ./...

# Test with coverage
test-cover:
	$(GOTEST) -v -coverprofile=coverage.out ./...
	$(GOCMD) tool cover -html=coverage.out

# Vet
vet:
	$(GOVET) ./...

# Format
fmt:
	$(GOFMT) ./...

# Install dependencies
deps:
	$(GOGET) -v ./...

# Install test dependencies
test-deps:
	$(GOGET) -v github.com/stretchr/testify/assert
	$(GOGET) -v github.com/stretchr/testify/mock

# Help
help:
	@echo "Usage: make [target]"
	@echo
	@echo "Targets:"
	@echo "  build       Build the binary"
	@echo "  clean       Clean the binary"
	@echo "  run         Run the application"
	@echo "  test        Run tests"
	@echo "  test-cover  Run tests with coverage"
	@echo "  vet         Run go vet"
	@echo "  fmt         Format source code"
	@echo "  deps        Install dependencies"
	@echo "  test-deps   Install test dependencies"
	@echo "  help        Show this help"