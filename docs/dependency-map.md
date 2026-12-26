# KiranaConnect dependency map

This document describes the code currently in the repository. It is a map of the running REST application, not a plan for future features.

## Current backend architecture

KiranaConnect is one Go application using Gin and one PostgreSQL database. It has handler, service and repository layers. The active REST API uses `/api/v1`.

The grocery routes manage **personal grocery items** linked to a user. Customer, vendor and shop tables exist in migrations, but the registered routes do not provide their marketplace workflows. GraphQL is not mounted; its three grocery resolvers explicitly return disabled errors.

## Startup flow

In [cmd/server/main.go](../cmd/server/main.go), the application:

1. Loads settings from the environment and, if present, `.env.local`. It checks that the JWT secret is at least 32 characters.
2. Opens and pings the configured PostgreSQL database, and sets connection-pool limits. If the connection fails, startup returns.
3. Runs the SQL migrations found under `internal/migrations`, validating checksums/history and applying each pending migration with its tracking row in one transaction under an advisory lock.
4. Creates the Gin router, registers RequestIDMiddleware before CORS and application routes, applies CORS (exposes X-Request-ID and Retry-After) and registers Swagger routes only when enabled.
5. Creates the user, grocery, refresh-token and session repositories, plus a transaction manager, using the shared database connection.
6. Passes repositories and the transaction manager to services, then passes services to handlers.
7. The user handler applies [Part 05 limits](features/05-auth-rate-limiting.md) before auth service calls. The server registers routes and starts the HTTP server on the configured application port.
8. Handles shutdown signals, shuts down HTTP and closes the DB pool.

## Dependency flow

Arrows show which component calls or uses another component. The public and protected route branches are alternatives, not consecutive steps.

```mermaid
flowchart TD
    Client["HTTP client"] --> Router["Gin router"]
    Router --> RequestID["Request ID middleware"]
    RequestID --> CORS["CORS"]
    CORS --> Public["Public auth routes"]
    CORS --> Protected["Protected user and grocery routes"]
    Protected --> Auth["Authentication middleware"]
    Public --> UserHandler["User handler"]
    Auth --> UserHandler
    Auth --> GroceryHandler["Grocery handler"]
    UserHandler --> UserService["User service"]
    GroceryHandler --> GroceryService["Grocery service"]

    Auth --> JWT["JWT helpers"]
    Auth --> UserRepo["User repository"]
    Auth --> SessionRepo["Session repository"]
    UserService --> JWT
    UserService --> UserRepo
    UserService --> SessionRepo
    UserService --> RefreshRepo["Refresh-token repository"]
    GroceryService --> GroceryRepo["Grocery repository"]
    UserService --> Tx["Transaction manager"]
    GroceryService --> Tx

    UserRepo --> DB[("PostgreSQL")]
    SessionRepo --> DB
    RefreshRepo --> DB
    GroceryRepo --> DB
    Tx --> DB
```

Startup also connects configuration, migrations and the optional Swagger UI. These are omitted from the request diagram for clarity.

## Routes and application layers

| Layer or package | Current responsibility |
|---|---|
| [Routes](../internal/handler/routes.go) | Connect HTTP methods and paths to handlers. `/auth/register`, `/auth/login`, `/auth/refresh` and `/auth/logout` are public. `/users/me` and `/groceries` routes use authentication middleware. |
| [Middleware](../internal/middleware/auth.go) | Check the access token, session and user before a protected handler runs. It puts the user ID and email in the Gin context. |
| [Request ID middleware](../internal/middleware/request_id.go) and [logger](../pkg/logger/request.go) | Generate server UUIDs, expose X-Request-ID and attach request IDs to scoped error logs. |
| [Handlers](../internal/handler/) | Decode strict JSON, normalize then validate, call services and convert results or errors into HTTP responses. Grocery handlers use the authenticated user ID. |
| [DTOs](../internal/dto/) | Define request and response fields, normalization and validation, including the 72-byte bcrypt bound. |
| [Services](../internal/service/) | Coordinate application operations. The user service handles registration, login, refresh and logout. The grocery service handles personal grocery operations. |
| [Repositories](../internal/repo/) | Run SQL for users, groceries, sessions and refresh tokens. Grocery queries include the user ID for ownership. |
| [Models](../internal/models/) | Hold application data such as users, grocery items, sessions and refresh tokens. |
| [Responses and errors](../internal/response/) | Format success and error JSON. [Application errors](../internal/apperrors/) provide error values and codes used by handlers and middleware. |
| [JWT helpers](../pkg/jwt/) | Generate and validate access tokens, and generate and hash refresh tokens. |

