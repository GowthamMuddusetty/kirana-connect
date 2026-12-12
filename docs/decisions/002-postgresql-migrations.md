# ADR 002 — PostgreSQL and safe forward migrations

Date: 2026-12-12. Status: implemented in feature branch; PR pending.

## Context
MySQL migration history reused numeric versions, lacked checksums and had non-atomic DDL/history writes. The project is in development with disposable data. Future nearby-shop discovery is a learning goal.

## Alternatives
- Retain MySQL and introduce a reconciliation and migration tool strategy: avoids engine conversion but retains engine-specific DDL limitations.
- Adopt PostgreSQL and transfer existing MySQL data: necessary if valuable data exists, but not needed for the approved disposable development transition.
- Adopt PostgreSQL with a fresh baseline: native UUIDs, transactional DDL for current schema and future PostGIS path, but requires query and configuration changes.

## Decision
Choose fresh PostgreSQL 17 baseline, pgx stdlib and database/sql; retain monolith and existing REST contract. Use sequential SHA-256 tracked migrations, one transaction per migration and a dedicated connection advisory lock. Preserve server-side session design from ADR 001, changing storage engine and enforcing composite token/session ownership. PostGIS deferred.

## Trade-offs and safeguards
No in-place MySQL upgrade or data transfer. Never reset valuable databases; preserve backups and design a verified transfer if required. After release, use forward-only migrations. Advisory locks coordinate cooperating runners, not manual DDL. Transaction-incompatible statements need separate strategy. Local testing passed as documented; production TLS, staged environments and auth concurrency remain pending. See [Part 02](../features/02-safe-migrations.md).
