# KiranaConnect

A hyperlocal grocery marketplace built using Go, Gin, MySQL, Docker and REST APIs.

## Technology Stack

- Go and Gin
- MySQL 8
- Docker and Docker Compose
- JWT and session-based authentication
- REST and OpenAPI 3.0
- GitHub Actions

## Run the Application

Configure your local `.env` file before starting the application.

```powershell
docker compose up -d --build
```

Check running containers:

```powershell
docker compose ps
```

Stop containers when not in use:

```powershell
docker compose stop
```

## Connect to MySQL

```powershell
docker exec -it mysql mysql -u YOUR_DB_USER -p YOUR_DB_NAME
```

Enter your configured database password when prompted.


## Generate JWT Secret

```powershell
$bytes = New-Object byte[] 32
[System.Security.Cryptography.RandomNumberGenerator]::Create().GetBytes($bytes)
[Convert]::ToBase64String($bytes)
```

Save the generated secret in `JWT_SECRET` inside your private `.env` file. Never commit credentials or secrets.

## REST API Documentation

The OpenAPI specification is available at `api/swagger.yaml`.

Enable Swagger locally by setting `SWAGGER_ENABLED=true` in `.env` and recreating the application container.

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
