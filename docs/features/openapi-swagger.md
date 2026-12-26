# F0.2 — OpenAPI and Swagger Documentation

Last updated: 2026-12-19
Status: Implemented; Part 03 YAML parsing, route parity and documented Request ID header tests passed. Full independent semantic validation/runtime contract matrix remains pending.
Roadmap: [Part 01 / historical F0.2](../ROADMAP.md) · [Project state](../PROJECT_STATE.md)

## 1. Purpose

OpenAPI is a machine-readable contract that describes how clients communicate with our backend. Swagger UI displays that contract as interactive API documentation. This helps developers test APIs and allows the future React application to use consistent request and response types.

## 2. Implementation evidence

The developer supplied the OpenAPI YAML and a repository Explorer screenshot. The specification declares OpenAPI 3.0.3, API version 1.0.0, title KiranaConnect API and a relative server URL (`/`). Configure the actual application base URL when importing into an API client.

| File | Purpose |
|---|---|
| `api/swagger.yaml` | API specification |
| `api/swagger.go` | Swagger-related Go integration |
| `internal/swaggerui/swagger.go` | Swagger UI implementation |
| `internal/swaggerui/swagger_test.go` | Swagger UI test file |

Swagger UI was opened at `http://localhost:1711/swagger/index.html` in the PostgreSQL Docker environment. The uncached Go suite including Swagger tests passed before these final YAML edits.

## 3. Documented API operations

| Method | Route | Purpose |
|---|---|---|
| POST | `/api/v1/auth/register` | Register an account |
| POST | `/api/v1/auth/login` | Log in |
| POST | `/api/v1/auth/refresh` | Rotate refresh token |
| POST | `/api/v1/auth/logout` | Log out of a session |
| GET | `/api/v1/users/me` | Get current user profile |
| PATCH | `/api/v1/users/me` | Update current user profile |
| POST | `/api/v1/groceries` | Create a grocery item |
| GET | `/api/v1/groceries` | List grocery items |
| GET | `/api/v1/groceries/{id}` | Get a grocery item |
| PATCH | `/api/v1/groceries/{id}` | Update a grocery item |
| DELETE | `/api/v1/groceries/{id}` | Remove a grocery item |

The specification documents 11 operations. Authentication endpoints are public; profile and grocery endpoints declare JWT Bearer authentication. The old account deletion route is not present in this specification; the runtime route list also excludes it.

## 4. API response contract

The following examples reflect the updated YAML. Selected runtime responses were verified in Parts 01–03; full runtime contract coverage remains pending.

Login or refresh success (HTTP 200):

```json
{"message":"login successful","data":{"access_token":"example-access-token","refresh_token":"example-refresh-token"}}
```

Grocery list success (HTTP 200):

```json
{"message":"grocery items list fetched successfully","data":[],"meta":{"total_count":0}}
```

Error example (HTTP 401):

```json
{"error":{"code":"INVALID_SESSION","message":"invalid or expired session"}}
```

Create operations document HTTP 201. The specification also defines HTTP 400, 401, 403, 404, 409 and 500 where applicable. Reusable schemas cover requests, profile, tokens, grocery items, list metadata and errors. Grocery IDs use UUID format; grocery list currently has no pagination or filters. Refresh rotation requires clients to replace the old refresh token.

Part 03 contract additions: strict request JSON schemas, byte-aware password policy (72 UTF-8 bytes enforced by Go; OpenAPI maxLength measures characters), normalized email/text, UTC grocery timestamps, integer INR paise, canonical grocery UUIDs, duplicate 409 and successful unchanged PATCH semantics. Every documented success/error response references the reusable X-Request-ID header. Current grocery list is still unpaginated. Pagination remains planned. [Part 05](05-auth-rate-limiting.md) activates 429 on login, register and refresh with Retry-After, Cache-Control and X-Request-ID.

## 5. Verification checklist

- [x] OpenAPI YAML parsed successfully.
- [x] All 11 API operations and Bearer security scheme identified.
- [x] Swagger UI integration verified.
- [x] OpenAPI 3.0.3 validation passed during the audit.
- [x] Uncached Go tests and Swagger route parity tests passed.
- [x] Swagger UI loaded successfully.
- [x] Real MySQL grocery regression tests passed.
- [x] Cross-user resource ownership verified.
- [x] Invalid UUID validation verified using cURL.
- [ ] Hoppscotch import verification.
- [ ] Complete runtime contract testing for all API operations.

Historical Part 01 testing completed on 2026-12-02 using dedicated test accounts in the existing development database, not an isolated database. Part 03 used a separate PostgreSQL test instance.


## 6. Maintenance rules

Update `api/swagger.yaml` whenever an API changes. Keep operation IDs stable, use reusable schemas, document authentication and status codes, and use fake tokens/passwords in examples. Include contract checks in feature PRs. The React API client can use types generated from or maintained against the specification.

## 7. Concepts learned

API contracts, OpenAPI vs Swagger UI, reusable schemas, Bearer authentication, API versioning, contract testing and frontend/backend integration.

## 8. Next feature

After Part 03 closure, follow Part 04 — Automated authentication and session tests. No API contract changes were made in Part 01; Part 03 conventions are recorded in the feature report.

## Part 02 update (2026-12-12)

Swagger opened on fresh PostgreSQL Docker environment; all 11 routes registered and uncached route-parity tests passed. Core REST flows were exercised. Duplicate email conflict returned; code maps duplicate email and phone to 409. The updated YAML documents 409 for registration/profile updates and 404 for profile updates; rerun validation before PR; full contract validation and Hoppscotch import remain pending. See [Part 02 report](02-safe-migrations.md).

## Part 03 update (2026-12-19)

The updated api/swagger.yaml was supplied and locally parsed. All 11 operations and 55 existing status mappings were preserved; local references resolved; TestDocumentationRoutes, TestDocumentedOperationsMatchRegisteredRoutes and TestDocumentedRequestIDHeaders passed. Handler and repository regressions passed. The 2026-12-19 isolated PostgreSQL acceptance run passed all 15 checks, including 201 registration and grocery creation, 200 unchanged updates, cross-user grocery 404s, rejection of uppercase ITEM_NAME and null quantity, and zero price verified in PostgreSQL. Part 03 implementation and acceptance testing are complete; commit, PR, CI and merge remain pending. Full independent OpenAPI semantic validation and exhaustive live request/response comparisons are not claimed. See [Part 03 report](03-api-conventions.md) for observed runtime evidence and pending verification.
