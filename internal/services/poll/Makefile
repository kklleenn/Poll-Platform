build:
	@echo "Building service..."
	@if not exist bin mkdir bin
	@go build -o ./bin ./cmd/main.go

run:
	@echo "Starting server..."
	@./bin/main.exe

all: build run
