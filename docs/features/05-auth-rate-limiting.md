# Part 05 — Authentication rate limiting

[PR #23](https://github.com/GowthamMuddusetty/kirana-connect/pull/23) merged feature commit `707d17c` into `main` at `506859c`. All six GitHub checks passed. Both push and pull request workflows built the binary, ran lint and ran unit tests.

Windows passed unit tests, vet and build. CGO was disabled there. The full race suite passed separately on Linux. PostgreSQL integration tests also ran separately from CI.

## Request flow

One UserHandler owns six process-local token bucket stores. Each bucket starts full and earns one token per interval, up to its burst. The following initial values are tuning choices. Monitor denials, especially for customers behind shared networks.

| POST under /api/v1/auth | IP burst | IP refill | Second key | Key burst | Key refill |
|---|---:|---|---|---:|---|
| login | 20 | 3 s | normalized email | 5 | 12 s |
| register | 5 | 60 s | normalized email | 3 | 120 s |
| refresh | 60 | 1 s | exact refresh token | 5 | 12 s |

1. Gin ignores forwarded IP headers. Only the direct peer counts. Before deploying behind a proxy, explicitly configure trusted proxy addresses and verify how it replaces client-supplied headers.
2. The IP check runs before JSON decoding. Malformed or oversized bodies (above 16 KiB) consume IP capacity and return 400 if admitted.
3. After strict validation, both successful and failed attempts consume subject capacity, independent of whether an account exists. Email is trimmed and lowercased. Passwords and tokens are unchanged. Denied requests never enter the service. Logout and protected endpoints remain independent.
4. A missing login account performs a dummy bcrypt comparison at registration cost to reduce timing differences. This does not guarantee identical timings. Registration still returns existing duplicate-field 409 responses. Throttling a known email can delay its owner.

## HTTP and operations

On 429, the error code is RATE_LIMITED. Display “Too many requests. Please wait before trying again.” Wait at least Retry-After seconds (rounded up, minimum one) before allowing another attempt. Avoid automatic refresh loops. A new request may hit another limit. Responses carry Cache-Control no-store and X-Request-ID. CORS exposes both Retry-After and X-Request-ID.

Filter structured logs for "auth rate limited" by route and scope. The event includes request_id and retry_after. Limiter keys are stored as SHA-256 digests and omitted from logs. Each store admits up to 10,000 keys. Idle entries expire after ten minutes and are removed on subsequent access. At capacity, new keys wait for the oldest entry to expire. Active keys retain their limits.

Restarts reset all counters. Multiple replicas multiply capacity. Use shared atomic limits or a trusted gateway before scaling out (Part 34). No database migration, frontend or Redis dependency is needed here.

## Verification

Go 1.25 on Linux. Run go test ./..., go test -race ./..., go vet ./... and go build ./cmd/server. The limiter tests use a controlled clock for refill and expiry. Router tests exercise real route registration with a stub service, changed forwarding headers, independent peers and subjects, size bounds, logout and denial before service calls. Service mocks wrap SQL transaction pointers to avoid reflecting over mutable driver state while retaining transaction identity.

Eight Part 04 authentication integration tests passed against an isolated PostgreSQL 16.4 database with migrations 001–008 applied. These cover existing session behavior. No production load or reverse proxy deployment was tested.
