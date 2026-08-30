# URL Shortener

A simple URL shortener service written in Go following Clean Architecture principles.

## Features

- Create short URLs with automatic or custom short codes
- Configurable TTL (time-to-live) for links
- Redirect with click tracking
- In-memory storage (easily replaceable with PostgreSQL)
- Graceful shutdown and proper error handling

## Architecture

```
cmd/server/           # Entry point, dependency wiring
internal/
├── entity/           # Domain entities (pure, no dependencies)
├── usecase/          # Business logic (use cases + ports)
├── adapter/
│   ├── handler/      # HTTP handlers
│   └── repository/   # Repository implementations
└── infrastructure/   # Config, router, external concerns
```

## Quick Start

```bash
# Build
make build

# Run
./bin/url-shortener

# Or directly
go run ./cmd/server
```

Server starts on `http://localhost:8080`

## API Endpoints

### Create Short URL

```bash
POST /api/shorten
Content-Type: application/json

{
  "original_url": "https://example.com/very/long/url",
  "custom_code": "mycode",      # optional, 3-20 alphanumeric chars
  "ttl_seconds": 3600           # optional, time to live in seconds
}
```

Response:
```json
{
  "short_code": "mycode",
  "short_url": "http://localhost:8080/mycode",
  "original_url": "https://example.com/very/long/url",
  "expires_at": "2026-08-30T19:22:41+03:00"
}
```

### Redirect

```bash
GET /{short_code}
```

Returns `301 Moved Permanently` with `Location` header.

### Health Check

```bash
GET /health
```

Returns `200 OK` with body `OK`.

## Configuration

Via environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `HTTP_PORT` | `:8080` | Server listen address |
| `READ_TIMEOUT` | `5s` | HTTP read timeout |
| `WRITE_TIMEOUT` | `10s` | HTTP write timeout |
| `IDLE_TIMEOUT` | `120s` | HTTP idle timeout |

## Example Usage

```bash
# Create short URL
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"original_url": "https://github.com"}'

# Create with custom code
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"original_url": "https://google.com", "custom_code": "go"}'

# Create with TTL (1 hour)
curl -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"original_url": "https://example.com", "ttl_seconds": 3600}'

# Redirect
curl -v http://localhost:8080/go
```

## Development

```bash
# Run tests
make test

# Lint
make lint

# Format code
make fmt

# Clean build artifacts
make clean
```

## Project Structure Details

- **Entity** (`internal/entity/url.go`): Core domain model with business rules (expiration, click counting)
- **Use Cases** (`internal/usecase/`): `ShortenUseCase` and `RedirectUseCase` orchestrate operations
- **Ports** (`internal/usecase/port.go`): Repository interface defined where consumed
- **Adapters** (`internal/adapter/`): HTTP handler + in-memory repository implementation
- **Infrastructure** (`internal/infrastructure/`): Config loading, HTTP router setup

## License

MIT