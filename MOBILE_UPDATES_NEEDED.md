# Mobile Updates Needed

This file tracks API contract updates, validation changes, and web UI workflows added to `main` while native mobile development is paused on its separate branch. Whenever modifying backend endpoints/models or web UI behavior, update this checklist per [AGENTS.md](AGENTS.md).

---

## Pending Parity & Integration Updates

### 1. Recurring Transactions Custom Reminder Lead Time (`notify_days`)
- **Backend / API Changes (`POST /api/v1/recurring-transactions`, `PUT /api/v1/recurring-transactions/{recurringId}`, `GET /api/v1/recurring-transactions*`)**:
  - Added nullable integer field `notify_days` (`1..90`, or `null`).
  - **Validation Rules**:
    - Rejects `notify_days < 1` (`0` or negative) or `notify_days > 90` with `400 Bad Request` (`INVALID_NOTIFY_DAYS`).
    - Rejects any non-null `notify_days` when `reminder == false` with `400 Bad Request` (`INVALID_NOTIFY_DAYS`).
    - When `reminder == true` and `notify_days == null`, frequency defaults apply (`weekly=2`, `bi-monthly=3`, `monthly=7`, `yearly=30` days).
  - **Due Window Alignment**: Backend `due_status` (`upcoming`) and `GET /api/v1/recurring-transactions/reminders` now evaluate against `notify_days` (or the per-frequency default when `null`) instead of a fixed 7-day cutoff.
- **Required Mobile UI Changes**:
  - Add `notifyDays: Int?` (`notify_days`) to Swift `RecurringTransaction` and `RecurringTransactionRequest` DTOs.
  - When `reminder` is enabled on recurring create/edit forms, show a **"Notify [x] days in advance"** numeric input (`1..90`) pre-populated with the schedule frequency default (`2`, `3`, `7`, or `30` days).
  - When `reminder` is toggled off, hide/clear the notify input and send `notify_days: nil`.
  - Ensure client-side reminder filtering (`ReminderBannerRow` / list filters) honors `notify_days` when set and preserves `notify_days` during `"Paid"` updates.

### 2. Checking / Savings / Credit Card Transaction Split Workflow
- **Web UI Feature Added (`AccountDetail` + `SplitTransactionModal`)**:
  - No backend API changes (uses existing `POST /api/v1/accounts/{accountId}/records` and `PUT /api/v1/accounts/{accountId}/records/{recordId}`).
  - When editing an unreconciled `checking`, `savings`, or `credit card` transaction, users can tap **Split** to open a modal with:
    - Editable top split row(s) (`Amount`, `Sent` date, optional `Cleared` date) starting at `0.00` and the original sent date, plus a **Split** button to add additional split rows.
    - A read-only bottom row showing the live remaining balance on the original record.
    - **Save Split** validates non-zero same-sign amounts, creates the new split records preserving merchant (`entity`), `category_id`, and `description`, and updates the original record to the remaining balance.
- **Required Mobile UI Changes**:
  - Add a **Split** action to `RecordEditorSheet` when editing an existing unreconciled transaction and replicate the multi-row split modal UX.

### 3. Merchant / Recipient Typeahead Autocomplete on New Records
- **Web UI Feature Added (`AccountDetail` + `accountCategories.ts`)**:
  - No backend API changes (filters existing account `records`).
  - When adding a new checking, savings, or credit card record, typing 2+ characters in the `Recipient`/`Sender` field opens a non-blocking case-insensitive dropdown with the top 5 closest matching merchants (prefix matches ranked ahead of mid-string matches, then frequency and recency).
  - Selecting a suggestion populates the field and auto-fills the merchant's most recent category while still allowing free-form typing.
- **Required Mobile UI Changes**:
  - Add matching typeahead suggestion chips/dropdown on the payee field in `CheckingDetailView` / `MobileQuickAddSheet` when creating a new record.

