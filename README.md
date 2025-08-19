# Go Server Template

A production-ready Go HTTP server template with best practices, structured logging, graceful shutdown, and Docker support.

## Features

- 🚀 **Chi Router** - Fast and lightweight HTTP router
- 📝 **Structured Logging** - Context-aware logging with `slog`
- 🔧 **Environment Configuration** - Flexible env-based configuration
- ⏰ **Graceful Shutdown** - Proper server lifecycle management
- 🐳 **Docker Support** - Multi-stage Docker build with Docker Compose
- 🔄 **Live Reload** - Development support with Air
- 🏥 **Health Check** - Built-in health endpoint
- 🎯 **Request Tracing** - Request ID and trace ID middleware
- 🛡️ **Recovery Middleware** - Panic recovery with logging
- ⚡ **Production Ready** - Timeouts, security headers, and optimizations

## Quick Start

### Prerequisites

- Go 1.25+ 
- Docker & Docker Compose (optional)

### Local Development

1. **Clone the template:**
   ```bash
   git clone https://github.com/MarcieMarc425/go-server-template.git
   cd go-server-template
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Create environment file (optional):**
   ```bash
   cp .env.example .env
   ```

4. **Run the server:**
   ```bash
   # Using Go directly
   make run
   
   # Or with live reload (installs Air if needed)
   make watch
   ```

5. **Test the server:**
   ```bash
   curl http://localhost:8080/health
   ```

### Docker Deployment

1. **Build and run with Docker Compose:**
   ```bash
   make docker-run
   ```

2. **Stop the container:**
   ```bash
   make docker-down
   ```

## Configuration

The server uses environment variables for configuration with sensible defaults:

| Variable | Description | Default |
|----------|-------------|---------|
| `PORT` | Server port | `8080` |
| `DEPLOY_ENV` | Deployment environment (`local`, `production`) | `production` |
| `LOG_LEVEL` | Log level (`debug`, `info`, `warn`, `error`) | `info` |

### Example `.env` file:
```bash
PORT=3000
DEPLOY_ENV=local
LOG_LEVEL=debug
```

## Project Structure

```
go-server-template/
├── cmd/
│   ├── main.go              # Application entry point
│   └── server/
│       └── server.go        # HTTP server setup and routing
├── internal/
│   ├── env/
│   │   └── env.go          # Environment configuration
│   └── logger/
│       └── logger.go       # Structured logging setup
├── bin/                    # Compiled binaries
├── docker-compose.yml      # Docker Compose configuration
├── Dockerfile             # Multi-stage Docker build
├── Makefile               # Build and development commands
├── go.mod                 # Go module definition
└── README.md              # This file
```

## Available Commands

The project includes a Makefile with useful commands:

```bash
# Development
make run          # Run the server locally
make watch        # Run with live reload (Air)
make test         # Run tests
make tidy         # Format code and tidy modules

# Build
make build        # Build binary for macOS ARM64
make clean        # Remove built binaries

# Docker
make docker-run   # Build and start with Docker Compose
make docker-down  # Stop and remove containers
```

## API Endpoints

### Health Check
- **GET** `/health` - Returns server health status
  ```bash
  curl http://localhost:8080/health
  # Response: OK
  ```

## Logging

The server implements structured logging with different formats for development and production:

- **Local Development** (`DEPLOY_ENV=local`): Pretty-printed colored logs
- **Production** (`DEPLOY_ENV=production`): JSON formatted logs with trace IDs

### Log Levels

- `debug` - Detailed information for debugging
- `info` - General information about server operation
- `warn` - Warning messages for potential issues
- `error` - Error messages for failures

### Request Logging

All HTTP requests are automatically logged with:
- Request ID and Trace ID
- Method, path, and status code
- Response time and content length
- Request/response bodies (in local environment)
- Failed requests as curl commands for debugging

## Dependencies

### Core Dependencies
- **Chi Router** (`github.com/go-chi/chi/v5`) - HTTP router and middleware
- **Godotenv** (`github.com/joho/godotenv`) - Environment variable loading

### Logging Dependencies
- **HTTPLog** (`github.com/go-chi/httplog/v3`) - HTTP request logging
- **TraceID** (`github.com/go-chi/traceid`) - Request tracing
- **DevSlog** (`github.com/golang-cz/devslog`) - Pretty development logging

## Docker

### Multi-stage Build

The Dockerfile uses a multi-stage build for optimal image size:

1. **Builder stage** - Uses `golang:1.25-alpine` to compile the application
2. **Runtime stage** - Uses minimal `alpine:latest` with only the binary

### Docker Compose

The `docker-compose.yml` provides:
- Environment variable injection
- Port mapping (8080:8080)
- Restart policy
- Optional volume mounting for development

## Customization

### Adding New Routes

Add routes in `cmd/server/server.go`:

```go
func NewServer(cfg *env.Config) *Server {
    // ... existing setup ...
    
    r.Get("/api/users", handleGetUsers)
    r.Post("/api/users", handleCreateUser)
    
    return &Server{HTTPHandler: r}
}
```

### Adding Middleware

Add middleware in the router setup:

```go
r.Use(middleware.CORS(&middleware.CORSConfig{
    AllowedOrigins: []string{"*"},
    AllowedMethods: []string{"GET", "POST", "PUT", "DELETE"},
}))
```

### Environment Variables

Add new configuration in `internal/env/env.go`:

```go
type Config struct {
    LogConfig logConfig
    Port      string
    DeployEnv string
    DatabaseURL string  // New field
}
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Run `make test` and `make tidy`
6. Submit a pull request

## Acknowledgments

- Built with [Chi Router](https://github.com/go-chi/chi)
- Logging powered by Go's standard `slog` package
- Live reload with [Air](https://github.com/air-verse/air)