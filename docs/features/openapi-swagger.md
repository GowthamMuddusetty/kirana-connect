# F0.2 — OpenAPI and Swagger Documentation

Last updated: 2026-12-02
Status: Implemented and verified. OpenAPI validation, route parity tests, Swagger UI and real MySQL grocery regression tests passed.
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

The exact Go implementation, UI URL and test execution results have not been inspected.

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

The specification documents 11 operations. Authentication endpoints are public; profile and grocery endpoints declare JWT Bearer authentication. The old account deletion route is not present in this specification; verify actual routing.

## 4. API response contract

The following examples reflect the supplied YAML. Selected grocery and authentication responses were verified in Part 01; full runtime contract coverage remains pending.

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

Create operations document HTTP 201. The specification also defines HTTP 400, 401, 403, 404 and 500 where applicable. Reusable schemas cover requests, profile, tokens, grocery items, list metadata and errors. Grocery IDs use UUID format; grocery list currently has no pagination or filters. Refresh rotation requires clients to replace the old refresh token.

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

Testing completed on 2026-12-02 using dedicated test accounts in the existing development database, not an isolated database.


## 6. Maintenance rules

Update `api/swagger.yaml` whenever an API changes. Keep operation IDs stable, use reusable schemas, document authentication and status codes, and use fake tokens/passwords in examples. Include contract checks in feature PRs. The React API client can use types generated from or maintained against the specification.

## 7. Concepts learned

API contracts, OpenAPI vs Swagger UI, reusable schemas, Bearer authentication, API versioning, contract testing and frontend/backend integration.

## 8. Next feature

After Part 01 closure, follow Part 02 — Safe migrations and reproducible local environments. API convention fixes and full contract coverage are planned for Part 03 and later testing parts. No API contract changes were made in Part 01.
