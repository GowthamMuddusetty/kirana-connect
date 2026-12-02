# KiranaConnect — Database Schema

## 1. Overview

- Database: `kirana` (MySQL).
- Storage engine: InnoDB for all eight tables.
- Character set: `utf8mb4`; collation: `utf8mb4_0900_ai_ci`.
- Source: actual `SHOW TABLES` and `SHOW CREATE TABLE` output supplied by the developer.
- Status: schema inventory verified from the supplied output. No database changes made.

All business tables use `BINARY(16)` UUID primary keys with default `UUID_TO_BIN(UUID())`. Use `BIN_TO_UUID(id)` to display a readable UUID. All foreign keys use `ON DELETE RESTRICT`, which prevents deleting parent records while dependent records exist.

## 2. Table inventory

| Table | Purpose |
|---|---|
| `users` | Shared account identity and credentials |
| `customers` | Customer profile and status |
| `vendors` | Vendor business details and verification |
| `shops` | Shops belonging to vendors |
| `grocery_list` | Personal grocery items belonging to users; not marketplace inventory |
| `sessions` | Login sessions and their absolute expiration |
| `refresh_tokens` | Hashed refresh tokens and rotation history |
| `schema_migrations` | Records applied migration versions |

## 3. Relationships

```mermaid
erDiagram
    USERS ||--o| CUSTOMERS : has
    USERS ||--o| VENDORS : has
    VENDORS ||--o{ SHOPS : owns
    USERS ||--o{ GROCERY_LIST : owns
    USERS ||--o{ SESSIONS : has
    USERS ||--o{ REFRESH_TOKENS : has
    SESSIONS ||--o{ REFRESH_TOKENS : contains
```

A user may have zero or one customer profile and zero or one vendor profile. The database does not prevent a user from having both. A vendor may own multiple shops. A user may have multiple sessions, and each session may contain multiple refresh token records due to rotation. `schema_migrations` is independent of business tables.

## 4. Verified table definitions

In the tables below, **Nullable** means whether SQL NULL is allowed. A dash in the Default column means no explicit default was shown for a required field.

### 4.1 `users`

Stores account information. Passwords are stored as hashes, not plaintext.

| Column | Type | Nullable | Default / behavior |
|---|---|---|---|
| `id` | BINARY(16) | No | UUID_TO_BIN(UUID()) |
| `name` | VARCHAR(100) | No | — |
| `email` | VARCHAR(255) | No | — |
| `phone` | VARCHAR(15) | No | — |
| `password_hash` | VARCHAR(255) | No | — |
| `status` | ENUM('active','inactive') | No | active |
| `created_at` | TIMESTAMP | Yes | CURRENT_TIMESTAMP |
| `updated_at` | TIMESTAMP | Yes | CURRENT_TIMESTAMP; auto-updates |

- Primary key: `id`.
- Unique keys: `email`, `phone`.
- Account status supports deactivation without deleting the record.

### 4.2 `customers`

Stores a customer profile linked to an existing user.

| Column | Type | Nullable | Default / behavior |
|---|---|---|---|
| `id` | BINARY(16) | No | UUID_TO_BIN(UUID()) |
| `user_id` | BINARY(16) | No | — |
| `status` | ENUM('active','inactive') | No | active |
| `created_at` | TIMESTAMP | Yes | CURRENT_TIMESTAMP |
| `updated_at` | TIMESTAMP | Yes | CURRENT_TIMESTAMP; auto-updates |

- Primary key: `id`.
- Unique key: `user_id` (one customer profile per user).
- Foreign key `customers_ibfk_1`: `user_id` → `users.id`.

### 4.3 `vendors`

Stores business information and approval status for shop owners.

| Column | Type | Nullable | Default / behavior |
|---|---|---|---|
| `id` | BINARY(16) | No | UUID_TO_BIN(UUID()) |
| `user_id` | BINARY(16) | No | — |
| `business_name` | VARCHAR(150) | No | — |
| `gst_number` | VARCHAR(15) | Yes | NULL |
| `verification_status` | ENUM('pending','approved','rejected') | No | pending |
| `status` | ENUM('active','inactive') | No | inactive |
| `created_at` | TIMESTAMP | Yes | CURRENT_TIMESTAMP |
| `updated_at` | TIMESTAMP | Yes | CURRENT_TIMESTAMP; auto-updates |

- Primary key: `id`.
- Unique keys: `user_id`, `gst_number`. Multiple NULL GST values are allowed by MySQL.
- Foreign key `vendors_ibfk_1`: `user_id` → `users.id`.
- Verification and operational status are separate. The application must enforce the rules for approval and activation; the schema does not automatically link these statuses.

### 4.4 `shops`

Stores shop information, address and optional coordinates.

| Column | Type | Nullable | Default / behavior |
|---|---|---|---|
| `id` | BINARY(16) | No | UUID_TO_BIN(UUID()) |
| `vendor_id` | BINARY(16) | No | — |
| `name` | VARCHAR(150) | No | — |
| `description` | TEXT | Yes | NULL (implicit) |
| `phone` | VARCHAR(15) | No | — |
| `address` | TEXT | No | — |
| `city` | VARCHAR(100) | No | — |
| `state` | VARCHAR(100) | No | — |
| `pincode` | VARCHAR(6) | No | — |
| `latitude` | DECIMAL(10,7) | Yes | NULL |
| `longitude` | DECIMAL(10,7) | Yes | NULL |
| `status` | ENUM('active','inactive') | No | inactive |
| `created_at` | TIMESTAMP | Yes | CURRENT_TIMESTAMP |
| `updated_at` | TIMESTAMP | Yes | CURRENT_TIMESTAMP; auto-updates |

