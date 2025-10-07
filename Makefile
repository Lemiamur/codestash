# Makefile for CodeStash

# Build the application
build:
	cd backend && go build -o ../codestash ./cmd/main.go

# Run the application
run: build
	./codestash

# Run tests
test:
	cd backend && go test ./...

# Run docker-compose
docker-up:
	docker-compose up --build

# Run docker-compose in detached mode
docker-up-detached:
	docker-compose up --build -d

# Stop docker-compose
docker-down:
	docker-compose down

# Clean build artifacts
clean:
	rm -f codestash

# Install dependencies
deps:
	cd backend && go mod tidy

# Generate documentation
docs:
	cd backend && godoc -http=:6060

.PHONY: build run test docker-up docker-up-detached docker-down clean deps docs