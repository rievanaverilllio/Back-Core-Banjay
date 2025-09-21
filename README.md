# back-core-banjay

Minimal Go layout for Banjay back-end core.

## Prerequisites
- Go 1.22+
- PostgreSQL (optional for now)

## Run

PowerShell examples:

```powershell
# API service
$env:HTTP_PORT = "8080"; go run ./app/api-user

# Worker/consumer
go run ./app/consumer-user

# Log tool
go run ./app/tool-logfmt
```

## Config

Environment variables:
- `APP_ENV` (default: development)
- `HTTP_PORT` (default: 8080)
- `DATABASE_URL` (default: postgres://postgres:postgres@localhost:5432/banjay?sslmode=disable)

## Migrations

Place SQL files in `migrations/` and apply using your preferred tool (e.g. golang-migrate).
