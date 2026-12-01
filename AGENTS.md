# AGENTS.md - Repository Rules & Instructions

## Core Principles & Coding Standards
- **Back-End Development**: Written in Go (Golang) using the Gin web framework and `pq` / `pgx` driver for PostgreSQL.
- **Front-End Development**: Written in React using Next.js.
- **Database**: PostgreSQL for persistence, accompanied by a full in-memory repository implementation (`MemoryRepository`) for unit testing without external database dependencies.
- **Function & File Constraints**:
  - Maximum function length: **40 lines**.
  - Maximum cyclomatic complexity per function: **6**.
  - Maximum production file length: **500 lines** for backend Go (`internal/**/*.go`) and frontend `lib/**/*.ts`; **650 lines** for React components (`components/**/*.tsx`) (see Section 7 for soft warnings and refactoring triggers).
- **Observability**: User operations and API interactions log using W3C Trace Context (`traceparent` header). All HTTP requests require the `X-Client-ID` header.
- **Integration Tests**: Integration tests in `itests` execute against a backend with a completely fresh (wiped) database every time (`make refresh` or removing `./data` before test runs).
- **No Registered Business / Brand Names**: Avoid adding registered business, financial institution, or trademarked company names in the codebase. This applies to UI placeholders, input labels, descriptions, sample data, mocks, seed fixtures, unit tests, integration tests, OpenAPI contracts, and documentation. Apply preference to generic, descriptive, or fictional names (e.g., "Primary Everyday Checking", "Emergency Reserve Savings", "Day Trading Portfolio", "Brokerage Snapshot", "Supermarket", "Corner Grocery", "Employer Payroll").

---

## 1. Project Stack & Architecture
- **Tech Stack**:
  - Front-End: Next.js / React, Tailwind CSS.
  - Back-End: Golang, Gin router, standard library `crypto` / `bcrypt` for security.
  - Database: PostgreSQL 16 (dockerized).
  - Reverse Proxy: Nginx gateway.
  - Integration Tests: Python, Pytest, Playwright API client.
- **Containerization**: All services deploy within `docker-compose.yml` for local development, end-to-end testing, and CI/CD pipelines.

---

## 2. Folder & File Structure
```
├── backend-api/            # Golang backend microservice
│   ├── internal/
│   │   ├── auth/          # JWT issuing, TOTP (RFC 6238) generation and validation
│   │   ├── captcha/       # Visual CAPTCHA challenge generation and verification
│   │   ├── controller/    # Business logic, access control, validation (MVC controller)
│   │   ├── cors/          # CORS origin and host validation middleware
│   │   ├── database/      # SQL DDL migrations (init.sql) and connection pooling
│   │   ├── handlers/      # Gin HTTP request/response handlers (MVC view/handler)
│   │   ├── models/        # Domain entities, request/response DTOs, enums
│   │   ├── repository/    # Data access: Repository interface, PostgresRepo, MemoryRepo
│   │   └── trace/         # W3C trace context middleware and structured logging
│   ├── schema.yml         # OpenAPI 3.2.0 API contract definition
│   ├── schema.md          # Database schema and API specification documentation
│   ├── Dockerfile         # Multi-stage production container build
│   └── Makefile           # Build, test, and run commands for backend
├── frontend-ui/           # Next.js web application
│   ├── src/               # React components, pages, hooks, state management
│   ├── Dockerfile         # Container build for web UI
│   └── Makefile           # Build, test, and start commands for frontend
├── nginx-gateway/         # Nginx reverse proxy configuration and container
├── itests/                # Integration test suite (Playwright + Pytest)
│   ├── conftest.py        # Shared test fixtures, auth helpers, TOTP generator
│   ├── test_*.py          # Functional test suites (users, checking, assets, cors, trace)
│   └── Makefile           # Virtualenv setup and test runner
├── docker-compose.yml     # Local orchestration for postgres, backend, frontend, gateway
├── Makefile               # Top-level targets: start, stop, clean, refresh, test
└── AGENTS.md              # Repository rules and guidance for AI agents
```

---

## 3. Account Types & Behavior
The backend classifies financial accounts under the `type` column in the `accounts` table:

1. **`checking`**:
   - Transactional account with checking records (`value`, `date_sent`, `date_cleared`, `entity`, `description`).
   - Balances calculated **bottom-up**: The oldest ("first") record matches its own transaction value; the newest record at the top reflects the cumulative balance of all cleared and pending transactions.
2. **`savings`**:
   - Identical transaction and balance calculation behavior to `checking`.
   - Serves as a distinct category/label in the UI and data layer.
3. **`credit card`**:
   - Identical transaction and balance calculation behavior to `checking`/`savings`.
   - Displayed with a red/pink visual indicator in the UI accounts list.