### 4. Bill Earmarking (`recurring_transactions.earmark` & `perspective_settings.show_earmarks`)
- **Backend / API Changes**:
  - Added `earmark` boolean (default `false`) to `RecurringTransaction` (`POST/PUT /api/v1/recurring-transactions*`), rejected with `400 Bad Request` (`INVALID_EARMARK`) if `earmark == true` on positive income (`amount > 0`). Responses now also return computed `cycle_start_date` and `earmarked_amount`.
  - Added `show_earmarks` boolean (default `false`) to `PerspectiveSettings` (`GET/PUT /api/v1/perspectives/{perspectiveId}/settings`).
  - When `show_earmarks == true` and the perspective owner is viewing (`owner-only`, stripped for shared viewers), `GET /api/v1/perspectives/{perspectiveId}/view` applies current-cycle linear earmark deductions (`clamped [0%, 100%]`) for bills explicitly linked to that perspective (`perspective_recurring_transactions`).
- **Required Mobile UI Changes**:
  - Add **"Earmark toward balance"** checkbox for bills (`amount < 0` only) in recurring creation/edit views.
  - When `>= 1` earmarked bill links to an account, display **Amount cleared**, **Amount sent**, and **Sent + Earmarks** in `CheckingDetailView` plus a **"Show with Earmarks"** toggle on account trend charts (defaulted on).
  - When a Perspective links `>= 1` earmarked bill, display a **"Show with Earmarks"** quick toggle on `PerspectiveDetailView` updating `show_earmarks`.

### 5. Backend Security Hardening (Session Invalidation, RBAC, Non-Enumeration & Rate Limits)
- **Backend / API Changes**:
  - **Web JWT Refresh Invalidation (`401 TOKEN_REVOKED`)**: Password changes (`POST /api/v1/users/{username}/password`), account recovery (`POST /api/v1/users/{username}/recover`), and account deletion increment/remove `users.token_version`, which is verified on `POST /api/v1/users/{username}/token/refresh` (blocking refresh of prior web JWTs without adding a DB lookup on normal API requests).
  - **Checking/Savings/Credit Card Read-Only Enforcement (`403 FORBIDDEN`)**: Single-record mutations (`POST`, `PUT`, `PATCH`, `DELETE /api/v1/accounts/{accountId}/records*`) now strictly require `edit` or `admin` access.
  - **Non-Enumeration (`404`)**: Unauthorized probes against private accounts, assets, or categories now consistently return `404` instead of `400`/`403`.
  - **Auth Rate Limiting (`429 RATE_LIMIT_EXCEEDED`)**: Login, registration, recovery, CAPTCHA, password change, and recovery-key rotation endpoints enforce per-IP and per-username rate limits with `Retry-After`.
- **Required Mobile UI Changes**:
  - Handle `401 TOKEN_REVOKED` by clearing cached session tokens and prompting re-authentication cleanly.
  - Handle `429 RATE_LIMIT_EXCEEDED` with a user-friendly retry notice on login/recovery/password flows.

### 6. Snapshot & Asset Account Cash Flows (Money In / Money Out & Net Gain/Loss — Premium)
- **Backend / API Changes**:
  - Added `account_snapshot_flows` table (`id`, `account_id`, `amount <> 0`, `flow_date`, `description`, `created_at`, `updated_at`) permitting multiple flows per day on both `snapshot` and `asset` accounts.
  - Added premium-gated (`subscriber == true`, otherwise `403 PREMIUM_REQUIRED`) CRUD endpoints:
    - `POST /api/v1/accounts/{accountId}/flows` (`amount` positive=money in / negative=money out, `flow_date`, optional `description <= 255` chars; requires `edit`/`admin`).
    - `GET /api/v1/accounts/{accountId}/flows` (optional `start_date`, `end_date`; ordered `flow_date ASC, created_at ASC`; requires `read`).
    - `GET /api/v1/accounts/{accountId}/flows/{flowId}` (requires `read`).
    - `PUT /api/v1/accounts/{accountId}/flows/{flowId}` (requires `edit`/`admin`).
    - `DELETE /api/v1/accounts/{accountId}/flows/{flowId}` (requires `edit`/`admin`).
