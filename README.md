# Go gRPC API

A gRPC API built with Go following clean architecture principles, using Protocol Buffers for service definition and code generation. This project was developed for educational purposes as part of the Full Cycle Go Expert course.

## 🏗️ Architecture

This project follows **Ports and Adapters (Hexagonal Architecture)** pattern, ensuring separation of concerns and high testability:

- **Config Layer**: Contains application configuration management
- **Domain Layer**: Contains business entities and rules
- **Infrastructure Layer**: Contains database adapters and external integrations
- **UI Layer**: Contains gRPC server and protocol buffer definitions

## 🛠️ Technologies Used

- **Go**: Programming language
- **gRPC**: High-performance RPC framework
- **Protocol Buffers**: Interface definition language and serialization
- **Cobra**: CLI command framework
- **Viper**: Configuration management
- **SQLite**: Database (via modernc.org/sqlite)
- **Ports and Adapters**: Architectural pattern

## 📁 Project Structure

```
go-grpc/
├── cmd/                           # CLI commands
│   ├── grpc.go                   # gRPC server command
│   └── root.go                   # Root command configuration
├── config/                       # Configuration layer
│   └── config.go                 # Application configuration management
├── internal/
│   ├── domain/                   # Domain layer
│   │   ├── entity.go             # Business entities
│   │   ├── errors.go             # Domain errors
│   │   └── port.go               # Interface definitions
│   ├── infra/                    # Infrastructure layer
│   │   ├── category_adapter.go   # Category repository implementation
│   │   ├── course_adapter.go     # Course repository implementation
│   │   └── db.go                 # Database connection
│   └── ui/                       # User interface layer
│       └── grpc/                 # gRPC layer
│           ├── server.go         # gRPC server configuration
│           ├── handlers/         # gRPC service handlers
│           │   ├── category.go   # Category service implementation
│           │   └── course.go     # Course service implementation
│           └── proto/            # Protocol Buffer definitions
│               ├── category.proto     # Category service proto
│               ├── course.proto       # Course service proto
│               └── pb/                # Generated protobuf files
│                   ├── category_grpc.pb.go
│                   ├── category.pb.go
│                   ├── course_grpc.pb.go
│                   └── course.pb.go
├── main.go                       # Application entry point
├── Makefile                      # Build automation commands
├── go.mod                        # Go modules
├── instructions.txt              # Development setup instructions
└── env.example                   # Environment variables example
```

## 🚀 Getting Started

### Prerequisites

- Go 1.24 or higher
- Protocol Buffers compiler (protoc)
- gRPC Go plugins

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/mvr-garcia/go-grpc.git
   cd go-grpc
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Install Protocol Buffers compiler**
   
   Follow the installation guide: https://protobuf.dev/installation/
   
   Verify installation:
   ```bash
   protoc --version
   ```

4. **Install gRPC Go plugins**
   ```bash
   make install-tools
   ```

5. **Generate Protocol Buffer files**
   ```bash
   make generate
   ```

## 🚀 Quick Start

Get up and running quickly with these commands:

```bash
# 1. Install all tools (protoc, Evans, grpcurl)
make install-tools

# 2. Generate Protocol Buffer files
make generate

# 3. Start the gRPC server (in one terminal)
make grpc

# 4. Test with Evans (in another terminal)
make evans
```

Once in Evans, try this workflow:
```
> show service
> service ui.CategoryService
> call CreateCategory
```

## 🔧 gRPC Setup Process

This project uses Protocol Buffers for service definitions and gRPC for communication. Here's how to set up and work with gRPC contracts:

### Step 1: Install Required Tools
```bash
# Install Protocol Buffers compiler
# Follow: https://protobuf.dev/installation/

# Install Go plugins for protoc
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Add Go bin to PATH (add to your shell profile)
export PATH="$PATH:$(go env GOPATH)/bin"
```

### Step 2: Define Protocol Buffer Services
Create `.proto` files in `internal/ui/grpc/proto/` directory:

**Example: category.proto**
```protobuf
syntax = "proto3";

package ui;

option go_package = "internal/ui/grpc/proto/pb";

message Category {
    string id = 1;
    string name = 2;
    string description = 3;
}

message CreateCategoryRequest {
    string name = 1;
    string description = 2;
}

service CategoryService {
    rpc CreateCategory(CreateCategoryRequest) returns (Category);
}
```

### Step 3: Generate Go Code from Proto Files
```bash
# Using Makefile (recommended)
make generate

# Or manually
protoc --go_out=. --go-grpc_out=. internal/ui/grpc/proto/*.proto
```

