# Blog Service API

A Go backend service for the blog platform, built with Gin framework, PostgreSQL, and Redis.

## Prerequisites

- Go 1.22 or later
- Docker and Docker Compose
- (Optional) golangci-lint for linting

## Getting Started

1. Clone the repository:
   ```bash
   git clone https://github.com/chituenguyen/blog-service-api.git
   cd blog-service-api
   ```

2. Copy the environment file:
   ```bash
   cp .env.example .env
   ```

3. Start the dependencies (PostgreSQL and Redis):
   ```bash
   make docker-up
   # or: docker-compose up -d
   ```

4. Run the application:
   ```bash
   make run
   # or: go run cmd/api/main.go
   ```

5. Test the health endpoint:
   ```bash
   curl http://localhost:8080/health
   # Response: {"message":"hello-world"}
   ```

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check endpoint |

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | HTTP server port |
| `POSTGRES_HOST` | `localhost` | PostgreSQL host |
| `POSTGRES_PORT` | `5432` | PostgreSQL port |
| `POSTGRES_USER` | `blog_admin` | PostgreSQL username |
| `POSTGRES_PASSWORD` | `blog_password` | PostgreSQL password |
| `POSTGRES_DB` | `blog` | PostgreSQL database name |
| `POSTGRES_SSLMODE` | `disable` | PostgreSQL SSL mode |
| `REDIS_HOST` | `localhost` | Redis host |
| `REDIS_PORT` | `6379` | Redis port |
| `REDIS_PASSWORD` | (empty) | Redis password |
| `REDIS_DB` | `0` | Redis database number |

## Project Structure

```
blog-service-api/
├── cmd/
│   └── api/
│       └── main.go          # Application entrypoint
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration loading
│   ├── database/
│   │   ├── postgres.go      # PostgreSQL connection
│   │   └── redis.go         # Redis connection
│   ├── handler/
│   │   └── health.go        # HTTP handlers
│   └── server/
│       └── server.go        # HTTP server setup
├── .env.example             # Environment template
├── .gitignore
├── docker-compose.yml       # Local development services
├── go.mod
├── go.sum
├── Makefile
└── README.md
```

## Development Commands

```bash
# Run the application
make run

# Build binary
make build

# Run tests
make test

# Run linter
make lint

# Start Docker services
make docker-up

# Stop Docker services
make docker-down

# Tidy dependencies
make tidy
```

## License

MIT