4. **`asset`** (or `assets`):
   - Represents a collection or portfolio of physical or digital assets (e.g. "Precious Metals" holding gold, silver, copper; crypto holding BTC/ETH; collectible items).
   - Contains 1 or more distinct asset holdings tracked in the `account_assets` table with positive quantities (`quantity > 0`).
   - Account worth is dynamically computed as:
     $$\text{Account Total Value} = \sum_{i} \left( \text{quantity}_i \times \text{latest\_value}_i \right)$$
     where `latest_value` is resolved from the most recent valuation in `asset_values` (`value_date DESC, created_at DESC LIMIT 1`).
5. **`snapshot`**:
   - Dedicated account type for point-in-time account valuations over time (e.g. trading accounts, net worth tracking).
   - Valuations are manually assigned per date via `account_snapshots` (`value`, `snapshot_date`).
   - Trends account worth over time (`snapshot_date ASC, created_at ASC`) without holding checking records or asset holdings.
   - Non-snapshot accounts reject snapshot operations with `400 Bad Request` (`INVALID_ACCOUNT_TYPE`).
   - Mutating snapshots requires `admin` or `edit` access; `read` access permits viewing/trending.

---

## 4. Multi-User Access Control (`account_access`)
All account endpoints enforce permissions via the `account_access` table:
- **Owner / Admin (`accounts.admin_id == user_id` or `access_level == "admin"`)**: Full permissions to view, mutate records/assets/snapshots, and grant or revoke access.
- **Editor (`access_level == "edit"`)**: Permitted to view and mutate account records, asset holdings, and snapshots (`POST`, `PUT`, `DELETE`). Denied from altering account access settings (`403 Forbidden`).
- **Reader (`access_level == "read"`)**: Permitted read-only access (`GET` records, assets, snapshots, summaries). Any mutation attempt returns `403 Forbidden`.
- **Unauthorized (no access entry)**: Returns `404 Not Found` (`ACCOUNT_NOT_FOUND`) to prevent enumeration or leaking the existence of private accounts.

---

## 5. Assets & Valuations Architecture
- **`assets` Table**: Stores asset classes / definitions (`id`, `user_id`, `label`, `description`).
  - `user_id` can be `NULL` for globally available/system assets.
  - Unique constraint enforces unique labels per user or globally: `UNIQUE NULLS NOT DISTINCT (user_id, label)` and case-insensitively via `uq_assets_user_lower_label (user_id, LOWER(label))`.
- **`asset_values` Table**: Stores date-keyed unit prices (`id`, `asset_id`, `value`, `value_date`).
  - Enforces one valuation per asset per date: `UNIQUE (asset_id, value_date)`.
- **`asset_stores` Table**: Maps asset classes to unique labeled storage locations / holdings within an asset account (`id`, `account_id`, `asset_id`, `label`, `description`).
  - Unique constraint per account and label: `CONSTRAINT uq_asset_stores_account_label UNIQUE (account_id, label)`.
- **`asset_store_records` Table**: Stores point-in-time quantity records by date for a given asset store (`id`, `asset_store_id`, `quantity`, `record_date`).
  - Quantity must be strictly positive (`CHECK (quantity > 0)`).
  - Uniqueness is enforced per store and date: `CONSTRAINT uq_asset_store_records_store_date UNIQUE (asset_store_id, record_date)`.
- **`account_snapshots` Table**: Stores point-in-time valuations for snapshot accounts (`id`, `account_id`, `value`, `snapshot_date`, `created_at`, `updated_at`).
  - Enforces one valuation per snapshot account per date: `CONSTRAINT uq_account_snapshots_account_date UNIQUE (account_id, snapshot_date)`.
  - Ordered chronologically by `snapshot_date ASC, created_at ASC` to provide time-series trending over time.

---

## 6. Guidelines for AI Agents & Developers
1. **Maintain In-Memory & Postgres Parity**: Every repository method implemented in `*_postgres.go` must also be implemented in its matching `*_memory.go` file with identical semantics and error types (`ErrNotFound`, `ErrConflict`), ensuring unit tests run fast and independently.
2. **Strict Function Size & Complexity Limits**:
   - Every function must remain $\le 40$ lines.
   - Cyclomatic complexity must remain $\le 6$.
   - Split orchestration, validation, and mapping into separate helper functions when needed.
3. **Traceability & Correlation**:
   - Log all significant lifecycle events, errors, and mutations with `trace.LogInfo` / `trace.LogError`.
   - Never remove or bypass `trace.Middleware()` or the required `X-Client-ID` header.
4. **Contract Synchronization**:
   - Whenever adding or updating database tables, endpoints, or payloads, update `backend-api/schema.yml` (OpenAPI) and `backend-api/schema.md` simultaneously.
5. **UI Modification Policy**:
   - Do NOT modify front-end files unless the user explicitly requests UI changes.
6. **Integration Test Hygiene**:
   - Every test run must be reproducible against a clean database. Use `make refresh` (which executes `docker compose down`, `rm -rf ./data`, `mkdir -p data`, `docker compose up -d --build`) to wipe the database volume before verifying integration suites.
