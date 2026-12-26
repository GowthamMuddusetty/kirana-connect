# KiranaConnect — Sequential Production Roadmap (V3.0)

**Baseline:** Codex audit dated 2026-12-02. **Status (2026-12-20):** Part 01 merged via PR #18. Part 02 PostgreSQL migration merged via PR #20; completed for progression with documented limitations. Part 03 completed and merged via PR #21; all six CI checks passed (developer-reported). Part 04 is the next milestone. Parts 04–37 retain planned order.

## Start here

KiranaConnect helps local grocery shops sell to nearby customers and deliver through their own staff. Build one Go/Gin/PostgreSQL application first, then a responsive React/TypeScript application alongside each relevant backend feature. Do not jump between separate tracks.

Read one numbered part at a time. Each part is one new ChatGPT conversation (split into smaller chats if necessary). Complete backend, UI where listed, tests, documentation and Git review before starting the next part. Optional parts may be marked skipped with a reason; a conditional part is required only if its business model is chosen. If a required part depends on a skipped capability, explicitly adapt its scope before continuing.

### How to use each part

1. Open a new conversation in the Grocery Shop project and use the exact title in the part.
2. Paste its **Prompt 1**. Attach the current `docs/PROJECT_STATE.md`, this roadmap, and the specific dependency notes listed in the prompt. On Part 1 also attach `docs/PROJECT_AUDIT.md`. Give relevant code or a fresh Codex inspection if the chat cannot access your repository. Never paste `.env`, real tokens or credentials.
3. Work one implementation step at a time; run the commands yourself and share results. Do not let the assistant assume tests passed.
4. When implementation and tests are finished, paste **Prompt 2** in that same chat. Save the generated Markdown in the exact locations it names. Review changes and commit with the code.
5. Update PR/merge status once confirmed; then open the next numbered conversation. You do not need the old conversation.

### Starting evidence (from the audit)

