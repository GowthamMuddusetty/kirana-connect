# Part 06A — Browser authentication

The backend lives in kirana-connect. Use the separate kirana-connect-ui repository for React in Part 06B. Part 06C covers integration and real browser testing.

## Setup

Set BROWSER_ORIGIN in the backend environment before starting the server. Use .env.local for native development or .env.docker with Compose. Restart after changing settings. A blank value disables browser auth and cross-origin access. The JSON API remains available to non-browser clients.

- Local development uses BROWSER_ORIGIN=http://localhost:5173 and the API at http://localhost:8080. Use localhost consistently. Only this exact development origin omits Secure on the cookie. Keep this mode local.
- For staging and production configure one exact HTTPS UI origin without a trailing slash, such as https://shop.example.com. Serve the API over HTTPS on the same site, such as https://api.example.com. Terminate TLS at the gateway, keep the backend private and configure trusted proxy addresses before relying on client IP limits. The Go listener itself serves HTTP.
- Keep JWT_ACCESS_EXPIRY positive and at most 15m when browser auth is enabled. The existing refresh and absolute session lifetimes cap the cookie expiry.

## Client contract

Register with POST /api/v1/auth/register. Send credentials with the three browser POSTs below using fetch credentials set to include and X-Kirana-CSRF set to 1. The browser supplies Origin. The custom header triggers preflight on cross-origin requests. The backend checks both the exact origin and header on each browser POST, including login. The header value is public.

| Path | Body | Success |
|---|---|---|
| /api/v1/auth/browser/login | JSON email and password | data.access_token and refresh cookie |
| /api/v1/auth/browser/refresh | Empty | New data.access_token and rotated cookie |
| /api/v1/auth/browser/logout | Empty | Session revoked and cookie expired. Missing cookie also succeeds. |

Keep the access token in memory and use Authorization Bearer on /api/v1/users/me and other protected routes. Do not persist tokens in web storage. The host-only kc_refresh cookie is HttpOnly, SameSite Strict and scoped to /api/v1/auth/browser. Login and refresh share the existing JSON API limits. The original JSON login, refresh and logout endpoints remain for Postman and other existing clients. They never consume the browser cookie.

Coordinate refresh within and across tabs. On 401 clear local auth state. On 429 wait for Retry-After. Avoid replaying a refresh after a lost response because rotation reuse can revoke the session. A failed logout requires retry or an explicit warning. The cookie alone cannot authenticate protected resource calls.

## Verification

Go tests, race detection, vet, compilation and eight PostgreSQL session integration tests passed on Linux. A live HTTP client exercised registration, CSRF rejection, login, profile, rotation, logout and post-logout denial against isolated PostgreSQL. Browser SameSite enforcement, HTTPS deployment and React flows remain to be tested in Part 06C. No schema changes.