A normal protected grocery request travels through the router, request ID and CORS middleware, authentication middleware, grocery handler, grocery service and grocery repository. The repository queries PostgreSQL, and the handler sends the response. Authentication middleware also queries the session and user repositories before the handler.

## Dependency injection and transactions

[main.go](../cmd/server/main.go) creates the dependencies and passes them into constructors. Handlers receive service interfaces. Services receive repository interfaces and a transaction manager. The authentication middleware receives user and session repository interfaces directly.

[TransactionManager](../internal/infra/transaction_manager.go) begins a SQL transaction, runs the service's callback and commits when it succeeds. A deferred rollback is attempted if the transaction has not completed; unexpected rollback errors are joined with the original failure. For example, login stores a session and refresh-token hash in one transaction; refresh rotation updates the old token and stores the replacement in one transaction.

User registration and update, plus grocery creation, update and removal, also use the transaction manager. Repository methods receive the transaction for these writes. Read operations generally use the shared database connection directly.

## Database and configuration

- [Configuration](../internal/config/config.go) loads environment values and optionally `.env.local`: application port, database connection settings, JWT settings, session lifetime and the Swagger flag. No actual secret values are recorded here.
- [Database setup](../internal/database/database.go) uses Go's `database/sql` with the pgx stdlib driver and a shared connection pool.
- [Migrations](../migrations/migration.go) read the numbered `.up.sql` files and validate and track applied versions and SHA-256 checksums under a session advisory lock.
- [Docker Compose](../docker-compose.yaml) defines an app container and a PostgreSQL 17 container with a named data volume, localhost DB port, readiness healthcheck, IST SQL display configuration and `.env.docker`.
- [Swagger UI](../internal/swaggerui/swagger.go) serves the embedded [OpenAPI document](../api/swagger.yaml) only when `SWAGGER_ENABLED=true`.

## Authentication request flow

1. **Register:** the handler validates the request. The user service starts a transaction, and the user repository hashes the password with bcrypt and inserts the user.
2. **Login:** the service looks up the user, checks the password and active status, then creates an access JWT and a random refresh token. It saves a new session and the refresh-token hash together. The tokens are returned after the transaction succeeds.
3. **Protected request:** middleware validates the Bearer access JWT and its user and session IDs. It reads the session and user from PostgreSQL, checks session ownership, expiration and revocation, and checks that the user is active. It then supplies the identity to the handler.
4. **Refresh:** the service hashes and looks up the supplied refresh token. It checks the token and user, locks the session row, revokes the old token and saves a new token hash in a transaction. A replacement token's expiry is capped at the session expiry. Reuse of a token revoked for rotation triggers session and remaining-token revocation.
5. **Logout:** the service looks up the refresh-token hash, locks its session and revokes that session and its remaining refresh tokens in a transaction. An unknown token is treated as a successful logout.

See [authentication.md](features/authentication.md) for the existing feature notes.

## Future improvements

These are observations about the current code, not implemented changes:

- **Grocery lookup:** Explicit columns, native UUIDs and owner filters. All 15 isolated PostgreSQL acceptance checks passed: unchanged grocery updates returned HTTP 200, and cross-user GET, PATCH and DELETE returned HTTP 404. The owner retrieved the original values afterward, verifying ownership and data integrity. See [Part 03 report](features/03-api-conventions.md).
- **Migrations:** Safe transactional runner and recovery tested; fresh-only PostgreSQL transition. See [Part 02](features/02-safe-migrations.md) for limitations.

- **Database load:** each protected request reads both the session and user. Measure the cost as traffic grows while preserving immediate session checks.
- **Dependency boundaries:** middleware talks directly to repositories, and service transaction callbacks use `*sql.Tx`. Review these boundaries if they make future testing or changes difficult.
- **CORS:** the current configuration allows any origin. Review allowed origins before public deployment.
