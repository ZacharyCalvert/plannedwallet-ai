# Planned Wallet User Use Cases

## Accounts, Ledgers & Categories
- I as a user need to add an expense or deposit to my checking or savings account so that I may properly track my spending and running balances.
- I as a user need to assign an optional category to expenses (with merchant typeahead and automatic category recall) so that I may reflect aggregate views of my spending behaviors.
- I as a user need to split an unreconciled transaction across multiple amounts or dates so that mixed receipts are accurately reflected without manual balance math.
- I as a user need to track credit card purchases and payments so that I may monitor revolving balances and statement activity.
- I as a user need to set an optional monthly credit card payment alert reminder so that I receive due and overdue banners and can advance the reminder by one month with a single "Paid" click.
- I as a user need to reconcile my checking, savings, and credit card accounts against statements so that verified transactions are locked and discrepancies are caught early.
- I as a user need to bulk-import historical transactions from CSV and export my account and budget ledger data as CSV or a complete ZIP archive so that I always own and control my financial records.

## Budgets (`Budget by Spend` & `Budget by Ledger`)
- I as a user need to create a **Budget by Spend** across selected checking, savings, and credit card accounts with excluded categories so that I can track my rolling `7d`, `30d`, `90d`, or `1year` spending against a daily spend limit (guided by my recurring income minus bills).
- I as a user need to create a **Budget by Ledger** with an explicit start date so that I can maintain an independent daily-allowance ledger starting from that date (`Since Start`) without modifying my underlying accounts.
- I as a user need new negative spending logged on a linked account in a monitored category to automatically record to my matching ledger budget—while offering an inline **Skip ledger** checkbox when I want to exclude a one-off purchase.
- I as a user need to add standalone positive savings credits or negative adjustments directly to a budget ledger (for example, crediting myself `+$40` when an electric bill comes in under estimate) so that my budget savings reflect real-world trade-offs.
- I as a user need excluded categories to be hidden from ledger entry forms, and when I add new category exclusions to an existing ledger budget, I need a confirmation modal showing how many ledger records will be removed and the resulting adjusted spend before deleting them.
- I as a user need **Trend**, **Ledger / Spend Ledger**, and **Expense Pie** tabs on every budget—all synced to the active budget window—so that I can inspect cumulative savings, individual entries, and category breakdown together.

## Recurring Bills, Incomes & Bill Earmarking
- I as a user need to schedule recurring bills and incomes with customizable reminder lead times (`notify_days`) so that upcoming due dates surface ahead of time and can be applied or marked paid in one click.
- I as a user need to **earmark** recurring bills toward my linked account and owner Perspectives so that my **Sent + Earmarks** balance and trend graphs reflect money already accrued for upcoming bills during the current billing cycle.
- I as a premium user need to configure recurring **Transfer Bills** between accounts (including transfers into savings, snapshot, or asset accounts) so that applying a bill atomically records both legs of the transfer.

## Assets, Snapshots, Cash Flows & Perspectives
- I as a user need to track a snapshot account value by date so that I can monitor what an external investment or retirement account is worth over time.
- I as a user need to track an asset count across storage locations, such as digital coins or silver bullion, so that I can monitor physical and digital asset worth over time.
- I as a user need to input an asset unit value by date so that I can coordinate the worth of possessions such as precious metals, collectible cards, digital currencies, or other assets.
- I as a premium user need to record Money In / Money Out cash flows on snapshot and asset accounts so that I can compare **Worth vs. Invested** and **Net Gain / Loss** independent of deposits and withdrawals.
- I as a user need to group multiple accounts into a **Perspective** so that I can view combined net worth trends, expense category breakdowns, average daily spend, and loss-of-income runway projections.

## Daily Updates, Workspace Productivity & Security
- I as a premium user need a **Today's Numbers** daily update modal for snapshot accounts and asset prices missing today's valuation—with drag-and-drop ordering and live **percentage change** (`+X.XX%` / `-X.XX%`) indicators against each item's previous value—so that I can update my portfolio quickly while catching typos or sharp daily moves immediately.
- I as a premium user need to pin key accounts or perspectives to the top bar and customize sidebar ordering so that my most important balances are always visible at a glance.
- I as a premium user need to downgrade my active session to **Basic** mode from Account Settings (with no in-session upgrade path until signing out and re-authenticating) so that I can hide or verify basic-tier behavior safely.
- I as a user need MFA (TOTP), a 12-word recovery phrase with rotation, in-app password changes with session token revocation, and multi-user role-based sharing (`read`, `edit`, `admin`) so that my financial data remains secure and safely shareable.