### Step 4: Implement Service Handlers
Create handler implementations in `internal/ui/grpc/handlers/`:

```go
// internal/ui/grpc/handlers/category.go
type CategoryHandler struct {
    pb.UnimplementedCategoryServiceServer
    service port.CategoryService
}

func (h *CategoryHandler) CreateCategory(ctx context.Context, req *pb.CreateCategoryRequest) (*pb.Category, error) {
    // Implementation here
}
```

### Step 5: Register Services with gRPC Server
Update `internal/ui/grpc/server.go` to register your services:

```go
func NewServer(deps ServerDependencies) *grpc.Server {
    s := grpc.NewServer()
    
    // Register services
    pb.RegisterCategoryServiceServer(s, handlers.NewCategoryHandler(deps.CategoryService))
    pb.RegisterCourseServiceServer(s, handlers.NewCourseHandler(deps.CourseService))
    
    return s
}
```

## 📝 Adding New gRPC Contracts

To add new gRPC services to the project:

1. **Create a new `.proto` file** in `internal/ui/grpc/proto/`
2. **Define your service** with messages and RPC methods
3. **Generate Go code** with `make generate`
4. **Implement the service handler** in `internal/ui/grpc/handlers/`
5. **Register the service** in the gRPC server
6. **Update domain interfaces** if needed in `internal/domain/port.go`
7. **Implement repository adapters** in `internal/infra/` if needed

## 🔧 Protocol Buffer Generation

### Important Notes about File Generation

The `.proto` files in this project are configured to generate Go files in the `pb/` subdirectory using the `go_package` option:

```protobuf
option go_package = "internal/ui/grpc/proto/pb";
```

### Correct Generation Command

Use the Makefile command (recommended):
```bash
make generate
```

Or the manual command from the project root:
```bash
protoc --go_out=. --go-grpc_out=. internal/ui/grpc/proto/*.proto
```

### ⚠️ Common Issues and Solutions

**Problem**: Files generated in the current directory instead of `pb/` folder

**Cause**: Using `paths=source_relative` option overrides the `go_package` setting

**Solution**: Remove the `paths=source_relative` options. The correct command should be:
```bash
# ✅ Correct
protoc --go_out=. --go-grpc_out=. internal/ui/grpc/proto/*.proto

# ❌ Incorrect (generates in wrong location)
protoc --go_out=. --go_opt=paths=source_relative --go-grpc_out=. --go-grpc_opt=paths=source_relative internal/ui/grpc/proto/*.proto
```

The `go_package` option in the `.proto` files already specifies the correct output directory.

## 🛠️ gRPC Testing Tools

### Evans vs grpcurl

This project supports multiple tools for testing gRPC services:

**Evans (Recommended)**
- ✅ Interactive REPL interface
- ✅ Auto-completion and help
- ✅ Better user experience for exploration
- ✅ Automatic field prompting
- ✅ Service and method discovery
- ✅ Great for development and learning

**grpcurl**  
- ✅ Great for automation and scripting
- ✅ Command-line friendly
- ✅ Better for CI/CD pipelines
- ✅ JSON-based input/output

**Why Evans is preferred for development:**
- No need to remember complex JSON structures
- Interactive exploration of services
- Built-in help and documentation
- Easier debugging of gRPC services

## 🔧 Make Commands

This project includes a Makefile with useful commands:

### Install gRPC tools
```bash
make install-tools
```

### Install Evans (gRPC client)
```bash
make install-evans
```

### Generate Protocol Buffer files
```bash
make generate
```

### Start the gRPC server
```bash
make grpc
```

### Clean generated files# 🔧 Make Commands

This project includes a Makefile with useful commands:

### Install gRPC tools
```bash
make install-tools
```

### Generate Protocol Buffer files
```bash
make generate
```

### Start the gRPC server
```bash
make grpc
```

### Clean generated files
```bash
make clean
```

### Check protoc installation
```bash
make check-protoc
```

### Start Evans gRPC client
```bash
make evans
```

### Test gRPC server
```bash
make test-grpc
```
```bash
make clean
```

### Check protoc installation
```bash
make check-protoc
```

## ▶️ Running the Application

### Start the gRPC server
```bash
# Using Make command (recommended)
make grpc

# Or directly with Go
go run main.go grpc-api
```

The server will start on `localhost:50051` by default.

**Note:** This server has gRPC reflection enabled, which allows tools like Evans to automatically discover available services and methods without needing the `.proto` files.

### Testing the gRPC API
You can test the gRPC API using various tools:

#### Using Evans (Interactive gRPC client) - **Recommended**
Evans is a more user-friendly, interactive gRPC client:

