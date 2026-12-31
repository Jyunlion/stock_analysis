---
name: wf-architecture
description: Define folder structure, module boundaries, data model, migrations and API conventions from established sources and baseline rules, and record them in docs/architecture.md. Use in wf-init, during wf-plan when a task adds a module, table, schema change, API or external service, or when the owner asks for an architecture review.
---

# Architecture

Goal: code that stays easy to find, change and run in parallel by several agents, because every project follows a deliberate, written structure grounded in established practice. The baseline rules below are a floor, not the architecture: each project decides its own structure, data model and conventions in `docs/architecture.md`. It is decided once per project, then extended and corrected by later tasks.

## Steps

1. **Check existing direction.** If `docs/architecture.md` exists, read it, follow it and only extend it (new modules, tables, routes, decisions): research just the new part, then go to step 5. When a decision in it no longer fits, change it on your own (step 5, as a separate refactor item) instead of working around it. Steps 2–4 in full, with the sources and template in `references/new-architecture.md`, are for a project that has no such file yet; if it already has code, first document the structure as it actually is, then note where it departs from the baseline.
2. **Understand the needs.** From `docs/product.md`, the request, code and docs, write down in a few lines: the product's parts (web, API, workers, CLI, desktop, mobile), core domain concepts and how they relate, expected scale (users, data volume, request rate), consistency needs (money, stock, bookings), integrations and external services, deployment target, and data with legal duties (personal data under Taiwan's PDPA 個資法, payments).
3. **Research before deciding.** Consult at least one source from every row of the sources table that applies, plus the current official docs of the chosen frameworks, libraries and database. Open only the section that answers an open question, and note what applies to this project. If you cannot browse, say so, rely on your knowledge and mark those notes 「未查證」.
4. **Define the architecture.** Start from the baseline rules, then adapt and extend them with what steps 2–3 found: the folder tree with each directory's responsibility, modules and allowed dependencies, the data model (entities, relations, owning module, key constraints), database and migration conventions, API conventions, config, errors, logging and test layout. Where the project deliberately departs from a baseline rule, write why.
5. **Decide significant choices explicitly.** For each choice that is costly to reverse (the language of a part, database, module boundaries, sync vs. async processing, auth approach, a new external service), compare at least two options in one line each, pick one, and add it to 決策紀錄. Also record it as a major decision in the briefing.
6. **Write** `docs/architecture.md` (zh-TW, Taiwan usage), using the template for a new file, and put a short summary plus a link in the plan's 「技術設計」 section, naming the modules, tables and routes the task touches.
7. **Build with it.** Follow `docs/architecture.md` while implementing; `wf-review` checks the diff against it. When a task changes the structure, schema or conventions, update the file in the same PR.

## Baseline rules

### Folder structure