- **Required Mobile UI Changes**:
  - Gate cash-flow API calls and UI behind JWT `subscriber == true`.
  - Add a **Cash Flows** tab on `SnapshotDetailView` with a **Money In / Money Out** toggle, amount, date, optional note, and chronological running net-contributed history.
  - Adapt the snapshot header: show **Latest Valuation** + **Total Snapshots** when no flows exist (or non-subscriber), and switch to **Latest Valuation**, **Net Contributed** (`+In / -Out`), and **Net Gain / Loss** (`(Latest Valuation + Total Out) - Total In` and `Net Gain / Total In %`) once flows exist.
  - Enhance the snapshot trend graph with a **Worth vs. Invested** dual-line overlay and a **Net Gain / Loss** chart mode evaluated at each snapshot date using cumulative flows on or before that snapshot date.
  - Update single-account snapshot export so premium users with recorded cash flows receive a ZIP containing both snapshots and cash-flow CSVs (non-subscribers or zero-flow accounts export snapshot CSV only).

### 7. Recurring Transfer Bills (`recurring_transactions.transfer_account_id`)
- **Backend / API Changes**:
  - Added nullable `transfer_account_id` (UUID) to `RecurringTransaction`, `RecurringTransactionRequest`, and `RecurringTransactionResponse` (`POST/PUT/GET /api/v1/recurring-transactions*`).
  - **Validation Rules**:
    - Allowed on bills (`amount < 0`) only (`400 INVALID_TRANSFER_ACCOUNT` on positive income).
    - Requires a linked source `account_id` and must differ from `account_id` (`400 INVALID_TRANSFER_ACCOUNT`).
    - Setting a new or changed `transfer_account_id` (any destination type: `checking`, `savings`, `credit card`, `snapshot`, or `asset`) requires an active premium subscription (`403 PREMIUM_REQUIRED` for basic users). Preserving an existing unchanged `transfer_account_id` on update/Mark Paid or clearing it to `null` remains permitted for lapsed users.
  - **Atomic Apply (`POST /api/v1/recurring-transactions/{recurringId}/apply`)**:
    - For active premium subscribers, response includes optional `transfer_record` (`CheckingRecordResponse` with `+abs(amount)` on destination `checking`/`savings`/`credit card`) or `transfer_snapshot_flow` (`AccountSnapshotFlowResponse` with `+abs(amount)` money-in flow on destination `snapshot` or `asset` account), created atomically in the same DB transaction as the source deduction and `last_date_applied` update.
    - For basic/lapsed users (`subscriber == false`), applying an existing transfer bill still creates the source account deduction (`record`) and updates `last_date_applied`, while skipping the destination transfer leg.
- **Required Mobile UI Changes**:
  - Add `transferAccountId: String?` (`transfer_account_id`) to Swift `RecurringTransaction` / `RecurringTransactionRequest` DTOs and preserve it on `"Mark Paid"` / bill edits even when lapsed.
  - Show the **"Transfer To (Optional)"** picker and `Source → Destination` badge on Bills only when `subscriber == true`.

### 8. Session Downgrade Token Exchange & Tier Pill Indicator
- **Backend / API Changes (`POST /api/v1/users/{username}/token/refresh`)**:
  - Extended `POST /api/v1/users/{username}/token/refresh` with an optional downgrade parameter (`?downgrade=true` query param or JSON body `{"downgrade": true}`; unknown JSON fields are rejected with `400 BAD_REQUEST`).
  - Issuing a downgraded JWT sets `subscriber: false` for the rest of the session. There is **no in-session upgrade path**: subsequent token refreshes preserve `subscriber: false`, and all premium-gated endpoints (`/users/{username}/settings`, `/accounts/{accountId}/flows*`, recurring transfers) return `403 PREMIUM_REQUIRED` until the user signs out and re-authenticates with password + TOTP.
