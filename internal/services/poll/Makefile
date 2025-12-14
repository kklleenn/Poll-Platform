build:
	@echo "Building service..."
	@if not exist bin mkdir bin
	@go build -o ./bin ./cmd/main.go

run:
	@echo "Starting server..."
	@./bin/main.exe

all: build run
# protoc  --proto_path=.  --proto_path=./googleapis  --go_out=. --go-grpc_out=.   --grpc-gateway_out=.   ./internal/proto/voting/voting.proto
#  protoc  --proto_path=.  --proto_path=./third_party/googleapis  --go_out=. --go-grpc_out=.   --grpc-gateway_out=.   ./internal/proto/auth/auth.proto