- Organize by feature or domain, not by technical layer: top-level folders say what the product does (`orders/`, `billing/`), not the framework (`controllers/`, `models/`).
- Repository root: one folder per part (`frontend/`, `backend/`, further services or workers named after what they do), helper tools in `tools/<name>/`, `docs/`, migrations in one place (e.g. `backend/migrations/`), deploy files where their tools expect them.
- Go (go.dev "Organizing a Go module"): thin `cmd/<app>/main.go` that only wires dependencies; code in domain packages under `internal/`; `pkg/` only for code meant for other modules. Short, lowercase, singular package names without stutter; no `util`, `common`, `helpers` or `misc` packages. `golang-standards/project-layout` is not an official standard; do not copy it wholesale.
- Rust (Cargo layout): logic in `src/lib.rs` and its modules, a thin `src/main.rs`, extra binaries in `src/bin/`, integration tests in `tests/`; a workspace with `crates/<name>` once there are several crates.
- React (Bulletproof React): `src/app/` (routes, providers), `src/features/<feature>/` (that feature's components, API calls, hooks, types), `src/components/ui/` (shadcn/ui), `src/lib/` (shared code). Imports flow shared → features → app; features never import each other's internals. Colocate tests with the code they cover. When a component would need another on/off prop to act as a different thing, compose a separate variant from shared parts instead. Filters, sorting, pages and tabs a user may reload or share live in the URL; server data stays in the query cache, never copied into local state.
- Other languages: the layout their official or most widely used guide recommends (Python: `src/<package>/`, Python Packaging User Guide).
- Keep the tree shallow: add a directory when files that belong together exist, not in advance.
- Generated code (sqlc, API clients) lives in a clearly named directory and is never edited by hand.

### Code architecture

- Modular monolith first: one deployable backend with clear module boundaries; split out a service only for a concrete reason (independent scaling, separate ownership, different release cadence, work that needs another language).
- Dependencies point inward (the Dependency Rule of Clean Architecture): domain logic never imports HTTP, database or framework packages; handlers and storage adapters depend on it. Add only the abstraction you need: in Go, small interfaces defined where they are used.
- Modules are encapsulated: each owns its data and exposes a small API; no module reads another module's tables or internals.
- Parts in different languages meet only at an explicit contract, never through shared tables. Use the simplest link that is fast enough: a CLI with JSON or files for tools and batch steps, an HTTP API with OpenAPI or a queue for services, and an in-process link (WASM, native extension) only when a measured hot path cannot afford the call. Generate types from the contract instead of writing them twice, and test the link itself.
- Request path: transport (parse, validate, map errors) → service (use cases, transactions) → domain rules → storage. Business rules never live in handlers or only in SQL.
- Config from environment variables, validated at startup, failing fast; no secrets in code or the repository (Twelve-Factor).
- Constructor injection, wired in `main`; no global mutable state, no hidden side effects at import time.
- Errors carry context as they bubble up and become user-facing messages only at the edge; internals never leak to clients.
- Structured logs to stdout with a request ID (`log/slog` in Go, `tracing` in Rust); never log secrets or personal data.
- Every external call has a timeout; pass cancellation (`context.Context` in Go) through all I/O.

### Database

- Default to PostgreSQL for server apps and SQLite for local or embedded apps unless the needs say otherwise; record the choice.
- Naming: `snake_case`, one table-name convention kept everywhere (plural recommended), `id` primary keys, foreign keys `<entity>_id`, `created_at` and `updated_at`; no reserved words.
- Normalize to third normal form; denormalize only for a measured need, and document it.
- Integrity lives in the database too: NOT NULL by default, foreign keys, UNIQUE and CHECK constraints.
- PostgreSQL types: `timestamptz` for points in time (stored in UTC); `text` unless a length limit is a real rule; `bigint generated always as identity` or UUIDv7 keys, never `serial`; money as integer minor units or `numeric`, never floats or the `money` type.
- Indexes follow real queries: index foreign keys and the columns queries filter and sort by; in composite indexes put equality columns before range columns; check with `EXPLAIN`; no speculative indexes.
- Parameterized queries only; no N+1 queries; every list is paginated (cursor-based for large or changing sets).
- Multi-step writes run in one transaction; operations clients may retry (payments, orders) take an idempotency key.
- Soft delete only when the domain needs restore or audit. Collect only the personal data you need and know how to delete it.

### Migrations

- Every schema change is a versioned migration file applied by a tool (Go: goose, golang-migrate or Atlas; Rust: sqlx or refinery; Python: Alembic; TypeScript: Drizzle or Prisma); never change a shared database by hand. Code generators such as sqlc read the migrations as the schema.
- A merged migration is never edited; fix it with a new one.
- Stay compatible with the version still running: breaking changes go expand → migrate → contract across releases (Parallel Change); never rename or drop a column in use in one step.
- Safe on large PostgreSQL tables: build indexes `CONCURRENTLY`; add NOT NULL through a `NOT VALID` CHECK constraint validated later; add nullable columns or constant defaults; backfill data in batches, separate from schema changes.
- Applying migrations to any non-local database is an always-ask item in `AGENTS.md`.

### API

- Contract first (the plan defines routes and shapes, see `wf-plan`); OpenAPI for public or multi-client APIs.
- Resource-oriented URLs with plural nouns, standard methods and status codes, one JSON field casing everywhere.
- One error format for every endpoint: RFC 9457 Problem Details (`type`, `title`, `status`, `detail`, plus field errors).
- Pagination, filtering and sorting designed into every list from the start; adding pagination later breaks clients.
- Additive changes only within a version; breaking changes need a new version or expand → contract.
- Validate all input at the boundary and check authorization per resource on every request (OWASP ASVS); rate-limit public endpoints.

### Tests

- Unit tests next to the code or where the language's convention puts them (`_test.go`, `#[cfg(test)]`, colocated React tests, `tests/` for pytest); integration tests against a real database (local or containerized), not mocked SQL.

## Rules

- The owner's explicit architecture instructions always win over references and defaults.
- The baseline rules never replace project thinking: a `docs/architecture.md` that only restates the baseline is incomplete.
- Prefer the simplest structure that meets today's needs; add layers, services or abstractions when a real need appears.
- Restructuring existing code is a separate refactor item, done in small steps with tests passing, never mixed into feature work or fixes. Where the code lacks tests, first add ones that pin its current behavior.
- In Involved mode the architecture is approved together with the plan. Otherwise, record it and continue.
- Keep `docs/architecture.md` short and decisive; `wf-docs` rules apply.
- Libraries and CLI-only projects: apply the same steps at a smaller scale (package layout, public API, error types, config).
