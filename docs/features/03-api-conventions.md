# Part 03 — Finish API conventions and fix functional errors

Last reviewed: 2026-12-19
Status: Implementation and Part 03 acceptance testing complete. Git review, commit, PR, CI and merge remain pending.
Prerequisite: Part 02 completed for progression with documented limitations (PR #20).
Next milestone after acceptance and merge: Part 04 — Automated authentication and session tests.

## 1. Business goal and scope

Provide a stable, predictable REST contract for the future React client and prevent incorrect error responses for valid requests. Preserve user ownership, session authorization, the existing response envelope and all 11 registered API operations. This part is not a production-readiness certification.

## 2. Implementation and files

| File / group | Change |
|---|---|
| `internal/dto/validation.go`, `user.go`, `auth.go` | Register a byte-aware password validator; registration requires at least eight characters and both registration/login reject passwords over 72 UTF-8 bytes. |
| `internal/dto/normalization.go` | Trim name, phone, item name and category; trim and lowercase email. Normalize only supplied PATCH fields. Never trim passwords or refresh tokens. |
| `internal/dto/grocery.go`, `internal/models/grocery.go` | Document integer price as INR paise. Keep field name and types. |
| `internal/handler/request_validation.go` | Decode JSON, reject unknown fields and trailing JSON values, normalize, then validate. Preserve decoder errors internally; bind errors use safe HTTP 400 messages. Reuse existing response helpers. |
| `internal/handler/user_handler.go`, `grocery_handler.go` | Use shared binding helper; canonicalize grocery UUIDs; retain existing ownership, conflict, missing-resource and generic-500 mapping; add request-correlated error logs. |
| `internal/repo/grocery_list/repository.go` | Normalize returned `AddedDate` to UTC in Create, List and GetByID. Existing owner predicate on GET/UPDATE/DELETE remains. |
| `internal/middleware/request_id.go`, `cmd/server/main.go` | Generate a server-owned UUID per request and return it as `X-Request-ID`; register before CORS and API routes. |
| `pkg/logger/request.go`, `internal/middleware/auth.go` | Attach the Gin request ID to scoped Zap error logs; existing authentication checks unchanged. |
| `cors/cors.go` | Expose `X-Request-ID` to browser JavaScript. Wildcard development origin unchanged; restrict before release. |
| `internal/apperrors/codes.go` | Reserve `CodeRateLimited = "RATE_LIMITED"`; no active limiter. |
| `docker-compose.yaml` | Start PostgreSQL with `timezone=Asia/Kolkata` for local SQL display; retain named volume and PostgreSQL image. |
| `api/swagger.yaml`, `Grocery-Shop.postman_collection.json` | Align request rules, password byte-limit description, current response headers, UTC and paise examples. Document future pagination and 429 without declaring live behavior. |
| `internal/dto/*_test.go`, `internal/handler/*_test.go`, `internal/repo/{user,grocery_list}/repository_test.go` | Add boundary, normalization, malformed/unknown input, UUID and matched-row tests; test non-UTC database fixtures. |
| `internal/middleware/request_id_test.go`, `cors/cors_test.go`, `internal/swaggerui/swagger_test.go` | Test UUID generation, uniqueness, errors, client spoofing, log correlation, CORS exposure and documented response headers. |

The prior status output also showed `routes.go` and `swagger.go` touched by formatting; `routes.go` had no content diff when reviewed. Check both before staging.

## 3. Current API contract

Base URL: `/api/v1`. Protected calls require Bearer access JWT and a valid user/session. No new routes or UI.

| Method | Path | Successful response | Relevant application errors |
|---|---|---|---|
| POST | /auth/register | 201 message | 400, 409, 500 |
| POST | /auth/login | 200 message + tokens in data | 400, 401, 403, 500 |
| POST | /auth/refresh | 200 message + rotated tokens in data | 400, 401, 500 |
| POST | /auth/logout | 200 message | 400, 500 |
| GET | /users/me | 200 message + profile data | 401, 403, 404, 500 |
| PATCH | /users/me | 200 message, including unchanged values | 400, 401, 403, 404, 409, 500 |
| POST | /groceries | 201 message | 400, 401, 403, 500 |
| GET | /groceries | 200 list + meta.total_count | 401, 403, 500 |
| GET | /groceries/{id} | 200 message + item data | 400, 401, 403, 404, 500 |
| PATCH | /groceries/{id} | 200 message, including unchanged values | 400, 401, 403, 404, 500 |
| DELETE | /groceries/{id} | 200 message | 400, 401, 403, 404, 500 |

Status list reflects the updated OpenAPI document, not a claim that every outcome was exercised end to end.

- Success: `message`, optional `data`, optional `meta`; list responses include an array and `meta.total_count` (currently count of all owned returned items).
- Error: `{"error":{"code":"INVALID_REQUEST","message":"invalid request body"}}`. Preserve existing helpers and error codes.
- Duplicate email/phone: HTTP 409 `CONFLICT`; database errors retain safe generic HTTP 500 `INTERNAL_SERVER_ERROR` externally while handlers log underlying errors.
- PATCH needs at least one recognized non-null field. Unknown fields, empty updates, malformed and trailing JSON produce 400. Pointer fields distinguish omitted and supplied zero values. Clients should send canonical JSON property names; the isolated acceptance run verified rejection of uppercase ITEM_NAME and null quantity; full schema/runtime equivalence for other key and null combinations has not been established.
- Invalid grocery UUID: 400; well-formed IDs normalized via UUID parsing. Missing or other-owner grocery: 404 `GROCERY_NOT_FOUND`, without leaking resource existence. SQL is owner-scoped; the authenticated user ID takes precedence over a supplied query parameter.
- Request header policy: generate IDs on the server (do not trust incoming IDs); return `X-Request-ID` on success/error responses and correlate request error logs. Not a full distributed tracing implementation.
- Password policy: 72 bytes, not 72 Unicode characters. OpenAPI maxLength is a character-based bound and description states the byte rule. Server validation is authoritative.
- Existing list endpoints remain unpaginated. No dynamic query handlers were found in the searched Go code or Postman structured query entries. Preserve the ownership regression that deliberately supplies another user ID.

### Pagination (future)

Offset-based pagination for newly paginated endpoints: page defaults to 1, page_size defaults to 20 and is capped at 100. Require deterministic ordering, `meta.total_count` for all matching records and HTTP 400 INVALID_REQUEST for invalid parameters. No pagination behavior change in Part 03. Marketplace pagination is planned for Part 18.

### Rate limiting (future)

HTTP 429 Too Many Requests, `RATE_LIMITED`, message `too many requests, please try again later`, and `Retry-After` (seconds). Keep existing error envelope. No route currently returns 429 from a limiter; implementation/testing in Part 05. Expose Retry-After through CORS at that time if the browser needs it.

## 4. Database and operational decisions

- PostgreSQL 17 remains the database. No migration files, schema types, constraints, or schema history were changed in Part 03. Keep versions 001–008 unchanged.
- PostgreSQL TIMESTAMPTZ represents an absolute instant; SQL display follows the session timezone. Local Compose uses Asia/Kolkata, while exposed grocery timestamps are UTC RFC 3339 (Z). The React client can format local time; do not change the stored instant. Profile responses intentionally expose no timestamps.
- Price remains INT in PostgreSQL and Go int; API amounts represent INR paise (6000 = INR 60.00). Avoid floating-point currency. Existing historical values entered in rupees must not be reinterpreted silently. The isolated Milk test row was explicitly updated to 6000 and verified. Developer reported no preexisting business records; verify actual data before adopting semantics elsewhere. No bulk conversion was performed.
- Existing PostgreSQL UPDATE counts matched rows including unchanged values; repository checks one affected row for success and zero for missing/not owned. No artificial existence query or new migration was introduced.

## 5. Testing and evidence

### Automated — supplied terminal output recorded

| Command / test | Observed result |
|---|---|
| `go build ./...` | Passed; rerun 2026-12-19. |
| `go test -count=1 ./...` | Passed, 15 packages with tests; rerun 2026-12-19. |
| `go vet ./...` | Passed; rerun 2026-12-19. |
| `git diff --check` | No whitespace errors; LF/CRLF warnings only. Untracked files not covered until staged. |
| DTO password byte-limit and normalization | PASS, including ASCII/Unicode boundary and preserved password. |
| Handler tests | PASS: oversized passwords return 400; invalid/unknown/empty PATCH, login/register/profile/grocery normalization, duplicate 409, generic 500 with suppressed internal error detail, UUID rejection/canonicalization. |
| `TestBindAndValidateJSONTrailingData` | PASS for multiple values, malformed trailing JSON, trailing text and null. |
| Grocery/user repository tests | PASS for unchanged/matched rows, ownership-scoped SQL and errors; sqlmock tests do not establish PostgreSQL runtime behavior. |
| `go test -count=1 ./internal/repo/grocery_list` | PASS after fixtures supply IST timestamps; UTC conversion in Create/List/GetByID covered. |
| `go test -count=1 -v ./internal/middleware` | PASS: generation, uniqueness, 401/404/500, client-supplied ID ignored, log ID/header match. |
| `go test -count=1 -v ./cors` | PASS: Request ID header exposed. |
| `go test -count=1 -v ./internal/swaggerui` | PASS: documentation routes, all registered/documented operations equal and Request ID response header references. |
| YAML inspection | Parsed; 11 operations and 55 status mappings preserved; local references resolved. Not a full independent OpenAPI semantic validator or full runtime contract suite. |
| `docker compose --env-file .env.docker config --quiet` | Passed after specifying the env file. No credentials included in report. |

### Real PostgreSQL — isolated test instance, supplied output

- PostgreSQL 17 separate test container on localhost:5433, database kirana_test; Go app port 1712. Fresh startup applied migrations 001–008, and SQL verified all 8. No development database reset.
- Two dedicated test users registered; response bodies supplied, registration status codes not captured. Login/authorization developer-confirmed; authenticated profile GET later returned 200.
- Duplicate registration email and phone both returned HTTP 409 with CONFLICT. Duplicate profile email returned 409. Duplicate profile phone returned CONFLICT body (status not captured for that manual request; automated test returned 409).
- Identical profile name/email/phone PATCH returned HTTP 200 with success message against real PostgreSQL.
- Grocery list returned 200 with empty array/count 0, then a Milk item with count 1 and UTC added_date. SQL showed the same instant as IST (+05:30). PATCH price to 6000 returned 200; SQL verified 6000.
- Development Compose PostgreSQL recreated using existing volume; healthy. SQL SHOW timezone returned Asia/Kolkata and NOW() showed +05:30 on 2026-12-18. This verifies local display, not a new app image deployment.

### Developer-reported vs open evidence

- Earlier real PostgreSQL grocery unchanged-update and cross-user checks were developer-reported without captured HTTP evidence. The isolated acceptance run below now verifies these cases.
- Closure evidence captured on 2026-12-19: a fresh build on API port 1713 connected to the isolated kirana_test database on PostgreSQL host port 5433. All 15 curl.exe checks passed: two registrations returned 201, two logins returned 200, grocery creation returned 201, owner list and unchanged PATCH returned 200, cross-user GET/PATCH/DELETE returned 404 GROCERY_NOT_FOUND, owner GET confirmed original values, uppercase ITEM_NAME and null quantity returned 400 INVALID_REQUEST, and the zero-price PATCH and subsequent GET returned 200. A direct PostgreSQL query confirmed Milk, quantity 2, Dairy, price 0. Test users and grocery rows remain in the isolated test database; only the temporary API was stopped.
- The full runtime matrix of all documented responses, complete OpenAPI semantic validation, and full auth/session negative/concurrency coverage are not established. Part 04 owns the latter. Other schema parity edge cases remain to review, including normalization before validation, duplicate keys and untested null combinations.
- Rate limiting and pagination implementation intentionally deferred to Parts 05 and 18; no React implementation in this part.

## 6. Risks, rollback and handoff

- No migration rollback needed. Roll back source through Git after review; retain the named PostgreSQL volume. Reverting Compose timezone changes display only. Never use down -v or drop database to undo this feature.
- Price convention is a semantic API change even though schema is unchanged. Validate or explicitly convert old data with a separately approved plan if any exists; coordinate clients.
- Test credentials and fixture data are isolated. Stop the test app and test container when no longer needed; only remove the test volume/container after explicit approval. Do not delete development data.
- Direct deployment not performed. Running app image on port 1711 may be older than working-tree source; rebuild and smoke-test only when intended.
- CORS is currently broad for development. Restrict allowed origins and add rate limiting, auth regression tests, TLS, secret management and production observability in their planned parts.
- No standalone architecture ADR needed: no architecture or storage-type change; conventions and local timezone config are recorded here.

## 7. Git / PR and next action

Part 03 branch was created as `feature/03-api-conventions` (developer-confirmed). Starting main HEAD: `e9f320b`, synchronized with origin/main at start. Working-tree changes observed; last branch/HEAD must be rechecked. No Part 03 commit, PR, CI or merge confirmed. Prior Part 02 PR #20 status is unchanged.

After final review and approval, proposed commit: `feat: finalize API conventions and validation`.
Proposed PR title: `Part 03: Finalize API conventions and fix functional errors`.
PR description: preserve current REST envelopes; add byte-aware passwords, normalization, strict JSON and UUID handling; document paise/UTC and add request IDs/CORS/logging; update Swagger and regression tests. List actual automated and real DB results and any explicitly accepted gaps; no schema migration, rate limiter or frontend yet.

After approval and confirmed merge, update PROJECT_STATE.md, ROADMAP.md and this report with actual commit/PR/CI/merge evidence. Start Part 04 using Prompt 1 in ROADMAP.md; supply docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/03-api-conventions.md, docs/features/authentication.md, docs/features/openapi-swagger.md, docs/database-schema.md and docs/dependency-map.md. Include Part 02 report and auth ADR only when needed for migration/session context. Do not supply secrets or live tokens.

### Safe Git review and staging checklist

Do not run commit/push until final Git review is complete and the developer approves. From the repository root, run:

```powershell
git status -sb
git log -1 --oneline
git diff --stat
git diff --check
git diff
git ls-files --others --exclude-standard
```

Confirm the feature branch and review untracked source/test/docs files separately. Compare these generated documents with current repository versions before replacing. If still on main, stop and confirm the appropriate feature-branch workflow before staging. Never stage .env files, credentials, tokens, private keys or unrelated changes.

After reviewing, use explicit paths or interactive staging. The following is the intended file set; inspect any other changed files separately:

```powershell
git add -- api/swagger.yaml Grocery-Shop.postman_collection.json docker-compose.yaml cmd/server/main.go cors/cors.go cors/cors_test.go
git add -- internal/apperrors/codes.go internal/dto internal/handler internal/middleware internal/models/grocery.go internal/repo/grocery_list/repository.go internal/repo/grocery_list/repository_test.go internal/repo/user/repository_test.go internal/swaggerui/swagger_test.go pkg/logger/request.go
git add -- docs/PROJECT_STATE.md docs/ROADMAP.md docs/database-schema.md docs/dependency-map.md docs/features/03-api-conventions.md docs/features/authentication.md docs/features/openapi-swagger.md
git diff --cached --stat
git diff --cached --check
git diff --cached
git status -sb
```

Only use directory-level staging above if all files in those directories are reviewed and intended; otherwise stage specific files instead. Review formatting-only files and leave unrelated changes unstaged. Run the final build, uncached tests and vet on the exact intended source if further code changes are made. Inspect staged content for accidental credentials without posting secrets in chat.

After explicit approval, proposed commands (not run):

```powershell
git commit -m "feat: finalize API conventions and validation"
git push -u origin feature/03-api-conventions
```

Use a PR to main; record actual PR number and CI outcomes. After verified merge, fetch main and record actual feature/merge hashes in the living project state; use a separate reviewed documentation follow-up. Do not guess hashes or mark an unmerged PR as merged.
