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