- **Required Mobile UI Changes**:
  - Display a session tier pill (**Premium** gold / **Basic** green) near the signed-in username indicator.
  - On the Account Settings screen (alongside Change Password), show a **"Hide Premium Features"** action only when JWT `subscriber == true`, with a confirmation alert explaining that downgrading hides premium features for the current session and requires signing out and signing back in to reclaim premium features.
  - On confirmation, call `POST /api/v1/users/{username}/token/refresh` with `{"downgrade": true}`, replace the active session JWT, and immediately hide premium-only UI elements.

### 9. Budgets (Daily Spending Limits, History, Transfer Exclusion & Pinned Budget)
- **Backend / API Changes**:
  - Extended `checking_records` (`POST/PUT/PATCH/GET /api/v1/accounts/{accountId}/records*`) with optional nullable `recurring_transaction_id` (auto-populated on recurring **Apply**) and `exclude_from_budget` boolean (default `false`; auto-set to `true` on recurring transfer source & destination legs).
  - Extended `user_settings.pinned_balances` (`kind`) to accept `"budget"` alongside `"account"` and `"perspective"`.
  - Added user-scoped Budget CRUD, linking, and analytics endpoints (available to both Basic and Premium users):
    - `POST /api/v1/budgets`, `GET /api/v1/budgets`, `GET /api/v1/budgets/{budgetId}`, `PUT /api/v1/budgets/{budgetId}`, `DELETE /api/v1/budgets/{budgetId}`
    - `GET /api/v1/budgets/{budgetId}/view` (accepts optional `?as_of_date=YYYY-MM-DD` for client-local today; returns daily timeline from `start_date` through `as_of_date`, `budget_history`, symmetric bill variance `bill.amount - record.value`, unlinked positive refund credits, `±5` day 1-to-1 internal transfer exclusion across distinct budgeted accounts, and daily vs. cumulative pass/fail day counts)
    - `POST /api/v1/budgets/{budgetId}/accounts`, `DELETE /api/v1/budgets/{budgetId}/accounts/{accountId}` (transactional `checking`, `savings`, `credit card` only)
    - `POST /api/v1/budgets/{budgetId}/recurring-transactions`, `DELETE /api/v1/budgets/{budgetId}/recurring-transactions/{recurringId}` (supports optional `custom_daily_spend` fallback)
  - Auto daily-limit mode (`custom_daily_spend == null`) requires linked `daily_income > daily_bills` (`400 BUDGET_EXCEEDS_INCOME` otherwise); explicit `custom_daily_spend > 0` works even with zero income (e.g., living off savings). Modifying or deleting linked recurring transactions never auto-deletes a budget and automatically records `budget_history` segments.
- **Required Mobile UI Changes**:
  - Add a collapsible **Budgets** section alongside Accounts & Perspectives for both Basic and Premium users, with a **New Budget** creation flow supporting Auto (`Income - Bills`) or Custom daily spend limit.
  - Build `BudgetDetailView` showing cumulative savings/overspend trend line (with `$0` baseline and vertical markers on `budget_history` change dates), toggleable **Per-Day** vs. **Cumulative** Days Under/Failed counters, progressive fresh-start window selector (`30d`, `60d`, `90d`, `1y`, `All`), and budget settings/linking/hard-delete management.
  - Support pinning a budget (`kind: "budget"`) for Premium users, displaying its total savings/overspend (`total_variance`).
  - Conditionally show **Linked Bill/Income** picker and **"Exclude from Budget (Transfer)"** toggle on checking/savings/credit card record editors **only** when the account belongs to at least one budget.
  - Show a confirmation prompt when editing or deleting a recurring bill/income linked to a budget, previewing the new daily limit and asking for a new custom daily limit if bills would meet or exceed income on an auto-mode budget.