- Go 1.25, Gin, MySQL, Docker Compose, GitHub Actions, Zap, OpenAPI 3.0.3. Layered monolith; no React, Redis, Kafka, active gRPC, Kubernetes or GCP deployment found. GraphQL exists but is disabled/incomplete.
- Existing auth: bcrypt, JWT access, hashed opaque refresh tokens, per-login sessions, rotation, reuse detection, locking, transactions, sliding/absolute expiration, logout and session checks. Do not rebuild these; test and harden them. Default lifetimes: 15m / 168h / 720h.
- Eight live tables: users, customers, vendors, shops, grocery_list, sessions, refresh_tokens, schema_migrations. Customer/vendor/shop schemas exist but marketplace workflows do not. grocery_list is personal CRUD, not inventory.
- Eleven active operations: POST auth/register, login, refresh, logout; GET/PATCH users/me; POST/GET groceries; GET/PATCH/DELETE groceries/{id}, all under /api/v1. No registered user-delete or user-list route. Success: message/data/meta; errors: error.code/error.message. Swagger already implemented, manually tested by developer and spec/route tests passed in audit.
- Audit passed build, uncached Go tests, vet, OpenAPI validation and diff check. Real DB schema inspected read-only, not runtime data paths; Docker runtime, remote Git freshness and CI execution not verified.
- Local main and cached origin/main were a7b58c4 (PR #17); GetByID fix and mock test were uncommitted, documentation untracked at audit. Recheck current state.
- Critical upgrade risk: numeric migration versions 001–004 reused historically. Current live schema matches current migrations, but old DB upgrades are not proven safe. Auth integration tests, browser security, rate limits, no-op/duplicate errors and secret history need attention.

### Repository documentation

```text
docs/
  ROADMAP.md                  # this guide: planned order
  PROJECT_STATE.md            # current status, next part, evidence and Git status
  PROJECT_AUDIT.md            # dated audit snapshot; preserve historical evidence
  database-schema.md          # current verified schema
  dependency-map.md           # current architecture
  features/                   # one completion note per part
  decisions/                  # ADRs for important decisions only
```

Keep existing authentication.md, openapi-swagger.md and 001-session-authentication.md. Update them when their facts change, rather than creating contradictory copies. Use api/swagger.yaml for the live API contract. Do not overwrite the historical audit with guesses.

### Rules for every part

- Inspect actual source before changing anything; preserve existing interfaces unless a deliberate change is justified. Use handler/service/repository layering, DI, parameterized SQL, context, transactions and scoped ownership. Use forward-only migrations; never reset a database with valuable data.
- Add or update OpenAPI and tests alongside changes; keep secrets out of docs, logs, Git and build context. Use isolated test DBs and sandbox external services.
- For each PR: review git status/diff, format changed code, run build, uncached tests, vet and diff checks; frontend lint/typecheck/test/build when relevant. Record exact outcomes and blockers. Do not commit/push or deploy without approval.
- Proposed initial business choices: one shop per cart, COD-first, admin vendor approval, single React app with role-specific layouts, modular monolith. Confirm decisions as needed; do not assume these are already implemented.
- Parts 1–33 lead toward a controlled launch (conditional/optional items marked). Later scaling parts are learning/optimization, not automatic launch blockers.

## Ordered checklist

- [x] Part 01 — Verify current code and save a clean baseline (Required; merged via PR #18, with isolated DB testing deferred to Part 02 and individual CI outcomes/exact hashes unverified)
- [x] Part 02 — Safe migrations and reproducible local environments (Completed for progression; PostgreSQL migration merged via PR #20; all 6 CI checks passed; documented limitations remain)
- [x] Part 03 — Finish API conventions and fix functional errors (Required; completed and merged via PR #21; feature commit `6211a00`, merge commit `61a1682`, all six CI checks passed as reported)
- [x] Part 04 — Automated authentication and session tests (Required; completed and merged via PR #22, feature `ded8176`, merge `ad97523`, all 6 CI checks passed)
- [x] Part 05 — Authentication rate limiting and abuse protection (Required, merged via PR #23, feature `707d17c`, merge `506859c`, all 6 CI checks passed)
- [ ] Part 06 — React foundation and secure browser authentication (Required)
- [ ] Part 07 — Roles and resource authorization (Required)
- [ ] Part 08 — Password change, reset and account verification (Required)
- [ ] Part 09 — Session controls and cleanup (Required)
- [ ] Part 10 — Vendor registration and admin verification (Required)
- [ ] Part 11 — Shop management and serviceability (Required)
- [ ] Part 12 — Shop staff and delivery permissions (Required)
- [ ] Part 13 — Categories and product catalog (Required)
- [ ] Part 14 — Shop product listings and prices (Required)
- [ ] Part 15 — Inventory and stock adjustments (Required)
- [ ] Part 16 — Product and shop image uploads (Required for chosen image experience)
- [ ] Part 17 — Customer onboarding and addresses (Required)
- [ ] Part 18 — Nearby shops, search and pagination (Required)
- [ ] Part 19 — Shopping cart (Required)
- [ ] Part 20 — Checkout, order creation and stock reservation (Required)
- [ ] Part 21 — Order workflow, cancellation and history (Required)
- [ ] Part 22 — Delivery assignment and cash on delivery (Required)
- [ ] Part 23 — Reliable notifications and background jobs (Required for launch-critical messages)
- [ ] Part 24 — Customer support and basic administration (Required)
- [ ] Part 25 — Online payments, webhooks and refunds (Conditional: required if accepting online payment)
- [ ] Part 26 — Vendor earnings and settlement ledger (Conditional: if platform handles settlements)
- [ ] Part 27 — Wishlist, reviews and bulk product operations (Optional)
- [ ] Part 28 — Production runtime, Docker and security hardening (Required)
- [ ] Part 29 — Extend CI and release automation (Required)
- [ ] Part 30 — Logging, metrics, tracing and alerts (Required)
- [ ] Part 31 — Full-stack integration, load and security release tests (Required)
- [ ] Part 32 — GCP staging and production deployment (Required for GCP launch)
- [ ] Part 33 — Controlled beta launch and operations (Required)
- [ ] Part 34 — Redis caching and distributed rate limiting (Optional scaling/learning)
- [ ] Part 35 — Kafka and reliable event-driven processing (Optional scaling/learning)
- [ ] Part 36 — Service extraction, gRPC and distributed resilience (Optional scaling/learning)
- [ ] Part 37 — Kubernetes, high availability and advanced scaling (Optional scaling/learning)

---

## Part 01 — Verify current code and save a clean baseline

**Completion status (2026-12-03):** Merged into main via PR #18; main checkout and pull developer-reported. Functional regression passed in the existing development database. Closed for progression with isolated DB testing deferred to Part 02; individual CI outcomes, exact commit/merge hashes and final post-package staged review evidence remain unverified. See `docs/features/01-baseline.md`. The original scope below is preserved for historical reference.

**Priority:** Required.
**Before starting:** Existing audited code and documentation; no new feature dependency.

**Implementation (backend / infrastructure):** Review the uncommitted GetByID fix and mock test; confirm SQL column order and BIN_TO_UUID scan types from source. Use an isolated real MySQL database to test create/list/get, missing UUID and another user's item. Run build, uncached tests, vet and diff checks. Confirm branch, latest local and remote main with a safe fetch, and CI evidence; review docs against the audit and commit through a feature branch. Keep GraphQL disabled and correct misleading README examples.

**React UI:** No UI: use Swagger or Hoppscotch against local test data.

**Testing:** Real MySQL returns the correct IDs and fields; other-owner and missing item return 404; invalid UUID returns 400; build/tests/vet pass; spec matches routes.

**Learn:** SQL scan order, resource ownership, regression testing, Git baseline..

**Done when:** Record real-DB evidence, remaining risks, actual commit/PR status and current API contracts; no unreviewed changes or secrets in the commit.

**Save feature notes:** `docs/features/01-baseline.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 01: Verify current code and save a clean baseline
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/MySQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 01 — Verify current code and save a clean baseline. Priority: Required.
Dependencies: Existing audited code and documentation; no new feature dependency.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/PROJECT_AUDIT.md, and docs/database-schema.md, docs/dependency-map.md, docs/features/authentication.md, docs/features/openapi-swagger.md. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Review the uncommitted GetByID fix and mock test; confirm SQL column order and BIN_TO_UUID scan types from source. Use an isolated real MySQL database to test create/list/get, missing UUID and another user's item. Run build, uncached tests, vet and diff checks. Confirm branch, latest local and remote main with a safe fetch, and CI evidence; review docs against the audit and commit through a feature branch. Keep GraphQL disabled and correct misleading README examples.
React scope: No UI: use Swagger or Hoppscotch against local test data.
Test scope: Real MySQL returns the correct IDs and fields; other-owner and missing item return 404; invalid UUID returns 400; build/tests/vet pass; spec matches routes.
Learning goals: SQL scan order, resource ownership, regression testing, Git baseline..
Acceptance criteria: Record real-DB evidence, remaining risks, actual commit/PR status and current API contracts; no unreviewed changes or secrets in the commit.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 01 — Verify current code and save a clean baseline. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/01-baseline.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 02 — Safe migrations and reproducible local environments. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 02 — Safe migrations and reproducible local environments

**Progress (2026-12-12):** PostgreSQL 17 fresh-development transition, safe runner, local environment and core integration checks implemented. Historical MySQL upgrade unsupported; preserve old data and use a separately planned backed-up transfer if needed. See `docs/features/02-safe-migrations.md` for evidence, recovery and remaining acceptance items. PR pending. Original scope below is retained as acceptance history, not a claim that all checks passed.

**Carry-over from Part 01:** Once the isolated test environment is ready, repeat all six grocery regression cases against a fresh application image. Confirm PR #18 check outcomes and exact Git identifiers if still outstanding. See `docs/features/01-baseline.md`.

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 01; all earlier required prerequisites remain in effect. Read docs/features/01-baseline.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Investigate historical reuse of 001–004; inventory existing DB histories and actual schemas; choose an explicit reconciliation/forward-only migration strategy with backups and no destructive shortcut. Fix missing-file detection, migration concurrency and interrupted DDL recovery; record checksums for the agreed baseline/new migrations. Separate dev/test/staging/prod configs; add .env.example, .dockerignore, DB readiness and documented setup. Review tracked secret history privately and rotate any exposed credentials; do not print values.

**React UI:** No UI.

**Testing:** Fresh disposable DB, representative historical upgrade, repeat startup, failure/restart and concurrent migration attempts; confirm existing records survive. Verify secrets excluded from build context.

**Learn:** Schema evolution, DDL implicit commits, locking, configuration, secrets..

**Done when:** Both fresh install and supported upgrade pass or unsupported histories are explicitly blocked with a recovery plan; documented safe local setup.

**Save feature notes:** `docs/features/02-safe-migrations.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 02: Safe migrations and reproducible local environments
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 02 — Safe migrations and reproducible local environments. Priority: Required.
Dependencies: Complete or explicitly disposition Part 01; all earlier required prerequisites remain in effect. Read docs/features/01-baseline.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/01-baseline.md, and docs/database-schema.md, docs/dependency-map.md, docs/features/authentication.md, docs/features/openapi-swagger.md. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Investigate historical reuse of 001–004; inventory existing DB histories and actual schemas; choose an explicit reconciliation/forward-only migration strategy with backups and no destructive shortcut. Fix missing-file detection, migration concurrency and interrupted DDL recovery; record checksums for the agreed baseline/new migrations. Separate dev/test/staging/prod configs; add .env.example, .dockerignore, DB readiness and documented setup. Review tracked secret history privately and rotate any exposed credentials; do not print values.
React scope: No UI.
Test scope: Fresh disposable DB, representative historical upgrade, repeat startup, failure/restart and concurrent migration attempts; confirm existing records survive. Verify secrets excluded from build context.
Learning goals: Schema evolution, DDL implicit commits, locking, configuration, secrets..
Acceptance criteria: Both fresh install and supported upgrade pass or unsupported histories are explicitly blocked with a recovery plan; documented safe local setup.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 02 — Safe migrations and reproducible local environments. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/02-safe-migrations.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 03 — Finish API conventions and fix functional errors. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 03 — Finish API conventions and fix functional errors

**Status (2026-12-20):** Completed and merged via PR #21. Feature commit `6211a00`; merge commit `61a1682`; all six CI checks passed (developer-reported). Fifteen Go test packages, go vet and all 15 isolated PostgreSQL acceptance checks passed. See `docs/features/03-api-conventions.md`. Next milestone: Part 04 — Automated authentication and session tests.

**Carry-over from Part 02:** Email normalization and duplicate email/phone conflict mapping are implemented; verify remaining HTTP conflict cases, no-op writes, and align OpenAPI without reimplementing completed code. PostgreSQL is the database for all new tests.

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 02; all earlier required prerequisites remain in effect. Read docs/features/02-safe-migrations.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Keep existing message/data/meta and error.code/message envelopes; review every current route. Map duplicate email/phone to 409; distinguish no-op updates from missing resources; validate bcrypt password byte limit and input normalization; define UTC timestamps, price unit, request IDs, pagination conventions and 429 contract. Remove unused dynamic query parameters only after checking callers; update Swagger and tests; do not reimplement existing response helpers.

**React UI:** No UI yet; API contract ready for React forms.

**Testing:** Duplicate/unchanged updates, invalid JSON, unknown/empty PATCH, invalid UUID, ownership, timezones and generic 500; real PostgreSQL for matched-row/no-op semantics; spec parity.

**Learn:** REST semantics, validation, constraints, API contracts..

**Done when:** Documented response contract matches actual routes and tested errors; no false 404/500 for valid no-op writes.

**Save feature notes:** `docs/features/03-api-conventions.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 03: Finish API conventions and fix functional errors
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 03 — Finish API conventions and fix functional errors. Priority: Required.
Dependencies: Complete or explicitly disposition Part 02; all earlier required prerequisites remain in effect. Read docs/features/02-safe-migrations.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/02-safe-migrations.md, and docs/database-schema.md, docs/dependency-map.md, docs/features/authentication.md, docs/features/openapi-swagger.md. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Keep existing message/data/meta and error.code/message envelopes; review every current route. Map duplicate email/phone to 409; distinguish no-op updates from missing resources; validate bcrypt password byte limit and input normalization; define UTC timestamps, price unit, request IDs, pagination conventions and 429 contract. Remove unused dynamic query parameters only after checking callers; update Swagger and tests; do not reimplement existing response helpers.
React scope: No UI yet; API contract ready for React forms.
Test scope: Duplicate/unchanged updates, invalid JSON, unknown/empty PATCH, invalid UUID, ownership, timezones and generic 500; real PostgreSQL for matched-row/no-op semantics; spec parity.
Learning goals: REST semantics, validation, constraints, API contracts..
Acceptance criteria: Documented response contract matches actual routes and tested errors; no false 404/500 for valid no-op writes.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 03 — Finish API conventions and fix functional errors. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/03-api-conventions.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 04 — Automated authentication and session tests. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 04 — Automated authentication and session tests

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 03; all earlier required prerequisites remain in effect. Read docs/features/03-api-conventions.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Add JWT helper and middleware unit tests, session/refresh repository tests and isolated PostgreSQL integration tests. Test login transaction failure, expiry, rotation, reuse, logout, revoked sessions, wrong owners and inactive accounts. Use deterministic barriers for real lock contention, concurrent refresh/logout, rollback and recovery. Review strict replay policy and refresh/session owner invariant; fix any confirmed defects. Run Go race detector where supported; it is not a DB lock test.

**React UI:** No UI yet.

**Testing:** JWT wrong algorithm/type/claims, expiration boundaries, rollback, parallel requests, session isolation, immediate invalidation for new requests, repeated logout. Keep historical manual results separate from new automated evidence.

**Learn:** ACID, pessimistic locks, race conditions, transaction isolation, replay detection..

**Done when:** Dedicated automated suites pass with real DB evidence for locks and transactions; document unresolved risks rather than calling auth production-ready prematurely.

**Save feature notes:** `docs/features/04-auth-tests.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 04: Automated authentication and session tests
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 04 — Automated authentication and session tests. Priority: Required.
Dependencies: Complete or explicitly disposition Part 03; all earlier required prerequisites remain in effect. Read docs/features/03-api-conventions.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/03-api-conventions.md, and docs/database-schema.md, docs/dependency-map.md, docs/features/authentication.md, docs/features/openapi-swagger.md. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Add JWT helper and middleware unit tests, session/refresh repository tests and isolated PostgreSQL integration tests. Test login transaction failure, expiry, rotation, reuse, logout, revoked sessions, wrong owners and inactive accounts. Use deterministic barriers for real lock contention, concurrent refresh/logout, rollback and recovery. Review strict replay policy and refresh/session owner invariant; fix any confirmed defects. Run Go race detector where supported; it is not a DB lock test.
React scope: No UI yet.
Test scope: JWT wrong algorithm/type/claims, expiration boundaries, rollback, parallel requests, session isolation, immediate invalidation for new requests, repeated logout. Keep historical manual results separate from new automated evidence.
Learning goals: ACID, pessimistic locks, race conditions, transaction isolation, replay detection..
Acceptance criteria: Dedicated automated suites pass with real DB evidence for locks and transactions; document unresolved risks rather than calling auth production-ready prematurely.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 04 — Automated authentication and session tests. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/04-auth-tests.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 05 — Authentication rate limiting and abuse protection. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 05 — Authentication rate limiting and abuse protection

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 04; all earlier required prerequisites remain in effect. Read docs/features/04-auth-tests.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Implement bounded login/register/refresh limits for initial single instance; combine appropriate IP/account keys and trusted proxy handling; avoid account enumeration and unbounded limiter memory. Define 429 and Retry-After; consider timing mitigation for unknown users and redact sensitive logs. Update OpenAPI.

**React UI:** No UI yet; define user-friendly 429 message for Part 6.

**Testing:** Burst and sustained requests, independent keys, spoofed forwarded headers, expiry/reset, concurrent access and normal traffic.

**Learn:** Token bucket/sliding window, brute-force protection, backpressure..

**Done when:** Rate limits tested, documented and observable; multi-instance limitation recorded for later Redis or gateway policy.

**Save feature notes:** `docs/features/05-auth-rate-limiting.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 05: Authentication rate limiting and abuse protection
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 05 — Authentication rate limiting and abuse protection. Priority: Required.
Dependencies: Complete or explicitly disposition Part 04; all earlier required prerequisites remain in effect. Read docs/features/04-auth-tests.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/04-auth-tests.md, and docs/database-schema.md, docs/dependency-map.md, docs/features/authentication.md, docs/features/openapi-swagger.md. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Implement bounded login/register/refresh limits for initial single instance; combine appropriate IP/account keys and trusted proxy handling; avoid account enumeration and unbounded limiter memory. Define 429 and Retry-After; consider timing mitigation for unknown users and redact sensitive logs. Update OpenAPI.
React scope: No UI yet; define user-friendly 429 message for Part 6.
Test scope: Burst and sustained requests, independent keys, spoofed forwarded headers, expiry/reset, concurrent access and normal traffic.
Learning goals: Token bucket/sliding window, brute-force protection, backpressure..
Acceptance criteria: Rate limits tested, documented and observable; multi-instance limitation recorded for later Redis or gateway policy.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 05 — Authentication rate limiting and abuse protection. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/05-auth-rate-limiting.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 06 — React foundation and secure browser authentication. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 06 — React foundation and secure browser authentication

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 05; all earlier required prerequisites remain in effect. Read docs/features/05-auth-rate-limiting.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Choose and document browser token design: short-lived access token in memory, refresh token in HttpOnly Secure cookie for production (or explicit same-origin BFF alternative). Implement cookie refresh/logout, explicit origins and credentialed CORS where needed, CSRF defenses and cookie path/expiry; retain existing clients only if intentionally supported. Configure local and staging HTTPS behavior. Update API contracts and auth tests.

**React UI:** Use the separate `kirana-connect-ui` repository with React, TypeScript, Vite, Tailwind, React Router, TanStack Query and React Hook Form. Build shared responsive layout, typed API client from OpenAPI, register/login/profile/logout screens, loading/errors and route guards. Serialize refresh within/across tabs, retry each request once, clear state on failed refresh, handle 429 and lost responses safely.

**Testing:** Frontend build/typecheck, component tests, browser registration/login/profile/logout; expiry/reload, simultaneous 401s and multiple tabs, CSRF and cookie tests, invalid session redirect.

**Learn:** Browser sessions, XSS/CSRF, concurrency, server state, accessibility..

**Done when:** A working local browser authentication flow with secure token policy and tests; no long-lived refresh token in localStorage.

**Save feature notes:** `docs/features/06-react-auth.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 06: React foundation and secure browser authentication
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 06 — React foundation and secure browser authentication. Priority: Required.
Dependencies: Complete or explicitly disposition Part 05; all earlier required prerequisites remain in effect. Read docs/features/05-auth-rate-limiting.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/05-auth-rate-limiting.md, and docs/database-schema.md, docs/dependency-map.md, docs/features/authentication.md, docs/features/openapi-swagger.md. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Choose and document browser token design: short-lived access token in memory, refresh token in HttpOnly Secure cookie for production (or explicit same-origin BFF alternative). Implement cookie refresh/logout, explicit origins and credentialed CORS where needed, CSRF defenses and cookie path/expiry; retain existing clients only if intentionally supported. Configure local and staging HTTPS behavior. Update API contracts and auth tests.
React scope: Use the separate `kirana-connect-ui` repository with React, TypeScript, Vite, Tailwind, React Router, TanStack Query and React Hook Form. Build shared responsive layout, typed API client from OpenAPI, register/login/profile/logout screens, loading/errors and route guards. Serialize refresh within/across tabs, retry each request once, clear state on failed refresh, handle 429 and lost responses safely.
Test scope: Frontend build/typecheck, component tests, browser registration/login/profile/logout; expiry/reload, simultaneous 401s and multiple tabs, CSRF and cookie tests, invalid session redirect.
Learning goals: Browser sessions, XSS/CSRF, concurrency, server state, accessibility..
Acceptance criteria: A working local browser authentication flow with secure token policy and tests; no long-lived refresh token in localStorage.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 06 — React foundation and secure browser authentication. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/06-react-auth.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 07 — Roles and resource authorization. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 07 — Roles and resource authorization

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 06; all earlier required prerequisites remain in effect. Read docs/features/06-react-auth.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Design roles for customer, vendor, admin and shop-scoped staff; permit multiple roles only if documented. Add safe migrations, role assignment rules, admin bootstrap outside public signup, server-side authorization middleware/policies. Define how permission changes take effect on active sessions and prevent privilege escalation.

**React UI:** Add role-aware navigation and protected layouts to existing React app; display access denied and role-specific landing pages.

**Testing:** Unauthorized/forbidden, role changes, public signup cannot grant admin, cross-shop and cross-user access, direct API calls despite hidden UI.

**Learn:** RBAC, least privilege, multi-tenancy, BOLA/IDOR..

**Done when:** Role matrix and tests prove backend authorization; UI follows actual permissions.

**Save feature notes:** `docs/features/07-rbac.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 07: Roles and resource authorization
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 07 — Roles and resource authorization. Priority: Required.
Dependencies: Complete or explicitly disposition Part 06; all earlier required prerequisites remain in effect. Read docs/features/06-react-auth.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/06-react-auth.md, and docs/database-schema.md, docs/dependency-map.md, docs/features/authentication.md, docs/features/openapi-swagger.md. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Design roles for customer, vendor, admin and shop-scoped staff; permit multiple roles only if documented. Add safe migrations, role assignment rules, admin bootstrap outside public signup, server-side authorization middleware/policies. Define how permission changes take effect on active sessions and prevent privilege escalation.
React scope: Add role-aware navigation and protected layouts to existing React app; display access denied and role-specific landing pages.
Test scope: Unauthorized/forbidden, role changes, public signup cannot grant admin, cross-shop and cross-user access, direct API calls despite hidden UI.
Learning goals: RBAC, least privilege, multi-tenancy, BOLA/IDOR..
Acceptance criteria: Role matrix and tests prove backend authorization; UI follows actual permissions.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 07 — Roles and resource authorization. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/07-rbac.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 08 — Password change, reset and account verification. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 08 — Password change, reset and account verification

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 07; all earlier required prerequisites remain in effect. Read docs/features/07-rbac.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Implement password change, secure single-use hashed reset tokens and email/phone verification via a chosen provider. Use TTL, attempt/resend limits, generic responses and session revocation policy; sandbox provider and avoid logging codes. Decide launch verification policy.

**React UI:** Build forgot/reset/change password, verification and resend screens; show safe errors and expiry states.

**Testing:** Expired/reused token, wrong OTP, provider failure, enumeration, session invalidation and rate limits.

**Learn:** One-time tokens, TTL, identity verification, external failure handling..

**Done when:** Complete tested recovery and verification flow with provider configuration and policy documented.

**Save feature notes:** `docs/features/08-password-recovery.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 08: Password change, reset and account verification
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 08 — Password change, reset and account verification. Priority: Required.
Dependencies: Complete or explicitly disposition Part 07; all earlier required prerequisites remain in effect. Read docs/features/07-rbac.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/07-rbac.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Implement password change, secure single-use hashed reset tokens and email/phone verification via a chosen provider. Use TTL, attempt/resend limits, generic responses and session revocation policy; sandbox provider and avoid logging codes. Decide launch verification policy.
React scope: Build forgot/reset/change password, verification and resend screens; show safe errors and expiry states.
Test scope: Expired/reused token, wrong OTP, provider failure, enumeration, session invalidation and rate limits.
Learning goals: One-time tokens, TTL, identity verification, external failure handling..
Acceptance criteria: Complete tested recovery and verification flow with provider configuration and policy documented.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 08 — Password change, reset and account verification. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/08-password-recovery.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 09 — Session controls and cleanup. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 09 — Session controls and cleanup

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 08; all earlier required prerequisites remain in effect. Read docs/features/08-password-recovery.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Add list current sessions, revoke one/all and bounded cleanup of expired sessions/tokens without breaking replay detection or FKs. Decide retention and old-token logout policy; account deactivation/privacy deletion policy and ownership checks. Schedule cleanup safely.

**React UI:** Build account security page with session list, current-device marker if supported, revoke controls and logout-all.

**Testing:** Cross-user revocation, repeat calls, expired cleanup, concurrent refresh/revoke, inactive accounts.

**Learn:** Session lifecycle, idempotency, scheduled jobs, retention..

**Done when:** Session controls work end-to-end; cleanup and account lifecycle policy tested.

**Save feature notes:** `docs/features/09-session-management.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 09: Session controls and cleanup
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 09 — Session controls and cleanup. Priority: Required.
Dependencies: Complete or explicitly disposition Part 08; all earlier required prerequisites remain in effect. Read docs/features/08-password-recovery.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/08-password-recovery.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Add list current sessions, revoke one/all and bounded cleanup of expired sessions/tokens without breaking replay detection or FKs. Decide retention and old-token logout policy; account deactivation/privacy deletion policy and ownership checks. Schedule cleanup safely.
React scope: Build account security page with session list, current-device marker if supported, revoke controls and logout-all.
Test scope: Cross-user revocation, repeat calls, expired cleanup, concurrent refresh/revoke, inactive accounts.
Learning goals: Session lifecycle, idempotency, scheduled jobs, retention..
Acceptance criteria: Session controls work end-to-end; cleanup and account lifecycle policy tested.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 09 — Session controls and cleanup. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/09-session-management.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 10 — Vendor registration and admin verification. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 10 — Vendor registration and admin verification

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 09; all earlier required prerequisites remain in effect. Read docs/features/09-session-management.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Use existing users/vendors schema; define application fields, optional GST validation, pending/approved/rejected transitions and audit history. Keep account active status separate from vendor approval; enforce permissions in service and DB writes.

**React UI:** Vendor application form and status page; admin review queue with approve/reject and reasons.

**Testing:** Duplicate application, optional GST, unauthorized approval, rejected/inactive vendor and repeated transitions.

**Learn:** State machine, transactions, audit, authorization..

**Done when:** Verified vendor can proceed to shop creation; unapproved vendor cannot operate.

**Save feature notes:** `docs/features/10-vendor-onboarding.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 10: Vendor registration and admin verification
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 10 — Vendor registration and admin verification. Priority: Required.
Dependencies: Complete or explicitly disposition Part 09; all earlier required prerequisites remain in effect. Read docs/features/09-session-management.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/09-session-management.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Use existing users/vendors schema; define application fields, optional GST validation, pending/approved/rejected transitions and audit history. Keep account active status separate from vendor approval; enforce permissions in service and DB writes.
React scope: Vendor application form and status page; admin review queue with approve/reject and reasons.
Test scope: Duplicate application, optional GST, unauthorized approval, rejected/inactive vendor and repeated transitions.
Learning goals: State machine, transactions, audit, authorization..
Acceptance criteria: Verified vendor can proceed to shop creation; unapproved vendor cannot operate.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 10 — Vendor registration and admin verification. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/10-vendor-onboarding.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 11 — Shop management and serviceability. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 11 — Shop management and serviceability

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 10; all earlier required prerequisites remain in effect. Read docs/features/10-vendor-onboarding.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Implement create/read/update/deactivate for owned shops, address/pincode/location validation, hours/timezone, temporary closure and delivery area rules. Start with simple postal code or radius model and document limits; no public inactive shops.

**React UI:** Vendor shop list/form, opening-hours and delivery settings; public shop summary when eligible.

**Testing:** Cross-vendor access, approval checks, closed shop, invalid coordinates, serviceability boundaries.

**Learn:** Ownership, geospatial modelling, domain validation..

**Done when:** Approved vendor can manage own shops and customers see only eligible shops.

**Save feature notes:** `docs/features/11-shop-management.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 11: Shop management and serviceability
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 11 — Shop management and serviceability. Priority: Required.
Dependencies: Complete or explicitly disposition Part 10; all earlier required prerequisites remain in effect. Read docs/features/10-vendor-onboarding.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/10-vendor-onboarding.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Implement create/read/update/deactivate for owned shops, address/pincode/location validation, hours/timezone, temporary closure and delivery area rules. Start with simple postal code or radius model and document limits; no public inactive shops.
React scope: Vendor shop list/form, opening-hours and delivery settings; public shop summary when eligible.
Test scope: Cross-vendor access, approval checks, closed shop, invalid coordinates, serviceability boundaries.
Learning goals: Ownership, geospatial modelling, domain validation..
Acceptance criteria: Approved vendor can manage own shops and customers see only eligible shops.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 11 — Shop management and serviceability. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/11-shop-management.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 12 — Shop staff and delivery permissions. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 12 — Shop staff and delivery permissions

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 11; all earlier required prerequisites remain in effect. Read docs/features/11-shop-management.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Model shop membership and invitations/assignment; scope delivery staff to their shop and revoke access on removal; avoid granting global vendor privileges.

**React UI:** Vendor staff list/invite/remove; delivery staff landing page.

**Testing:** Wrong shop, expired/repeated invite, removed staff and direct API authorization.

**Learn:** Scoped RBAC, tenancy, least privilege..

**Done when:** Staff membership and permissions enforced end-to-end.

**Save feature notes:** `docs/features/12-shop-staff.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 12: Shop staff and delivery permissions
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 12 — Shop staff and delivery permissions. Priority: Required.
Dependencies: Complete or explicitly disposition Part 11; all earlier required prerequisites remain in effect. Read docs/features/11-shop-management.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/11-shop-management.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Model shop membership and invitations/assignment; scope delivery staff to their shop and revoke access on removal; avoid granting global vendor privileges.
React scope: Vendor staff list/invite/remove; delivery staff landing page.
Test scope: Wrong shop, expired/repeated invite, removed staff and direct API authorization.
Learning goals: Scoped RBAC, tenancy, least privilege..
Acceptance criteria: Staff membership and permissions enforced end-to-end.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 12 — Shop staff and delivery permissions. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/12-shop-staff.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 13 — Categories and product catalog. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 13 — Categories and product catalog

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 12; all earlier required prerequisites remain in effect. Read docs/features/12-shop-staff.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Build category and canonical product tables, units (piece/gram/kg/ml/litre with defined base quantities), validation and admin/vendor creation policy; keep personal grocery list separate. Add pagination/indexes for new listing endpoints.

**React UI:** Admin category editor and product catalog screens; vendor product selector.

**Testing:** Duplicate categories/products, invalid units, inactive products, authorization, pagination.

**Learn:** Normalization, domain modelling, indexes..

**Done when:** Catalog is searchable and manageable; product and shop listing are separate concepts.

**Save feature notes:** `docs/features/13-catalog.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 13: Categories and product catalog
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 13 — Categories and product catalog. Priority: Required.
Dependencies: Complete or explicitly disposition Part 12; all earlier required prerequisites remain in effect. Read docs/features/12-shop-staff.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/12-shop-staff.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Build category and canonical product tables, units (piece/gram/kg/ml/litre with defined base quantities), validation and admin/vendor creation policy; keep personal grocery list separate. Add pagination/indexes for new listing endpoints.
React scope: Admin category editor and product catalog screens; vendor product selector.
Test scope: Duplicate categories/products, invalid units, inactive products, authorization, pagination.
Learning goals: Normalization, domain modelling, indexes..
Acceptance criteria: Catalog is searchable and manageable; product and shop listing are separate concepts.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 13 — Categories and product catalog. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/13-catalog.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 14 — Shop product listings and prices. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 14 — Shop product listings and prices

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 13; all earlier required prerequisites remain in effect. Read docs/features/13-catalog.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Create shop-product association, unique constraints, active status, unit/price policy using integer minor units or exact decimal with currency. Define discounts, validity windows and safe rounding. Do not trust frontend prices.

**React UI:** Vendor listing editor with price, unit and availability; customer product cards with prices.

**Testing:** Same product different shops, invalid prices, discount boundaries, cross-shop access.

**Learn:** Many-to-many relationships, money precision, constraints..

**Done when:** Shop-specific prices and discounts correct and scoped.

**Save feature notes:** `docs/features/14-listings-pricing.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 14: Shop product listings and prices
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 14 — Shop product listings and prices. Priority: Required.
Dependencies: Complete or explicitly disposition Part 13; all earlier required prerequisites remain in effect. Read docs/features/13-catalog.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/13-catalog.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Create shop-product association, unique constraints, active status, unit/price policy using integer minor units or exact decimal with currency. Define discounts, validity windows and safe rounding. Do not trust frontend prices.
React scope: Vendor listing editor with price, unit and availability; customer product cards with prices.
Test scope: Same product different shops, invalid prices, discount boundaries, cross-shop access.
Learning goals: Many-to-many relationships, money precision, constraints..
Acceptance criteria: Shop-specific prices and discounts correct and scoped.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 14 — Shop product listings and prices. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/14-listings-pricing.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 15 — Inventory and stock adjustments. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 15 — Inventory and stock adjustments

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 14; all earlier required prerequisites remain in effect. Read docs/features/14-listings-pricing.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Track available/on-hand/reserved quantities using consistent base units; add adjustment audit/ledger and atomic nonnegative updates; define reservation/release/commit interfaces for checkout. Do not reserve merely on cart add.

**React UI:** Vendor stock screen, adjustment history and out-of-stock indicators.

**Testing:** Concurrent adjustments, last-unit conflict, zero stock, invalid units, rollback.

**Learn:** Atomic updates, optimistic/pessimistic locking, invariants..

**Done when:** Stock never negative and operations auditable; reservation model ready for orders.

**Save feature notes:** `docs/features/15-inventory.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 15: Inventory and stock adjustments
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 15 — Inventory and stock adjustments. Priority: Required.
Dependencies: Complete or explicitly disposition Part 14; all earlier required prerequisites remain in effect. Read docs/features/14-listings-pricing.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/14-listings-pricing.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Track available/on-hand/reserved quantities using consistent base units; add adjustment audit/ledger and atomic nonnegative updates; define reservation/release/commit interfaces for checkout. Do not reserve merely on cart add.
React scope: Vendor stock screen, adjustment history and out-of-stock indicators.
Test scope: Concurrent adjustments, last-unit conflict, zero stock, invalid units, rollback.
Learning goals: Atomic updates, optimistic/pessimistic locking, invariants..
Acceptance criteria: Stock never negative and operations auditable; reservation model ready for orders.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 15 — Inventory and stock adjustments. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/15-inventory.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 16 — Product and shop image uploads. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 16 — Product and shop image uploads

**Priority:** Required for chosen image experience.
**Before starting:** Complete or explicitly disposition Part 15; all earlier required prerequisites remain in effect. Read docs/features/15-inventory.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Implement validated image metadata, size/type limits and authorized object storage uploads; use a local emulator or development storage adapter, not database blobs; plan signed URLs, cleanup and public access policy.

**React UI:** Upload/preview/remove images with progress and failures; accessible image fallback.

**Testing:** Unauthorized uploads, oversized/invalid files, orphan cleanup, expired URLs.

**Learn:** Object storage, signed URLs, CDN basics..

**Done when:** Images display safely; storage abstraction and cleanup tested.

**Save feature notes:** `docs/features/16-images.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 16: Product and shop image uploads
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 16 — Product and shop image uploads. Priority: Required for chosen image experience.
Dependencies: Complete or explicitly disposition Part 15; all earlier required prerequisites remain in effect. Read docs/features/15-inventory.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/15-inventory.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Implement validated image metadata, size/type limits and authorized object storage uploads; use a local emulator or development storage adapter, not database blobs; plan signed URLs, cleanup and public access policy.
React scope: Upload/preview/remove images with progress and failures; accessible image fallback.
Test scope: Unauthorized uploads, oversized/invalid files, orphan cleanup, expired URLs.
Learning goals: Object storage, signed URLs, CDN basics..
Acceptance criteria: Images display safely; storage abstraction and cleanup tested.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 16 — Product and shop image uploads. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/16-images.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 17 — Customer onboarding and addresses. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 17 — Customer onboarding and addresses

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 16; all earlier required prerequisites remain in effect. Read docs/features/16-images.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Use customers table, create customer profile transactionally according to RBAC policy; add address model, default address, validation, privacy and ownership. Define snapshot behavior for orders.

**React UI:** Customer profile and address management forms with default selection.

**Testing:** Duplicate profiles, another user's address, default address races, invalid pincode.

**Learn:** One-to-many, ownership, privacy..

**Done when:** Customer can manage only own addresses and select delivery location.

**Save feature notes:** `docs/features/17-customer-profile.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 17: Customer onboarding and addresses
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 17 — Customer onboarding and addresses. Priority: Required.
Dependencies: Complete or explicitly disposition Part 16; all earlier required prerequisites remain in effect. Read docs/features/16-images.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/16-images.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Use customers table, create customer profile transactionally according to RBAC policy; add address model, default address, validation, privacy and ownership. Define snapshot behavior for orders.
React scope: Customer profile and address management forms with default selection.
Test scope: Duplicate profiles, another user's address, default address races, invalid pincode.
Learning goals: One-to-many, ownership, privacy..
Acceptance criteria: Customer can manage only own addresses and select delivery location.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 17 — Customer onboarding and addresses. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/17-customer-profile.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 18 — Nearby shops, search and pagination. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 18 — Nearby shops, search and pagination

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 17; all earlier required prerequisites remain in effect. Read docs/features/17-customer-profile.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Implement serviceable shop discovery, shop product search, filter/sort and stable pagination. Start with PostgreSQL indexes and query plans; use postal codes/radius as agreed. Exclude inactive/unapproved shops/listings and show current availability.

**React UI:** Mobile-friendly browse, search, category filters, shop details and empty/loading states.

**Testing:** Boundary locations, inactive data, deterministic page ordering, large lists and search inputs.

**Learn:** Spatial queries, indexing, cursor/offset pagination..

**Done when:** Customer can find eligible shops and products with bounded queries.

**Save feature notes:** `docs/features/18-discovery.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 18: Nearby shops, search and pagination
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 18 — Nearby shops, search and pagination. Priority: Required.
Dependencies: Complete or explicitly disposition Part 17; all earlier required prerequisites remain in effect. Read docs/features/17-customer-profile.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/17-customer-profile.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Implement serviceable shop discovery, shop product search, filter/sort and stable pagination. Start with PostgreSQL indexes and query plans; use postal codes/radius as agreed. Exclude inactive/unapproved shops/listings and show current availability.
React scope: Mobile-friendly browse, search, category filters, shop details and empty/loading states.
Test scope: Boundary locations, inactive data, deterministic page ordering, large lists and search inputs.
Learning goals: Spatial queries, indexing, cursor/offset pagination..
Acceptance criteria: Customer can find eligible shops and products with bounded queries.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 18 — Nearby shops, search and pagination. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/18-discovery.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 19 — Shopping cart. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 19 — Shopping cart

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 18; all earlier required prerequisites remain in effect. Read docs/features/18-discovery.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Implement one-shop cart initially, quantity changes, ownership, server-calculated estimated totals and availability checks. Define cart expiry/cleanup and price change behavior; do not promise stock until reservation.

**React UI:** Cart page, add/remove/update, shop-switch confirmation, price/stock warnings.

**Testing:** Concurrent updates, invalid quantities, shop switch, stale prices and cross-user access.

**Learn:** State management, validation, consistency..

**Done when:** Cart accurately displays estimated totals and handles changed stock/price.

**Save feature notes:** `docs/features/19-cart.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 19: Shopping cart
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 19 — Shopping cart. Priority: Required.
Dependencies: Complete or explicitly disposition Part 18; all earlier required prerequisites remain in effect. Read docs/features/18-discovery.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/18-discovery.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Implement one-shop cart initially, quantity changes, ownership, server-calculated estimated totals and availability checks. Define cart expiry/cleanup and price change behavior; do not promise stock until reservation.
React scope: Cart page, add/remove/update, shop-switch confirmation, price/stock warnings.
Test scope: Concurrent updates, invalid quantities, shop switch, stale prices and cross-user access.
Learning goals: State management, validation, consistency..
Acceptance criteria: Cart accurately displays estimated totals and handles changed stock/price.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 19 — Shopping cart. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/19-cart.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 20 — Checkout, order creation and stock reservation. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 20 — Checkout, order creation and stock reservation

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 19; all earlier required prerequisites remain in effect. Read docs/features/19-cart.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Define order/order-item snapshots, delivery address snapshot, charges and payment status; begin with COD. Validate shop/serviceability, calculate totals server-side, reserve stock and create order/status history in one transaction. Add scoped idempotency key with payload fingerprint and replay result; expiry/release policy.

**React UI:** Checkout review, address selection, COD, order confirmation; stable idempotency key across retries.

**Testing:** Concurrent last-unit orders, duplicate key/same and different payload, rollback, price changes, closed shop and invalid cart.

**Learn:** ACID, inventory reservation, idempotency, concurrency..

**Done when:** One order per valid retry, no overselling, correct snapshot and recoverable failure.

**Save feature notes:** `docs/features/20-orders.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 20: Checkout, order creation and stock reservation
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 20 — Checkout, order creation and stock reservation. Priority: Required.
Dependencies: Complete or explicitly disposition Part 19; all earlier required prerequisites remain in effect. Read docs/features/19-cart.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/19-cart.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Define order/order-item snapshots, delivery address snapshot, charges and payment status; begin with COD. Validate shop/serviceability, calculate totals server-side, reserve stock and create order/status history in one transaction. Add scoped idempotency key with payload fingerprint and replay result; expiry/release policy.
React scope: Checkout review, address selection, COD, order confirmation; stable idempotency key across retries.
Test scope: Concurrent last-unit orders, duplicate key/same and different payload, rollback, price changes, closed shop and invalid cart.
Learning goals: ACID, inventory reservation, idempotency, concurrency..
Acceptance criteria: One order per valid retry, no overselling, correct snapshot and recoverable failure.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 20 — Checkout, order creation and stock reservation. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/20-orders.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 21 — Order workflow, cancellation and history. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 21 — Order workflow, cancellation and history

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 20; all earlier required prerequisites remain in effect. Read docs/features/20-orders.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Define permitted transitions and actor permissions: placed, accepted, preparing, ready, out for delivery, delivered plus rejected/cancelled. Record audit history, reserve/consume/release exactly once and expire abandoned reservations; implement customer/vendor history with pagination.

**React UI:** Customer order list/detail/status, vendor order queue and accept/reject/prepare/cancel controls.

**Testing:** Invalid transitions, concurrent cancellation/acceptance, repeated commands, stock restoration and cross-shop access.

**Learn:** State machines, compensating actions, audit..

**Done when:** Order lifecycle and stock accounting remain consistent across retries and cancellations.

**Save feature notes:** `docs/features/21-order-lifecycle.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 21: Order workflow, cancellation and history
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 21 — Order workflow, cancellation and history. Priority: Required.
Dependencies: Complete or explicitly disposition Part 20; all earlier required prerequisites remain in effect. Read docs/features/20-orders.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/20-orders.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Define permitted transitions and actor permissions: placed, accepted, preparing, ready, out for delivery, delivered plus rejected/cancelled. Record audit history, reserve/consume/release exactly once and expire abandoned reservations; implement customer/vendor history with pagination.
React scope: Customer order list/detail/status, vendor order queue and accept/reject/prepare/cancel controls.
Test scope: Invalid transitions, concurrent cancellation/acceptance, repeated commands, stock restoration and cross-shop access.
Learning goals: State machines, compensating actions, audit..
Acceptance criteria: Order lifecycle and stock accounting remain consistent across retries and cancellations.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 21 — Order workflow, cancellation and history. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/21-order-lifecycle.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 22 — Delivery assignment and cash on delivery. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 22 — Delivery assignment and cash on delivery

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 21; all earlier required prerequisites remain in effect. Read docs/features/21-order-lifecycle.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Assign eligible shop staff, define pickup/out-for-delivery/delivered transitions and delivery charge/estimate rules (final amounts at checkout). Track COD collection separately from delivery; add proof/confirmation policy and minimal necessary address exposure.

**React UI:** Vendor assignment panel, staff mobile delivery screen, customer tracking and COD status.

**Testing:** Wrong staff/shop, duplicate completion, rejected transitions, failed delivery and COD reconciliation.

**Learn:** Workflow, state separation, authorization..

**Done when:** Customer can complete an end-to-end local COD order with vendor and staff UI.

**Save feature notes:** `docs/features/22-delivery-cod.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 22: Delivery assignment and cash on delivery
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 22 — Delivery assignment and cash on delivery. Priority: Required.
Dependencies: Complete or explicitly disposition Part 21; all earlier required prerequisites remain in effect. Read docs/features/21-order-lifecycle.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/21-order-lifecycle.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Assign eligible shop staff, define pickup/out-for-delivery/delivered transitions and delivery charge/estimate rules (final amounts at checkout). Track COD collection separately from delivery; add proof/confirmation policy and minimal necessary address exposure.
React scope: Vendor assignment panel, staff mobile delivery screen, customer tracking and COD status.
Test scope: Wrong staff/shop, duplicate completion, rejected transitions, failed delivery and COD reconciliation.
Learning goals: Workflow, state separation, authorization..
Acceptance criteria: Customer can complete an end-to-end local COD order with vendor and staff UI.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 22 — Delivery assignment and cash on delivery. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/22-delivery-cod.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 23 — Reliable notifications and background jobs. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 23 — Reliable notifications and background jobs

**Priority:** Required for launch-critical messages.
**Before starting:** Complete or explicitly disposition Part 22; all earlier required prerequisites remain in effect. Read docs/features/22-delivery-cod.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Start with persisted notification/job records and worker in monolith; atomically enqueue important order events with business writes where needed. Add bounded retries/backoff, deduplication, reservation expiry and monitoring; choose email/SMS/push only when useful.

**React UI:** Notification list/status and order refresh/polling; preference settings if needed.

**Testing:** Duplicate jobs, provider outage, restart, backoff, expiry races and bounded worker concurrency.

**Learn:** Outbox basics, eventual consistency, worker pools, backpressure..

**Done when:** Notifications do not block orders; jobs survive restart and failures are visible.

**Save feature notes:** `docs/features/23-notifications.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 23: Reliable notifications and background jobs
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 23 — Reliable notifications and background jobs. Priority: Required for launch-critical messages.
Dependencies: Complete or explicitly disposition Part 22; all earlier required prerequisites remain in effect. Read docs/features/22-delivery-cod.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/22-delivery-cod.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Start with persisted notification/job records and worker in monolith; atomically enqueue important order events with business writes where needed. Add bounded retries/backoff, deduplication, reservation expiry and monitoring; choose email/SMS/push only when useful.
React scope: Notification list/status and order refresh/polling; preference settings if needed.
Test scope: Duplicate jobs, provider outage, restart, backoff, expiry races and bounded worker concurrency.
Learning goals: Outbox basics, eventual consistency, worker pools, backpressure..
Acceptance criteria: Notifications do not block orders; jobs survive restart and failures are visible.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 23 — Reliable notifications and background jobs. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/23-notifications.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 24 — Customer support and basic administration. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 24 — Customer support and basic administration

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 23; all earlier required prerequisites remain in effect. Read docs/features/23-notifications.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Implement order issue reporting and admin support workflow, audit actions and vendor/account suspension policy; define missing-item/failed-delivery resolution. Include data access/retention/deletion procedures and legal/business review requirements before launch.

**React UI:** Customer issue form/status; admin support dashboard and vendor moderation.

**Testing:** Only eligible users see own issues, audited admin actions, suspension effects and privacy access checks.

**Learn:** Audit trails, privacy, operational workflows..

**Done when:** Basic support and escalation process tested and documented.

**Save feature notes:** `docs/features/24-support.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 24: Customer support and basic administration
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 24 — Customer support and basic administration. Priority: Required.
Dependencies: Complete or explicitly disposition Part 23; all earlier required prerequisites remain in effect. Read docs/features/23-notifications.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/23-notifications.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Implement order issue reporting and admin support workflow, audit actions and vendor/account suspension policy; define missing-item/failed-delivery resolution. Include data access/retention/deletion procedures and legal/business review requirements before launch.
React scope: Customer issue form/status; admin support dashboard and vendor moderation.
Test scope: Only eligible users see own issues, audited admin actions, suspension effects and privacy access checks.
Learning goals: Audit trails, privacy, operational workflows..
Acceptance criteria: Basic support and escalation process tested and documented.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 24 — Customer support and basic administration. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/24-support.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 25 — Online payments, webhooks and refunds. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 25 — Online payments, webhooks and refunds

**Priority:** Conditional: required if accepting online payment.
**Before starting:** Complete or explicitly disposition Part 24; all earlier required prerequisites remain in effect. Read docs/features/24-support.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** If online payments are selected, use gateway sandbox and hosted checkout, keep payment separate from order state, verify signed webhooks, deduplicate events, reconcile lost/late responses and refund idempotently. Define stock expiry versus late payment and never mark paid from browser redirect alone.

**React UI:** Payment selection, hosted payment handoff, pending/success/failure/refund displays.

**Testing:** Invalid signatures, repeated/out-of-order webhook, amount mismatch, late success, refund and provider outage.

**Learn:** Webhooks, eventual consistency, reconciliation, compensation..

**Done when:** Sandbox end-to-end payment/refund and reconciliation pass; no card storage.

**Save feature notes:** `docs/features/25-online-payments.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 25: Online payments, webhooks and refunds
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 25 — Online payments, webhooks and refunds. Priority: Conditional: required if accepting online payment.
Dependencies: Complete or explicitly disposition Part 24; all earlier required prerequisites remain in effect. Read docs/features/24-support.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/24-support.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: If online payments are selected, use gateway sandbox and hosted checkout, keep payment separate from order state, verify signed webhooks, deduplicate events, reconcile lost/late responses and refund idempotently. Define stock expiry versus late payment and never mark paid from browser redirect alone.
React scope: Payment selection, hosted payment handoff, pending/success/failure/refund displays.
Test scope: Invalid signatures, repeated/out-of-order webhook, amount mismatch, late success, refund and provider outage.
Learning goals: Webhooks, eventual consistency, reconciliation, compensation..
Acceptance criteria: Sandbox end-to-end payment/refund and reconciliation pass; no card storage.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 25 — Online payments, webhooks and refunds. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/25-online-payments.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 26 — Vendor earnings and settlement ledger. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 26 — Vendor earnings and settlement ledger

**Priority:** Conditional: if platform handles settlements.
**Before starting:** Complete or explicitly disposition Part 25; all earlier required prerequisites remain in effect. Read docs/features/25-online-payments.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** If platform collects money, model immutable monetary entries, commissions, refunds, payouts and reconciliation. Define tax/invoice and payout obligations with qualified advice; use gateway reporting rather than inventing balances.

**React UI:** Vendor earnings and statement pages, admin reconciliation view.

**Testing:** Duplicate events, refunds after payout, rounding, mismatches and authorization.

**Learn:** Financial ledger, reconciliation, monetary invariants..

**Done when:** Balances reconcile to payment provider and audited records.

**Save feature notes:** `docs/features/26-settlements.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 26: Vendor earnings and settlement ledger
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 26 — Vendor earnings and settlement ledger. Priority: Conditional: if platform handles settlements.
Dependencies: Complete or explicitly disposition Part 25; all earlier required prerequisites remain in effect. Read docs/features/25-online-payments.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/25-online-payments.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: If platform collects money, model immutable monetary entries, commissions, refunds, payouts and reconciliation. Define tax/invoice and payout obligations with qualified advice; use gateway reporting rather than inventing balances.
React scope: Vendor earnings and statement pages, admin reconciliation view.
Test scope: Duplicate events, refunds after payout, rounding, mismatches and authorization.
Learning goals: Financial ledger, reconciliation, monetary invariants..
Acceptance criteria: Balances reconcile to payment provider and audited records.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 26 — Vendor earnings and settlement ledger. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/26-settlements.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 27 — Wishlist, reviews and bulk product operations. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 27 — Wishlist, reviews and bulk product operations

**Priority:** Optional.
**Before starting:** Complete or explicitly disposition Part 26; all earlier required prerequisites remain in effect. Read docs/features/26-settlements.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Add favourites with unique constraints, reviews tied to eligible delivered orders with moderation, CSV/batch product operations with validation and bounded jobs. Implement separately inside this part if large.

**React UI:** Wishlist, review form/moderation, vendor batch upload/results.

**Testing:** Duplicate favourites/reviews, ineligible reviews, malformed CSV, partial failures and ownership.

**Learn:** Idempotency, batch processing, moderation..

**Done when:** Optional enhancements tested; may skip without blocking basic launch.

**Save feature notes:** `docs/features/27-extras.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 27: Wishlist, reviews and bulk product operations
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 27 — Wishlist, reviews and bulk product operations. Priority: Optional.
Dependencies: Complete or explicitly disposition Part 26; all earlier required prerequisites remain in effect. Read docs/features/26-settlements.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/26-settlements.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Add favourites with unique constraints, reviews tied to eligible delivered orders with moderation, CSV/batch product operations with validation and bounded jobs. Implement separately inside this part if large.
React scope: Wishlist, review form/moderation, vendor batch upload/results.
Test scope: Duplicate favourites/reviews, ineligible reviews, malformed CSV, partial failures and ownership.
Learning goals: Idempotency, batch processing, moderation..
Acceptance criteria: Optional enhancements tested; may skip without blocking basic launch.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 27 — Wishlist, reviews and bulk product operations. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/27-extras.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 28 — Production runtime, Docker and security hardening. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 28 — Production runtime, Docker and security hardening

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 27; all earlier required prerequisites remain in effect. Read docs/features/27-extras.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Add liveness/readiness, bounded startup retry, HTTP timeouts, graceful shutdown and DB cleanup. Harden Docker non-root, image pinning/scanning, environment validation, secret manager strategy, TLS termination, explicit CORS/CSRF, secure headers and Swagger production policy. Review OWASP risks and dependency vulnerabilities.

**React UI:** Review CSP compatibility, accessibility, secure browser behavior and error pages.

**Testing:** Docker build/run with disposable DB, readiness failure/recovery, graceful stop, TLS/cookie tests and vulnerability checks.

**Learn:** Lifecycle, defense in depth, least privilege..

**Done when:** Production-like container starts/stops safely; secrets and public endpoints reviewed.

**Save feature notes:** `docs/features/28-runtime.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 28: Production runtime, Docker and security hardening
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 28 — Production runtime, Docker and security hardening. Priority: Required.
Dependencies: Complete or explicitly disposition Part 27; all earlier required prerequisites remain in effect. Read docs/features/27-extras.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/27-extras.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Add liveness/readiness, bounded startup retry, HTTP timeouts, graceful shutdown and DB cleanup. Harden Docker non-root, image pinning/scanning, environment validation, secret manager strategy, TLS termination, explicit CORS/CSRF, secure headers and Swagger production policy. Review OWASP risks and dependency vulnerabilities.
React scope: Review CSP compatibility, accessibility, secure browser behavior and error pages.
Test scope: Docker build/run with disposable DB, readiness failure/recovery, graceful stop, TLS/cookie tests and vulnerability checks.
Learning goals: Lifecycle, defense in depth, least privilege..
Acceptance criteria: Production-like container starts/stops safely; secrets and public endpoints reviewed.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 28 — Production runtime, Docker and security hardening. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/28-runtime.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 29 — Extend CI and release automation. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 29 — Extend CI and release automation

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 28; all earlier required prerequisites remain in effect. Read docs/features/28-runtime.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Retain existing GitHub Actions lint/test/build; add vet, isolated MySQL tests, race checks where supported, OpenAPI validation, dependency/secret/image scans and frontend lint/typecheck/test/build. Publish versioned images and stage deployment with approvals; protect main and avoid production credentials in PR jobs.

**React UI:** Frontend CI and Playwright smoke suite.

**Testing:** Deliberately failing test blocks merge; clean build artifacts and staging rollback dry run.

**Learn:** Quality gates, CI/CD, reproducibility..

**Done when:** Verified CI run and controlled release process, no duplicate CI setup.

**Save feature notes:** `docs/features/29-ci-cd.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 29: Extend CI and release automation
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 29 — Extend CI and release automation. Priority: Required.
Dependencies: Complete or explicitly disposition Part 28; all earlier required prerequisites remain in effect. Read docs/features/28-runtime.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/28-runtime.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Retain existing GitHub Actions lint/test/build; add vet, isolated MySQL tests, race checks where supported, OpenAPI validation, dependency/secret/image scans and frontend lint/typecheck/test/build. Publish versioned images and stage deployment with approvals; protect main and avoid production credentials in PR jobs.
React scope: Frontend CI and Playwright smoke suite.
Test scope: Deliberately failing test blocks merge; clean build artifacts and staging rollback dry run.
Learning goals: Quality gates, CI/CD, reproducibility..
Acceptance criteria: Verified CI run and controlled release process, no duplicate CI setup.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 29 — Extend CI and release automation. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/29-ci-cd.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 30 — Logging, metrics, tracing and alerts. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 30 — Logging, metrics, tracing and alerts

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 29; all earlier required prerequisites remain in effect. Read docs/features/29-ci-cd.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Add request IDs, structured redacted logs, request rate/error/duration, DB pool and job metrics, OpenTelemetry traces; define initial SLOs and alerts for auth/order failures and latency. Choose managed or local dashboards and runbooks.

**React UI:** User-friendly error reference ID and admin operational visibility where appropriate; no sensitive telemetry in browser.

**Testing:** Trace a request, trigger test alert, verify no secrets/PII, simulate DB/provider failure.

**Learn:** RED metrics, SLI/SLO, tracing, incident response..

**Done when:** Operators can identify failures and receive actionable alerts.

**Save feature notes:** `docs/features/30-observability.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 30: Logging, metrics, tracing and alerts
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 30 — Logging, metrics, tracing and alerts. Priority: Required.
Dependencies: Complete or explicitly disposition Part 29; all earlier required prerequisites remain in effect. Read docs/features/29-ci-cd.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/29-ci-cd.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Add request IDs, structured redacted logs, request rate/error/duration, DB pool and job metrics, OpenTelemetry traces; define initial SLOs and alerts for auth/order failures and latency. Choose managed or local dashboards and runbooks.
React scope: User-friendly error reference ID and admin operational visibility where appropriate; no sensitive telemetry in browser.
Test scope: Trace a request, trigger test alert, verify no secrets/PII, simulate DB/provider failure.
Learning goals: RED metrics, SLI/SLO, tracing, incident response..
Acceptance criteria: Operators can identify failures and receive actionable alerts.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 30 — Logging, metrics, tracing and alerts. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/30-observability.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 31 — Full-stack integration, load and security release tests. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 31 — Full-stack integration, load and security release tests

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 30; all earlier required prerequisites remain in effect. Read docs/features/30-observability.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Run real MySQL integration and E2E customer/vendor/admin/staff workflows, Go race, concurrency/stock, migration tests, k6 load baseline, security review and backup/restore rehearsal. Fix release blockers; define target traffic and latency before tuning. Test mobile, keyboard and accessibility.

**React UI:** Playwright end-to-end and responsive/accessibility checks across roles.

**Testing:** Normal, failure, retry, authorization, load/stress and recovery; record environment and actual numbers.

**Learn:** P95/P99, capacity, isolation, fault injection..

**Done when:** Release candidate passes defined acceptance criteria; outstanding risks explicitly approved or fixed.

**Save feature notes:** `docs/features/31-quality.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 31: Full-stack integration, load and security release tests
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 31 — Full-stack integration, load and security release tests. Priority: Required.
Dependencies: Complete or explicitly disposition Part 30; all earlier required prerequisites remain in effect. Read docs/features/30-observability.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/30-observability.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Run real MySQL integration and E2E customer/vendor/admin/staff workflows, Go race, concurrency/stock, migration tests, k6 load baseline, security review and backup/restore rehearsal. Fix release blockers; define target traffic and latency before tuning. Test mobile, keyboard and accessibility.
React scope: Playwright end-to-end and responsive/accessibility checks across roles.
Test scope: Normal, failure, retry, authorization, load/stress and recovery; record environment and actual numbers.
Learning goals: P95/P99, capacity, isolation, fault injection..
Acceptance criteria: Release candidate passes defined acceptance criteria; outstanding risks explicitly approved or fixed.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 31 — Full-stack integration, load and security release tests. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/31-quality.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 32 — GCP staging and production deployment. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 32 — GCP staging and production deployment

**Priority:** Required for GCP launch.
**Before starting:** Complete or explicitly disposition Part 31; all earlier required prerequisites remain in effect. Read docs/features/31-quality.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Choose Cloud Run for initial monolith unless GKE justified; configure project/IAM, billing alerts, VPC/private connectivity as needed, Cloud SQL, object storage, Secret Manager, Artifact Registry, TLS/domain and environment separation. Use Terraform incrementally; configure backups/PITR and test restore; run migrations as controlled job before rollout, not concurrent app startups. Deploy frontend static hosting or same-origin proxy consistent with auth.

**React UI:** Deploy frontend with correct API origin; verify production-style cookies, redirects and runtime configuration.

**Testing:** Staging smoke, DB connectivity, permissions, HTTPS, backup restore, deployment rollback, budget and alerts.

**Learn:** Cloud IAM, networking, managed DB, infrastructure as code, DR..

**Done when:** Staging proven and production configuration reviewed; no public launch until next gate.

**Save feature notes:** `docs/features/32-gcp.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 32: GCP staging and production deployment
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 32 — GCP staging and production deployment. Priority: Required for GCP launch.
Dependencies: Complete or explicitly disposition Part 31; all earlier required prerequisites remain in effect. Read docs/features/31-quality.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/31-quality.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Choose Cloud Run for initial monolith unless GKE justified; configure project/IAM, billing alerts, VPC/private connectivity as needed, Cloud SQL, object storage, Secret Manager, Artifact Registry, TLS/domain and environment separation. Use Terraform incrementally; configure backups/PITR and test restore; run migrations as controlled job before rollout, not concurrent app startups. Deploy frontend static hosting or same-origin proxy consistent with auth.
React scope: Deploy frontend with correct API origin; verify production-style cookies, redirects and runtime configuration.
Test scope: Staging smoke, DB connectivity, permissions, HTTPS, backup restore, deployment rollback, budget and alerts.
Learning goals: Cloud IAM, networking, managed DB, infrastructure as code, DR..
Acceptance criteria: Staging proven and production configuration reviewed; no public launch until next gate.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 32 — GCP staging and production deployment. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/32-gcp.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 33 — Controlled beta launch and operations. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 33 — Controlled beta launch and operations

**Priority:** Required.
**Before starting:** Complete or explicitly disposition Part 32; all earlier required prerequisites remain in effect. Read docs/features/32-gcp.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Review launch checklist, legal/privacy/tax/payment obligations for selected model, support and incident procedures, retention, backup restore, SLOs, cost limits and rollback. Pilot with a few shops; monitor orders, support and security; document release version and ownership. No claim of compliance without review.

**React UI:** Verify all four role experiences and customer support on real target devices; fix launch blockers.

**Testing:** Acceptance smoke, recovery drill, pilot feedback, alert routing and rollback exercise.

**Learn:** RPO/RTO, controlled rollout, incident management..

**Done when:** Explicit go/no-go decision with evidence; if critical risks remain, stay in staging.

**Save feature notes:** `docs/features/33-launch.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 33: Controlled beta launch and operations
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 33 — Controlled beta launch and operations. Priority: Required.
Dependencies: Complete or explicitly disposition Part 32; all earlier required prerequisites remain in effect. Read docs/features/32-gcp.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/32-gcp.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Review launch checklist, legal/privacy/tax/payment obligations for selected model, support and incident procedures, retention, backup restore, SLOs, cost limits and rollback. Pilot with a few shops; monitor orders, support and security; document release version and ownership. No claim of compliance without review.
React scope: Verify all four role experiences and customer support on real target devices; fix launch blockers.
Test scope: Acceptance smoke, recovery drill, pilot feedback, alert routing and rollback exercise.
Learning goals: RPO/RTO, controlled rollout, incident management..
Acceptance criteria: Explicit go/no-go decision with evidence; if critical risks remain, stay in staging.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 33 — Controlled beta launch and operations. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/33-launch.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 34 — Redis caching and distributed rate limiting. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 34 — Redis caching and distributed rate limiting

**Priority:** Optional scaling/learning.
**Before starting:** Complete or explicitly disposition Part 33; all earlier required prerequisites remain in effect. Read docs/features/33-launch.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Measure baseline first. Add Redis adapter, cache-aside for public catalog/shop reads, invalidation after commit, TTL jitter, singleflight/negative cache and bounded fallback. Move rate limits to shared atomic limiter when multiple instances; retain MySQL session checks unless strict revocation guarantee proven. Tune indexes/pool using query plans.

**React UI:** No redesign; verify fresh prices and clear 429 messages.

**Testing:** Cache hit/miss, stale writes, Redis outage, stampede, distributed limit, latency comparison and no weakened revocation.

**Learn:** Caching, stampede/penetration/avalanche, distributed atomicity..

**Done when:** Measured improvement or documented decision not to deploy; correctness unchanged.

**Save feature notes:** `docs/features/34-redis.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 34: Redis caching and distributed rate limiting
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 34 — Redis caching and distributed rate limiting. Priority: Optional scaling/learning.
Dependencies: Complete or explicitly disposition Part 33; all earlier required prerequisites remain in effect. Read docs/features/33-launch.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/33-launch.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Measure baseline first. Add Redis adapter, cache-aside for public catalog/shop reads, invalidation after commit, TTL jitter, singleflight/negative cache and bounded fallback. Move rate limits to shared atomic limiter when multiple instances; retain MySQL session checks unless strict revocation guarantee proven. Tune indexes/pool using query plans.
React scope: No redesign; verify fresh prices and clear 429 messages.
Test scope: Cache hit/miss, stale writes, Redis outage, stampede, distributed limit, latency comparison and no weakened revocation.
Learning goals: Caching, stampede/penetration/avalanche, distributed atomicity..
Acceptance criteria: Measured improvement or documented decision not to deploy; correctness unchanged.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 34 — Redis caching and distributed rate limiting. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/34-redis.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 35 — Kafka and reliable event-driven processing. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 35 — Kafka and reliable event-driven processing

**Priority:** Optional scaling/learning.
**Before starting:** Complete or explicitly disposition Part 34; all earlier required prerequisites remain in effect. Read docs/features/34-redis.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Introduce Kafka locally for actual notification/order events; implement transactional outbox relay, versioned event schema and per-order partition key. Consumer dedup/inbox, offsets, retries/DLQ, backoff, lag and replay tooling; migrate existing worker without losing events. Configure managed infrastructure only when justified.

**React UI:** No new UI required; verify notifications and order status remain correct under delays.

**Testing:** Crash between DB/publish, duplicate/out-of-order events, broker outage, consumer rebalance and DLQ recovery.

**Learn:** Pub-sub, partitions, at-least-once, outbox, eventual consistency..

**Done when:** Events recover reliably and consumers produce no duplicate business effects.

**Save feature notes:** `docs/features/35-kafka.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 35: Kafka and reliable event-driven processing
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 35 — Kafka and reliable event-driven processing. Priority: Optional scaling/learning.
Dependencies: Complete or explicitly disposition Part 34; all earlier required prerequisites remain in effect. Read docs/features/34-redis.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/34-redis.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Introduce Kafka locally for actual notification/order events; implement transactional outbox relay, versioned event schema and per-order partition key. Consumer dedup/inbox, offsets, retries/DLQ, backoff, lag and replay tooling; migrate existing worker without losing events. Configure managed infrastructure only when justified.
React scope: No new UI required; verify notifications and order status remain correct under delays.
Test scope: Crash between DB/publish, duplicate/out-of-order events, broker outage, consumer rebalance and DLQ recovery.
Learning goals: Pub-sub, partitions, at-least-once, outbox, eventual consistency..
Acceptance criteria: Events recover reliably and consumers produce no duplicate business effects.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 35 — Kafka and reliable event-driven processing. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/35-kafka.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 36 — Service extraction, gRPC and distributed resilience. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 36 — Service extraction, gRPC and distributed resilience

**Priority:** Optional scaling/learning.
**Before starting:** Complete or explicitly disposition Part 35; all earlier required prerequisites remain in effect. Read docs/features/35-kafka.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Keep monolith as default. If learning or measured need, extract notifications first with service-owned data and contracts; introduce gRPC only for useful synchronous calls, deadlines, retries, circuit breaker, bulkheads, gateway/service discovery as needed. Demonstrate saga for cross-service order/payment/inventory in isolated lab before considering production extraction.

**React UI:** No independent frontend rewrite; preserve API contract and show eventual status/failures safely.

**Testing:** Service outage, deadline, retry/idempotency, saga compensation, contract compatibility and trace propagation.

**Learn:** Bounded contexts, database per service, Saga, CAP, resilience..

**Done when:** Document trade-offs and evidence; deploy extraction only if justified.

**Save feature notes:** `docs/features/36-microservices.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 36: Service extraction, gRPC and distributed resilience
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 36 — Service extraction, gRPC and distributed resilience. Priority: Optional scaling/learning.
Dependencies: Complete or explicitly disposition Part 35; all earlier required prerequisites remain in effect. Read docs/features/35-kafka.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/35-kafka.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Keep monolith as default. If learning or measured need, extract notifications first with service-owned data and contracts; introduce gRPC only for useful synchronous calls, deadlines, retries, circuit breaker, bulkheads, gateway/service discovery as needed. Demonstrate saga for cross-service order/payment/inventory in isolated lab before considering production extraction.
React scope: No independent frontend rewrite; preserve API contract and show eventual status/failures safely.
Test scope: Service outage, deadline, retry/idempotency, saga compensation, contract compatibility and trace propagation.
Learning goals: Bounded contexts, database per service, Saga, CAP, resilience..
Acceptance criteria: Document trade-offs and evidence; deploy extraction only if justified.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 36 — Service extraction, gRPC and distributed resilience. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/36-microservices.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Part 37 — Kubernetes, high availability and advanced scaling. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---

## Part 37 — Kubernetes, high availability and advanced scaling

**Priority:** Optional scaling/learning.
**Before starting:** Complete or explicitly disposition Part 36; all earlier required prerequisites remain in effect. Read docs/features/36-microservices.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.

**Implementation (backend / infrastructure):** Use local cluster then GKE only if justified; deploy versioned images with Services/Ingress, ConfigMaps/secrets, health probes, resources, HPA, disruption budgets, rolling updates and rollback. Evaluate load balancer, managed DB HA/replicas, partitioning/sharding as experiments (not default). Extend IaC and cost controls.

**React UI:** No UI changes unless deployment URLs/auth origin changes; verify browser flow.

**Testing:** Pod failure, readiness, rolling deploy, autoscaling under load, failover/restore and cost review.

**Learn:** Orchestration, HA, load balancing, replication, partitioning, sharding..

**Done when:** Measured scaling/failover evidence and documented operational cost; production migration optional.

**Save feature notes:** `docs/features/37-kubernetes.md`.

### Prompt 1 — Start implementation in a new chat

```text
Conversation title: KiranaConnect — Part 37: Kubernetes, high availability and advanced scaling
I am building KiranaConnect, a hyperlocal grocery marketplace using Go/Gin/PostgreSQL, Docker, REST/OpenAPI and a planned or existing React/TypeScript frontend. We follow one sequential roadmap; do not assume prior chat memory. The repository and current documentation are the source of truth.
Current task: Part 37 — Kubernetes, high availability and advanced scaling. Priority: Optional scaling/learning.
Dependencies: Complete or explicitly disposition Part 36; all earlier required prerequisites remain in effect. Read docs/features/36-microservices.md if it exists; if skipped, read its disposition in PROJECT_STATE.md.
I will provide docs/ROADMAP.md, docs/PROJECT_STATE.md, docs/features/36-microservices.md, and docs/database-schema.md and docs/dependency-map.md as relevant; request earlier feature notes only when needed. Ask for the exact relevant source or Codex inspection only if necessary. Check current status first; do not repeat completed work.
Backend / infrastructure scope: Use local cluster then GKE only if justified; deploy versioned images with Services/Ingress, ConfigMaps/secrets, health probes, resources, HPA, disruption budgets, rolling updates and rollback. Evaluate load balancer, managed DB HA/replicas, partitioning/sharding as experiments (not default). Extend IaC and cost controls.
React scope: No UI changes unless deployment URLs/auth origin changes; verify browser flow.
Test scope: Pod failure, readiness, rolling deploy, autoscaling under load, failover/restore and cost review.
Learning goals: Orchestration, HA, load balancing, replication, partitioning, sharding..
Acceptance criteria: Measured scaling/failover evidence and documented operational cost; production migration optional.
Act as a senior engineer. Explain in simple friendly lines. Give only the first actionable step now, with exact file/command and why. After I confirm, continue one step at a time. Inspect actual code before giving replacements. Preserve security, data and compatibility; use isolated test data, forward migrations, and no secrets. Include API method, URL, request and expected response for tests when applicable. Do not assume success, implement unrelated features, commit, push or deploy without approval. When all acceptance criteria are met, tell me to use Prompt 2.
```

### Prompt 2 — Finish, document and hand off

```text
We have worked on Part 37 — Kubernetes, high availability and advanced scaling. Review the actual code/diffs and test outputs from this conversation. If acceptance criteria are not met, list blockers and guide me to finish; do not mark it complete without evidence.
Generate an editable Markdown completion report named docs/features/37-kubernetes.md. Tell me to save it at that exact repository path. Include status, business goal, changes by file, database/migration changes, API contracts, React changes or not applicable, important design choices, actual test commands/results, known risks, and rollback/operational notes as relevant. Distinguish tested, developer-reported, unverified and skipped items. Do not include secrets.
Generate an updated docs/PROJECT_STATE.md (preserve prior completed parts, record this part, current architecture, pending issues, actual Git/PR status and next action). Ask me for the existing file if unavailable; never replace it with an incomplete state.
If schema, dependencies or API contract changed, specify and update docs/database-schema.md, docs/dependency-map.md and api/swagger.yaml as applicable. Update existing feature notes if their facts changed. If a significant architectural decision was made, inspect existing docs/decisions/ numbering and generate the next available numbered ADR with context, alternatives, decision and trade-offs; tell me its exact path. Otherwise state no ADR needed.
Next action after completion: Ongoing maintenance; select the next improvement using measured needs.. Tell me exactly which documents to provide to the next chat. If this part is optional/conditional and skipped, record the reason and effect on future dependencies.
Provide a safe Git review/staging sequence, proposed commit message, PR title and description. Never invent a merge or commit hash; after I confirm merge, tell me how to update PROJECT_STATE.md. If you cannot write files directly, provide downloadable Markdown or complete copy-paste text and exact paths. Do not require me to return to any old ChatGPT thread.
```

---
