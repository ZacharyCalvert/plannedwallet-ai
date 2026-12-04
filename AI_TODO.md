# Planned Wallet — AI-Proposed Pre-Launch & Feature Roadmap (`AI_TODO.md`)

Brainstormed enhancements and pre-release readiness items to consider ahead of general U.S. public release, complementing [TODO.md](TODO.md).

---

## 1. Loan & Debt Management
- [ ] **Loan Account Type (`loan`)**: Support auto loans, home mortgages, student loans, and personal loans with original principal, current balance, APR, term/maturity date, minimum monthly payment, optional escrow/fees, and payment due day.
- [ ] **Principal vs. Interest Payment Tracking**: Split each recorded loan payment into principal reduction, interest paid, and optional escrow/fees, tracking total interest paid to date and remaining interest.
- [ ] **Amortization Schedule & Extra-Principal Simulator**: Render full payoff schedule and interactive "what-if" modeling (e.g., adding extra monthly principal or a one-time lump sum to see interest saved and months shaved off payoff).
- [ ] **Asset / Property Equity Pairing**: Allow pairing a `loan` liability with a `snapshot` or `asset` account (e.g., Home Valuation minus Mortgage Balance = Home Equity) so Perspectives surface **Gross Assets**, **Total Liabilities**, and **Net Worth**.
- [ ] **Debt Payoff Planner (Avalanche vs. Snowball)**: Compare paying highest-APR debt first vs. smallest-balance first across all credit cards and loans, projecting a unified debt-free date.

---

## 2. High-Value U.S. Personal Finance Features
- [ ] **Cash-Flow Forecast Calendar (30–60 Days)**: Project checking account balances day-by-day using scheduled recurring bills, paydays, and one-time planned expenses to highlight potential mid-month cash dips ahead of time.
- [ ] **Monthly Income vs. Expense & Savings Rate View**: Provide a 12-month bar chart and summary table showing Monthly Income, Expenses, Net Cash Flow, and Savings Rate (`%`).
- [ ] **One-Off Account-to-Account Transfers**: Add a single **Transfer** workflow between any two accounts (checking, savings, credit card, snapshot, asset) that atomically posts `-X` on Source and `+X` on Destination without manual double entry.
- [ ] **Savings Goals / Sinking Funds**: Track lump-sum target goals without a fixed bill cadence (e.g., Emergency Fund, Car Replacement, Vacation, Down Payment) with target dates, progress bars, and required monthly savings calculations.
- [ ] **Credit Card Credit Limits & Utilization `%`**: Add an optional credit limit field on `credit card` accounts to compute per-card and aggregate utilization percentages with visual thresholds (e.g., 10% / 30%).
- [ ] **Transaction Tags & Tax-Year Summary Export**: Support lightweight multi-tags (e.g., `#tax-deductible`, `#hsa-eligible`, `#reimbursable`, `#business`) alongside single categories, plus a Jan 1 – Dec 31 filtered CSV/summary export for tax preparation.
- [ ] **Investment Tax-Bucket Classification**: Add an optional tax-treatment label on `snapshot` and `asset` accounts (*Taxable*, *Traditional Pre-Tax*, *Roth Tax-Free*, *HSA*) so Perspectives can display liquid vs. retirement vs. tax-advantaged breakdowns.
- [ ] **Monthly Category Budgets (Envelope Caps)**: Optional companion to daily discretionary budgets allowing fixed monthly spend caps per category with progress bars and optional rollover.
- [ ] **One-Time Planned Future Expenses**: Support scheduling irregular one-off future expenses (e.g., vehicle registration, annual insurance, estimated quarterly taxes, travel) that feed into cash-flow forecasts and runway projections.

---

## 3. Onboarding, Usability & Retention
- [ ] **First-Time Onboarding Wizard & Empty-State Guidance**: Lightweight guided setup checklist for new users (create first account, add a recurring bill/income, set up a perspective or budget).
- [ ] **Contextual Help Tooltips (`?` Popovers)**: Concise inline/hover explanations for core concepts (*Perspectives*, *Bill Earmarks*, *Budget by Spend vs. Budget by Ledger*, *Snapshot Cash Flows*, *Reconciliation*).
- [ ] **Saved CSV Import Column Presets & Archive Restore**: Remember per-account CSV column mappings for frictionless monthly statement uploads, and support restoring from exported ZIP/JSON archives.
- [ ] **PWA / Mobile Quick-Add Mode**: Add a Progressive Web App manifest and a streamlined mobile Quick-Add Expense screen (with inline `Skip ledger` support) for fast on-the-go entry while native mobile is paused.
- [ ] **Dark Mode**: Full dark-theme token palette across dashboard, tables, charts, and modals.

---

## 4. U.S. General Release & Business Readiness
- [ ] **Subscription Billing & Tier Enforcement**: Integrate hosted checkout and webhooks to manage `subscriptions`, provide a self-service billing/cancellation portal, handle subscription lapses gracefully without data loss, and enforce free-tier limits cleanly.
- [ ] **Opt-In Transactional Email & Security Alerts**: Send opt-in email notifications for sensitive security events (password change, recovery phrase rotation, account recovery) and optional bill / credit-card due reminders.
- [ ] **Public Landing Page, Pricing & Trust Signals**: Present Planned Wallet's privacy-first value proposition before sign-in (no bank logins required, zero ad tracking, MFA + 12-word recovery, full CSV/ZIP export anytime) alongside public links to Terms of Use, Privacy Policy, pricing, and support.
- [ ] **Accessibility & Feedback Polish**: Ensure modal keyboard focus trapping, consistent ARIA labels, and an in-app **"Feedback / Report Issue"** link tied to the support inbox.
