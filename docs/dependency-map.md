# KiranaConnect dependency map

This document describes the code currently in the repository. It is a map of the running REST application, not a plan for future features.

## Current backend architecture

KiranaConnect is one Go application using Gin and one MySQL database. It has handler, service and repository layers. The active REST API uses `/api/v1`.

The grocery routes manage **personal grocery items** linked to a user. Customer, vendor and shop tables exist in migrations, but the registered routes do not provide their marketplace workflows. GraphQL code is present, but its startup call in [main.go](../cmd/server/main.go) is commented out.

## Startup flow

In [cmd/server/main.go](../cmd/server/main.go), the application:

1. Loads settings from the environment and, if present, `.env`. It checks that the JWT secret is at least 32 characters.
2. Opens and pings the configured MySQL database, and sets connection-pool limits. If the connection fails, startup returns.
3. Runs the SQL migrations found under `internal/migrations`, recording applied versions in `schema_migrations`.
4. Creates the Gin router, applies CORS and registers Swagger routes only when enabled.
5. Creates the user, grocery, refresh-token and session repositories, plus a transaction manager, using the shared database connection.
6. Passes repositories and the transaction manager to services, then passes services to handlers.
7. Registers routes and starts the HTTP server on the configured application port.

## Dependency flow

Arrows show which component calls or uses another component. The public and protected route branches are alternatives, not consecutive steps.

```mermaid
flowchart TD
    Client["HTTP client"] --> Router["Gin router and CORS"]
    Router --> Public["Public auth routes"]
    Router --> Protected["Protected user and grocery routes"]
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

    UserRepo --> DB[("MySQL")]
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
| [Handlers](../internal/handler/) | Read and validate requests, call services, and convert results or errors into HTTP responses. Grocery handlers use the authenticated user ID. |
| [DTOs](../internal/dto/) | Define request and response fields and validation rules, such as required fields and length limits. |
| [Services](../internal/service/) | Coordinate application operations. The user service handles registration, login, refresh and logout. The grocery service handles personal grocery operations. |
| [Repositories](../internal/repo/) | Run SQL for users, groceries, sessions and refresh tokens. Grocery queries include the user ID for ownership. |
| [Models](../internal/models/) | Hold application data such as users, grocery items, sessions and refresh tokens. |
| [Responses and errors](../internal/response/) | Format success and error JSON. [Application errors](../internal/apperrors/) provide error values and codes used by handlers and middleware. |
| [JWT helpers](../pkg/jwt/) | Generate and validate access tokens, and generate and hash refresh tokens. |

A normal protected grocery request travels through the router, authentication middleware, grocery handler, grocery service and grocery repository. The repository queries MySQL, and the handler sends the response. Authentication middleware also queries the session and user repositories before the handler.

## Dependency injection and transactions

[main.go](../cmd/server/main.go) creates the dependencies and passes them into constructors. Handlers receive service interfaces. Services receive repository interfaces and a transaction manager. The authentication middleware receives user and session repository interfaces directly.

[TransactionManager](../internal/infra/transaction_manager.go) begins a SQL transaction, runs the service's callback and commits when it succeeds. A deferred rollback is attempted if the transaction has not completed. For example, login stores a session and refresh-token hash in one transaction; refresh rotation updates the old token and stores the replacement in one transaction.

User registration and update, plus grocery creation, update and removal, also use the transaction manager. Repository methods receive the transaction for these writes. Read operations generally use the shared database connection directly.

## Database and configuration

- [Configuration](../internal/config/config.go) loads environment values and optionally `.env`: application port, database connection settings, JWT settings, session lifetime and the Swagger flag. No actual secret values are recorded here.
- [Database setup](../internal/database/database.go) uses Go's `database/sql` with the MySQL driver and a shared connection pool.
- [Migrations](../migrations/migration.go) read the numbered `.up.sql` files and track applied versions.
- [Docker Compose](../docker-compose.yaml) defines an app container and a MySQL container with a named data volume.
- [Swagger UI](../internal/swaggerui/swagger.go) serves the embedded [OpenAPI document](../api/swagger.yaml) only when `SWAGGER_ENABLED=true`.

## Authentication request flow

1. **Register:** the handler validates the request. The user service starts a transaction, and the user repository hashes the password with bcrypt and inserts the user.
2. **Login:** the service looks up the user, checks the password and active status, then creates an access JWT and a random refresh token. It saves a new session and the refresh-token hash together. The tokens are returned after the transaction succeeds.
3. **Protected request:** middleware validates the Bearer access JWT and its user and session IDs. It reads the session and user from MySQL, checks session ownership, expiration and revocation, and checks that the user is active. It then supplies the identity to the handler.
4. **Refresh:** the service hashes and looks up the supplied refresh token. It checks the token and user, locks the session row, revokes the old token and saves a new token hash in a transaction. A replacement token's expiry is capped at the session expiry. Reuse of a token revoked for rotation triggers session and remaining-token revocation.
5. **Logout:** the service looks up the refresh-token hash, locks its session and revokes that session and its remaining refresh tokens in a transaction. An unknown token is treated as a successful logout.

See [authentication.md](features/authentication.md) for the existing feature notes.

## Future improvements

These are observations about the current code, not implemented changes:

- **Grocery lookup:** `GetByID()` uses explicit SQL columns matching the `Scan()` order. UUID conversion and ownership filtering are verified. Uncached repository tests and all six real MySQL grocery regression scenarios passed across the verification sequence. Create/list passed before rebuild; lookup initially failed on the old image and passed after rebuilding. Missing, invalid and cross-user lookup checks passed on the rebuilt image. Testing used dedicated accounts in the development database rather than an isolated database.
- **Migrations:** the runner uses a path relative to the working directory, and applies each migration before separately recording its version. Review missing-file detection, interrupted migrations and concurrent startup before running multiple instances.
- **Database load:** each protected request reads both the session and user. Measure the cost as traffic grows while preserving immediate session checks.
- **Dependency boundaries:** middleware talks directly to repositories, and service transaction callbacks use `*sql.Tx`. Review these boundaries if they make future testing or changes difficult.
- **CORS:** the current configuration allows any origin. Review allowed origins before public deployment.