7. **No Trademarked or Registered Business Names**:
   - Do not add additional real business or brand names into source code, comments, test assertions, seed scripts, OpenAPI examples, or UI placeholders/memos.
   - Use generic descriptors instead (e.g., "Brokerage Account", "Trading Portfolio", "Retail Bank", "Payroll Deposit", "Coffee Shop", "Supermarket").
8. **Unit Test Coverage Across All Layers**:
   - Every backend change must include corresponding unit tests in each affected Go package:
     - `internal/database/postgres_test.go`: Validate any new tables, columns, indexes, constraints, and seed data added to `init.sql`.
     - `internal/repository/memory_test.go`: Validate `MemoryRepository` CRUD, uniqueness/conflict semantics, cascading/nullification behavior, and multi-user visibility.
     - `internal/controller/*_test.go`: Validate business logic, access control, error codes, and edge cases.
     - `internal/handlers/*_test.go`: Validate HTTP routing, request binding, status codes, query parameter validation, and JSON response shapes.
9. **Maintain Data Export Parity (`Download Data` & `Download All Data`)**:
   - Whenever adding a new account type, account-scoped entity, or user-entered field, update both the per-account CSV export (`Download Data`) and the full-account ZIP archive export (`Download All Data`) in `frontend-ui/lib/exportData.ts` (along with its unit tests in `frontend-ui/lib/exportData.test.ts`) so users can always export all entered account data.
10. **`subscriber: true` Means Premium User**:
    - Treat the JWT `subscriber: true` claim and "premium user" as equivalent across the backend and frontend.
    - Basic users (`subscriber: false`) have core functionality, while premium quality-of-life features (such as the **Today's Numbers** daily updates workflow) are gated behind `subscriber === true` and hidden/disabled when `subscriber` is `false`.
11. **Track Future Mobile Updates in `MOBILE_UPDATES_NEEDED.md`**:
    - Native iOS development is paused on a separate branch pending developer licensing. Whenever you change backend API contracts, validation rules, payloads, or add/change user-facing web UI workflows in `main`, append or update an entry in `MOBILE_UPDATES_NEEDED.md` describing the API changes, breaking changes, and corresponding mobile UI work required once mobile development resumes.

---

## 7. File Length Limits & Proactive Refactoring Triggers

To keep the codebase readable, testable, and aligned with DRY and SOLID principles, enforce the following file-size limits and proactively pause to propose a refactoring discussion whenever a threshold is crossed:

### Maximum Production File Length Limits
*(Excludes `*_test.go`, `*.test.ts`, `init.sql`, and `schema.yml`.)*
- **Backend Go (`backend-api/internal/**/*.go`)**:
  - **Soft Warning**: **400 lines** — Flag in your response when a change pushes a file past 400 lines and note a natural domain split.
  - **Hard Cap**: **500 lines** — Do not grow a production `.go` file past 500 lines without proposing and executing a domain/helper split first.
- **Frontend TypeScript Modules (`frontend-ui/lib/**/*.ts`)**:
  - **Soft Warning**: **350 lines**
  - **Hard Cap**: **500 lines** — Split by domain (e.g., `lib/api/*.ts`) and re-export from a barrel if needed.
- **Frontend React Components (`frontend-ui/components/**/*.tsx`)**:
  - **Soft Warning**: **450 lines** — Flag when a component accumulates multiple forms, tabs, modals, or inline chart rendering.
  - **Hard Cap**: **650 lines** — Decompose into focused child components (e.g., `components/<feature>/*Tab.tsx`, `*Form.tsx`, `*Table.tsx`, `*Chart.tsx`) and extract pure calculations into `frontend-ui/lib/*.ts` with unit tests.
  - *(Legacy files currently between 650–740 lines — e.g., `Dashboard.tsx`, `RecurringSchedulePane.tsx`, `CsvUploadModal.tsx`, `SnapshotAccountDetail.tsx` — must not grow further; any feature work touching them should trigger a quick decomposition first.)*

### DRY & SOLID Refactoring Triggers (Proactively Raise with the User)
Initiate a short refactoring check-in whenever any of the following occurs:
1. **Rule of Three (DRY)**: A non-trivial helper, formatter, validation check, query parser, or UI pattern is about to be duplicated a **3rd time** — extract it into a shared module (`frontend-ui/lib/formatters.ts`, `backend-api/internal/controller/validation.go`, `backend-api/internal/handlers/query_helpers.go`, etc.) with unit tests instead of copying it.
2. **Domain / Sub-Interface Growth (ISP)**: Adding a new backend persistence domain must define a dedicated sub-interface in `internal/repository/repository.go` composed into `Repository`, with matching `<domain>_postgres.go` and `<domain>_memory.go` files.
3. **Component Responsibility Drift (SRP)**: A React component manages **3+ independent forms/modals/tabs** or mixes **pure math/data transforms (>40 lines)** with JSX — move the pure logic into `frontend-ui/lib/` (unit-tested) and split UI sub-views into child components.
4. **Hard-to-Test Dependencies (DIP)**: New time-dependent or external-IO backend logic must accept injectable seams (such as `Controller.nowUTC()` via `SetClock`) rather than calling `time.Now()` directly.