```bash
# Install Evans
go install github.com/ktr0731/evans@latest
# or
make install-evans

# Start Evans in REPL mode (make sure your gRPC server is running)
evans --host localhost --port 50051 -r repl

# Inside Evans REPL:
# List available services
show service

# Select a service to work with
service ui.CategoryService

# List available RPCs for the selected service
show rpc

# Call an RPC method interactively
call CreateCategory

# Evans will prompt you for input:
# name (TYPE_STRING) => Programming
# description (TYPE_STRING) => Programming courses
```

#### Using grpcurl (command line tool)
```bash
# Install grpcurl
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List available services
grpcurl -plaintext localhost:50051 list

# Test CreateCategory method
grpcurl -plaintext -d '{"name": "Programming", "description": "Programming courses"}' \
  localhost:50051 ui.CategoryService/CreateCategory
```

#### Using gRPC clients
You can also create client applications using the generated Protocol Buffer files.

## 📝 Example gRPC Calls

### Using Evans (Interactive Mode) - **Recommended**

Evans provides an interactive REPL experience for testing gRPC services:

```bash
# Start Evans
evans --host localhost --port 50051 -r repl
```

**Complete Evans workflow:**
```
# List all available services
> show service
+------------------+----------+-----------------+
|     SERVICE      |   RPC    |   REQUEST TYPE  |
+------------------+----------+-----------------+
| ui.CategoryService| CreateCategory| CreateCategoryRequest |
| ui.CourseService | CreateCourse  | CreateCourseRequest   |
+------------------+----------+-----------------+

# Select CategoryService
> service ui.CategoryService

# List available RPCs for this service
> show rpc
+------------------+-----------------------+------------------------+
|       RPC        |     REQUEST TYPE      |    RESPONSE TYPE       |
+------------------+-----------------------+------------------------+
| CreateCategory   | CreateCategoryRequest | Category               |
+------------------+-----------------------+------------------------+

# Call CreateCategory - Evans will prompt for each field
> call CreateCategory
name (TYPE_STRING) => Programming
description (TYPE_STRING) => Programming courses and tutorials

# Response
{
  "id": "uuid-generated-id",
  "name": "Programming",
  "description": "Programming courses and tutorials"
}

# Switch to CourseService
> service ui.CourseService

# Call CreateCourse
> call CreateCourse
name (TYPE_STRING) => Go Expert Course
description (TYPE_STRING) => Advanced Go programming course

# Response
{
  "id": "uuid-generated-id", 
  "name": "Go Expert Course",
  "description": "Advanced Go programming course"
}

# Exit Evans
> exit
```

### Using grpcurl

#### Create a Category
```bash
grpcurl -plaintext -d '{
  "name": "Programming",
  "description": "Programming courses"
}' localhost:50051 ui.CategoryService/CreateCategory
```

#### Create a Course
```bash
grpcurl -plaintext -d '{
  "name": "Go Expert",
  "description": "Advanced Go programming course"
}' localhost:50051 ui.CourseService/CreateCourse
```

## 🎯 Features

- **gRPC API**: High-performance RPC communication with Protocol Buffers
- **Clean Architecture**: Follows Ports and Adapters pattern
- **Code Generation**: Automatic Go code generation from Protocol Buffer definitions
- **CLI Interface**: Cobra-based command line interface
- **Configuration Management**: Viper-based configuration
- **Database Integration**: SQLite database with repository pattern
- **Category Management**: gRPC service for category operations
- **Course Management**: gRPC service for course operations
- **Type Safety**: Strong typing with Protocol Buffers
- **Cross-Platform**: Compatible with multiple programming languages

## 🔧 Configuration

Create a `.env` file based on `env.example`:

```env
DB_DRIVER=sqlite
DB_DSN=./app.db
PORT=8080
```

## 📄 License

This project is part of an educational challenge from the Go Expert course by Full Cycle.

## 🤝 Contributing

This is an educational project. Feel free to fork and experiment with the code!

## 📚 Learning Resources

- [gRPC Documentation](https://grpc.io/docs/)
- [Protocol Buffers Guide](https://protobuf.dev/)
- [gRPC-Go Documentation](https://grpc.io/docs/languages/go/)
- [Go Documentation](https://golang.org/doc/)
- [Cobra CLI](https://cobra.dev/)
- [Viper Configuration](https://github.com/spf13/viper)
- [grpcurl Tool](https://github.com/fullstorydev/grpcurl)
- [Evans gRPC Client](https://github.com/ktr0731/evans) - Interactive gRPC client