- Primary key: `id`.
- Non-unique index: `vendor_id`.
- Foreign key `shops_ibfk_1`: `vendor_id` → `vendors.id`.
- Shop ownership checks must be enforced in the application.

### 4.5 `grocery_list`

Stores personal grocery items owned by a user.

| Column | Type | Nullable | Default / behavior |
|---|---|---|---|
| `id` | BINARY(16) | No | UUID_TO_BIN(UUID()) |
| `user_id` | BINARY(16) | No | — |
| `item_name` | VARCHAR(255) | No | — |
| `quantity` | INT | No | — |
| `price` | INT | No | 0 |
| `category` | VARCHAR(100) | No | — |
| `added_date` | TIMESTAMP | Yes | CURRENT_TIMESTAMP |

- Primary key: `id`.
- Non-unique index: `fk_grocery_user` on `user_id`.
- Foreign key `fk_grocery_user`: `user_id` → `users.id`.
- No database CHECK constraints currently enforce positive quantity or non-negative price. The price currency/unit is not defined by the schema.

### 4.6 `sessions`

Stores login sessions. A session can expire or be revoked independently of other sessions.

| Column | Type | Nullable | Default / behavior |
|---|---|---|---|
| `id` | BINARY(16) | No | UUID_TO_BIN(UUID()) |
| `user_id` | BINARY(16) | No | — |
| `revocation_reason` | ENUM('logout','compromised','admin') | Yes | NULL |
| `revoked_at` | TIMESTAMP | Yes | NULL |
| `created_at` | TIMESTAMP | No | CURRENT_TIMESTAMP |
| `expires_at` | TIMESTAMP | No | — |

- Primary key: `id`.
- Non-unique index: `user_id`.
- Foreign key `sessions_ibfk_1`: `user_id` → `users.id`.
- `expires_at` stores the absolute session deadline. Application logic checks expiration and revocation.

### 4.7 `refresh_tokens`

Stores SHA-256 refresh token hashes and token lifecycle information. Raw refresh tokens are not stored in this table.

| Column | Type | Nullable | Default / behavior |
|---|---|---|---|
| `id` | BINARY(16) | No | UUID_TO_BIN(UUID()) |
| `user_id` | BINARY(16) | No | — |
| `session_id` | BINARY(16) | No | — |
| `token_hash` | BINARY(32) | No | — |
| `revocation_reason` | ENUM('logout','rotation','compromised') | Yes | NULL |
| `revoked_at` | TIMESTAMP | Yes | NULL |
| `created_at` | TIMESTAMP | No | CURRENT_TIMESTAMP |
| `expires_at` | TIMESTAMP | No | — |

- Primary key: `id`.
- Unique key: `token_hash`.
- Non-unique indexes: `idx_refresh_tokens_session_id` on `session_id`, `user_id` on `user_id`.
- Foreign key `refresh_tokens_ibfk_1`: `user_id` → `users.id`.
- Foreign key `refresh_tokens_ibfk_2`: `session_id` → `sessions.id`.
- Rotation retains old token records for reuse detection. Expiration and revocation rules are enforced by application logic.

### 4.8 `schema_migrations`

Tracks migration versions applied to the database.

| Column | Type | Nullable | Default / behavior |
|---|---|---|---|
| `version` | VARCHAR(50) | No | — |
| `applied_at` | TIMESTAMP | Yes | CURRENT_TIMESTAMP |

- Primary key: `version`.
- No foreign keys.
- The 2026-12-02 audit observed applied versions `001`–`007` in the development database. Numeric versions `001`–`004` were reused historically; version records without checksums do not prove safe historical upgrades. Part 02 must reconcile migration history.

## 5. Future improvements (not implemented by this documentation)

- Consider CHECK constraints for `grocery_list.quantity > 0` and `price >= 0`, after checking existing data.
- Review ownership consistency in `refresh_tokens`: separate foreign keys do not guarantee that the token's user matches the session's user. Consider removing redundant ownership or enforcing a composite relationship after reviewing the code.
- Evaluate expiration indexes for session/token cleanup using actual queries and query plans. Preserve rotated tokens for as long as reuse detection requires them.
- Review nullable timestamps, UTC connection settings and coordinate validation where needed.
- Enforce vendor approval, account status and resource ownership in application logic.
- Review account deletion/deactivation with restrictive foreign keys and retention requirements.
- Use new forward migrations for released schemas; do not silently edit applied migrations.

## 6. Maintenance and verification

Update this document whenever a migration changes a table, column, index or relationship. Verify the actual database rather than assuming the migration files match it.

```sql
USE kirana;
SHOW TABLES;
SHOW CREATE TABLE users\G
SHOW CREATE TABLE customers\G
SHOW CREATE TABLE vendors\G
SHOW CREATE TABLE shops\G
SHOW CREATE TABLE grocery_list\G
SHOW CREATE TABLE sessions\G
SHOW CREATE TABLE refresh_tokens\G
SHOW CREATE TABLE schema_migrations\G
SELECT version, applied_at FROM schema_migrations ORDER BY version;
```

Keep credentials, password hashes, refresh token hashes and customer data out of documentation. The commands above inspect schema and migration metadata only.

Related documents: [Project state](PROJECT_STATE.md), [Roadmap](ROADMAP.md), [Authentication](features/authentication.md), [Session authentication decision](decisions/001-session-authentication.md).

## 7. Foundation task status

F0.1 schema inventory: documented from all eight supplied table definitions. Customer/vendor/shop tables exist, but their presence alone does not establish that their API features are implemented. Dependency map exists; main and origin/main were verified at `a7b58c4` after fetch in Part 01. Real MySQL grocery checks passed using dedicated accounts in the existing development DB. No schema changes were made. Part 01 commit and merge remain pending.
