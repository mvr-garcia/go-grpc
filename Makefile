# Install required tools for gRPC development
install-tools:
	@echo "Installing Protocol Buffers Go plugins..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "Installing grpcurl for testing..."
	go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest
	@echo "Tools installed successfully!"

# Check if protoc is installed
check-protoc:
	@echo "Checking protoc installation..."
	@protoc --version || (echo "protoc not found! Please install Protocol Buffers compiler: https://protobuf.dev/installation/" && exit 1)
	@echo "protoc is installed!"

# Generate Go files from proto definitions
generate: check-protoc
	@echo "Generating Protocol Buffer files..."
	protoc --go_out=. --go-grpc_out=. internal/ui/grpc/proto/*.proto
	@echo "Generation completed!"

# Clean generated Protocol Buffer files
clean:
	@echo "Cleaning generated files..."
	rm -f internal/ui/grpc/proto/pb/*.pb.go
	@echo "Clean completed!"

# Start the gRPC server
grpc: 
	@echo "Starting gRPC server..."
	go run main.go grpc-api

# Build the application
build:
	@echo "Building application..."
	go build -o bin/go-grpc main.go
	@echo "Build completed! Binary: bin/go-grpc"

# Run tests
test:
	@echo "Running tests..."
	go test ./...

# Install dependencies
deps:
	@echo "Installing dependencies..."
	go mod download
	go mod tidy

# List available gRPC services (requires server to be running)
list-services:
	@echo "Listing available gRPC services..."
	@grpcurl -plaintext localhost:50051 list || echo "Server not running or grpcurl not installed"

# Show help
help:
	@echo "Available commands:"
	@echo "  install-tools   - Install required gRPC development tools"
	@echo "  check-protoc    - Check if protoc is installed"
	@echo "  generate        - Generate Go files from proto definitions"
	@echo "  clean           - Clean generated Protocol Buffer files"
	@echo "  grpc            - Start the gRPC server"
	@echo "  build           - Build the application"
	@echo "  test            - Run tests"
	@echo "  deps            - Install and tidy dependencies"
	@echo "  list-services   - List available gRPC services (server must be running)"
	@echo "  help            - Show this help message"

.PHONY: install-tools check-protoc generate clean grpc build test deps list-services help
