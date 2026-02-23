# Blog Service API

A lightweight REST API service built with Go and the Gin framework. This service provides blog-related functionality with a clean, modular architecture.

## Features

- RESTful API built with Gin framework
- Modular architecture (handlers, routes, main)
- Comprehensive unit tests
- Environment-based configuration
- Production-ready error handling

## Prerequisites

- Go 1.21 or higher
- Git

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd blog-service-api
```

2. Install dependencies:
```bash
go mod tidy
```

## Running the Service

### Development Mode

Start the server in development mode (with detailed logging):

```bash
go run main.go
```

The service will start on `http://localhost:8080` by default.

### Production Mode

Build and run the optimized binary:

```bash
# Build the binary
go build -o blog-service-api

# Run the binary
./blog-service-api
```

### Custom Port

Set a custom port using the `PORT` environment variable:

```bash
PORT=3000 go run main.go
```

### Gin Mode

Control the Gin framework mode:

```bash
# Development mode (verbose logging)
GIN_MODE=debug go run main.go

# Production mode (minimal logging)
GIN_MODE=release go run main.go
```

## API Endpoints

### Hello Endpoint

Returns a greeting message with timestamp and service information.

**Request:**
```
GET /api/hello
```

**Response:**
```json
{
  "message": "Hello, World!",
  "timestamp": "2024-01-15T10:30:00Z",
  "service": "blog-service-api"
}
```

**Example using curl:**
```bash
curl http://localhost:8080/api/hello
```

**Example using httpie:**
```bash
http GET http://localhost:8080/api/hello
```

## Testing

### Run All Tests

```bash
go test ./...
```

### Run Tests with Coverage

```bash
go test ./... -cover
```

### Run Tests with Detailed Coverage Report

```bash
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Run Specific Package Tests

```bash
go test ./handlers
```

## Project Structure

```
blog-service-api/
├── main.go              # Application entry point
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
├── .gitignore           # Git ignore rules
├── README.md            # This file
├── handlers/            # Request handlers
│   ├── hello.go         # Hello endpoint handler
│   └── hello_test.go    # Handler tests
└── routes/              # Route definitions
    └── routes.go        # API route configuration
```

## Development

### Adding New Endpoints

1. Create a new handler in `handlers/` directory:
```go
package handlers

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

func NewEndpoint(c *gin.Context) {
    c.JSON(http.StatusOK, gin.H{"message": "New endpoint"})
}
```

2. Add the route in `routes/routes.go`:
```go
api.GET("/new-endpoint", handlers.NewEndpoint)
```

3. Add tests in `handlers/new_endpoint_test.go`

### Code Style

This project follows standard Go conventions:
- Use `gofmt` for formatting
- Follow effective Go guidelines
- Write tests for all handlers
- Use descriptive variable and function names

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `GIN_MODE` | Gin framework mode (debug/release) | `debug` |

## Troubleshooting

### Port Already in Use

If you see an error like `bind: address already in use`:

```bash
# Find the process using the port
lsof -i :8080

# Kill the process
kill -9 <PID>

# Or use a different port
PORT=3000 go run main.go
```

### Go Module Issues

If you encounter module-related errors:

```bash
# Clean module cache
go clean -modcache

# Re-download dependencies
go mod download

# Verify dependencies
go mod verify
```

### Import Path Issues

If you cloned this repository to a different location, update the module path in `go.mod` and all import statements to match your repository URL.

## Building for Production

### Build Optimized Binary

```bash
go build -ldflags="-s -w" -o blog-service-api
```

### Cross-Platform Builds

```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o blog-service-api-linux

# macOS
GOOS=darwin GOARCH=amd64 go build -o blog-service-api-macos

# Windows
GOOS=windows GOARCH=amd64 go build -o blog-service-api.exe
```

## Performance Testing

### Using Apache Bench

```bash
# Install Apache Bench (if not already installed)
# macOS: brew install httpd
# Ubuntu: sudo apt-get install apache2-utils

# Run basic load test
ab -n 1000 -c 10 http://localhost:8080/api/hello
```

### Using wrk

```bash
# Install wrk
# macOS: brew install wrk
# Ubuntu: git clone https://github.com/wg/wrk && cd wrk && make

# Run load test
wrk -t4 -c100 -d30s http://localhost:8080/api/hello
```

## License

[Specify your license here]

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Support

For issues and questions, please open an issue in the repository.
