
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
