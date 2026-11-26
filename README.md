
# Ouroboros

Ouroboros is a MySQL database schema synchronization tool written in Go.

It is designed to inspect, compare, and track schema changes across database servers, with controlled synchronization workflows planned for future milestones.

## Current Scope

The initial milestone focuses on:

- Connecting to MySQL 8 databases.
- Inspecting database schemas.
- Detecting and comparing schema changes.
- Displaying detected changes.
- Supporting manual and scheduled scans.

Schema changes will initially be detected and displayed without automatically executing DDL statements.

## Technology Stack

- Go
- MySQL 8
- HTTP API
- Git

## Project Structure

- `cmd/server` - Application entry point.
- `internal/config` - Application configuration.
- `internal/database` - Database connectivity.
- `internal/schema` - Schema inspection.
- `internal/changes` - Schema comparison and change detection.
- `internal/api` - HTTP API.
- `internal/worker` - Background scanning.

## Requirements

- Go 1.27+
- MySQL 8

## Running Locally

```bash
go run ./cmd/server
```

## Running Tests

```bash
go test ./...
```

## License

TBD

## Application

### Configuration

The application reads configuration from environment variables.

| Variable | Default | Description |
|---|---|---|
| PORT | 8080 | HTTP server port |
| LOG_LEVEL | info | Logging level: debug, info, warn, error |
| SHUTDOWN_TIMEOUT | 10s | Graceful shutdown timeout |

### Run Locally

Load environment variables:

```bash
set -a
source .env
set +a
```

Start the application:

```bash
go run ./cmd/server
```

### Health Check

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{"status":"ok"}
```

### Build

```bash
go build -o bin/ouroboros ./cmd/server
```

### Graceful Shutdown

The application handles SIGINT and SIGTERM signals.

It stops accepting new HTTP connections and waits for active requests to finish, subject to the configured shutdown timeout.
