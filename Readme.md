# KiranaConnect

A hyperlocal grocery marketplace built using Go, Gin, PostgreSQL, Docker and REST APIs.

## Technology Stack

- Go and Gin
- PostgreSQL 17
- Docker and Docker Compose
- JWT and session-based authentication
- REST and OpenAPI 3.0
- GitHub Actions

## Run the Application

Copy `.env.example` to `.env.local` and `.env.docker`. Set private database credentials and a random JWT secret in both files. Use `DB_HOST=localhost` in `.env.local` and `DB_HOST=postgres` in `.env.docker`; use port 5432 in both. Keep `DB_SSL_MODE=disable` only for local development.

The following commands use Docker configuration explicitly.

```powershell
docker compose --env-file .env.docker up -d --build
```

Check running containers:

```powershell
docker compose --env-file .env.docker ps
```

Stop containers when not in use:

```powershell
docker compose --env-file .env.docker stop
```

## Connect to PostgreSQL

```powershell
docker exec -it postgres psql -U YOUR_DB_USER -d YOUR_DB_NAME
```

Replace the placeholders with your configured database user and database name.

For host-based Go development, start only PostgreSQL with `docker compose --env-file .env.docker up -d postgres`, stop any app container using the same port, and run `go run ./cmd/server` from the repository root. The app loads `.env.local`.

This PostgreSQL baseline requires a fresh PostgreSQL database; it does not migrate existing MySQL data. Preserve valuable databases and plan an explicit data migration. Never edit applied migration files in retained environments.


## Generate JWT Secret

```powershell
$bytes = New-Object byte[] 32
$rng = [System.Security.Cryptography.RandomNumberGenerator]::Create()
$rng.GetBytes($bytes)
$rng.Dispose()
[Convert]::ToBase64String($bytes)
```

Save the generated secret in `JWT_SECRET` inside your private `.env.local` and `.env.docker` files. Never commit credentials or secrets.

## REST API Documentation

The OpenAPI specification is available at `api/swagger.yaml`.

Enable Swagger locally by setting `SWAGGER_ENABLED=true` in `.env.docker` (or `.env.local` for host runs) and recreating the application container.

- Swagger UI: `http://localhost:1711/swagger/index.html`
- OpenAPI YAML: `http://localhost:1711/swagger/openapi.yaml`

Replace port `1711` if your configured `APP_PORT` differs.

Swagger UI requires internet access to load its CDN assets.

Protected APIs require a Bearer access token. Refresh and logout accept a refresh token in the request body.

## GraphQL

GraphQL code exists but is currently disabled. REST is the active API interface.

## Project Documentation

- [Roadmap](docs/ROADMAP.md)
- [Project State](docs/PROJECT_STATE.md)
- [Project Audit](docs/PROJECT_AUDIT.md)
- [Database Schema](docs/database-schema.md)
- [Dependency Map](docs/dependency-map.md)
- [Authentication](docs/features/authentication.md)
- [OpenAPI and Swagger](docs/features/openapi-swagger.md)
- [Part 02 — Safe migrations](docs/features/02-safe-migrations.md)
- [PostgreSQL decision](docs/decisions/002-postgresql-migrations.md)
