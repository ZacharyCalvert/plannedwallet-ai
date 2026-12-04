'use client';

import { useMemo } from 'react';
import { formatCurrency } from '../../lib/formatters';
import {
  buildIntroCategoryDemoData,
  buildIntroCryptoDemoData,
  buildIntroLoanDemoData,
} from '../../lib/introDemoData';
import { computeLoanSummary } from '../../lib/loans';
import { AccountCategoryPieChart } from '../AccountCategoryPieChart';
import { AssetTrendGraph } from '../AssetTrendGraph';
import { LoanTrendTab } from '../loan/LoanTrendTab';
import { IntroAccountTypesShowcase } from './IntroAccountTypesShowcase';
import {
  IntroCapabilitiesAndSecurity,
  IntroHiddenCostSection,
} from './IntroPrivacyManifesto';

interface IntroPageProps {
  onGetStarted: () => void;
  onLogin: () => void;
  readOnly?: boolean;
}

export function IntroPage({ onGetStarted, onLogin, readOnly = false }: IntroPageProps) {
  const categoryDemo = useMemo(() => buildIntroCategoryDemoData(), []);
  const loanDemo = useMemo(() => buildIntroLoanDemoData(), []);
  const loanSummary = useMemo(
    () => computeLoanSummary(loanDemo.details, loanDemo.records),
    [loanDemo]
  );
  const cryptoDemo = useMemo(() => buildIntroCryptoDemoData(), []);

  return (
    <main className="intro-page">
      {/* Top Hero */}
      <section className="intro-hero">
        <div className="intro-hero-inner">
          <div className="intro-brand-badge">
            <img
              src="/planned-wallet-icon.svg"
              alt="Planned Wallet"
              width={28}
              height={28}
              className="intro-brand-icon"
            />
            <span>Planned Wallet &middot; Personal Finance Workspace</span>
          </div>
          <h1 className="intro-hero-title">
            Your Financial Ledger Is a Biography of Your Life. Keep It Yours.
          </h1>
          <p className="intro-hero-subtitle">
            Planned Wallet is a zero-AI personal wealth and financial operations platform. Your net
            worth, spending habits, and cash-flow runway belong exclusively to you—no tracking
            cookies, no AI observations, no ad networks, and no dynamic pricing engines.
          </p>
          <div className="intro-cta-row">
            {!readOnly && (
              <button type="button" className="btn-primary intro-cta-btn" onClick={onGetStarted}>
                Get Started
              </button>
            )}
            <button type="button" className="btn-secondary intro-cta-btn intro-login-btn" onClick={onLogin}>
              Login
            </button>
          </div>
          <div className="intro-trust-strip" aria-label="Key product highlights">
            <span>Zero AI Ingestion</span>
            <span>Zero Tracking Cookies</span>
            <span>Zero Bank Logins</span>
            <span>Mandatory MFA + Recovery</span>
            <span>One-Click CSV / ZIP Export</span>
          </div>
        </div>
      </section>

      <div className="intro-content">
        {/* Why Zero-AI Matters */}
        <IntroHiddenCostSection />

        {/* Account Types */}
        <IntroAccountTypesShowcase />

        {/* Live Interactive Widget Showcases */}
        <section className="intro-section" aria-labelledby="intro-widgets-heading">
          <div className="intro-section-header">
            <span className="intro-eyebrow">Live Interactive Previews</span>
            <h2 id="intro-widgets-heading">Explore Real Planned Wallet Widgets</h2>
            <p className="intro-section-subtitle">
              Every preview below runs the actual Planned Wallet components using generated sample
              data—hover charts, toggle series, or click category rows to try them out.
            </p>
          </div>

          <div className="intro-widgets-stack">
            {/* Widget 1: Last 30 Days Category Expense Pie */}
            <article className="card intro-widget-card">
              <div className="intro-widget-header">
                <div>
                  <div className="intro-widget-title-row">
                    <h3>Last 30 Days Spending by Category</h3>
                    <span className="badge-account-type badge-checking">Checking &amp; Cards</span>
                  </div>
                  <p className="text-muted">
                    Instantly break down where your money went over the last 30 days and filter
                    individual categories on the fly.
                  </p>
                </div>
                <span className="intro-demo-pill">Sample Data &middot; Last 30 Days</span>
              </div>
              <AccountCategoryPieChart
                records={categoryDemo.records}
                categories={categoryDemo.categories}
                initialRange="30d"
                hideRangeFilter
                subtitle={`Interactive 30-day category breakdown (${categoryDemo.startDate} to ${categoryDemo.endDate}) — click a row to hide or show it`}
              />
            </article>

            {/* Widget 2: Loan Principal & Payments Graph */}
            <article className="card intro-widget-card">
              <div className="intro-widget-header">
                <div>
                  <div className="intro-widget-title-row">
                    <h3>Loan Paydown &amp; Observed Interest</h3>
                    <span className="badge-account-type badge-loan">Loan</span>
                  </div>
                  <p className="text-muted">
                    Log monthly payments and remaining principal balances to visualize paydown
                    momentum and observed interest paid—without risky vendor APR guesswork.
                  </p>
                </div>
                <span className="intro-demo-pill">Sample Data &middot; 12-Month Loan</span>
              </div>
              <div className="intro-mini-metrics">
                <div className="intro-mini-metric">
                  <span>Original Principal</span>
                  <strong>{formatCurrency(loanSummary.originalPrincipal)}</strong>
                </div>
                <div className="intro-mini-metric">
                  <span>Current Principal</span>
                  <strong>{formatCurrency(loanSummary.currentPrincipal)}</strong>
                </div>
                <div className="intro-mini-metric">
                  <span>Payments Logged</span>
                  <strong>{formatCurrency(loanSummary.totalPaymentsSinceBaseline)}</strong>
                </div>
                <div className="intro-mini-metric">
                  <span>Observed Interest Paid</span>
                  <strong className="loan-interest-value">
                    {formatCurrency(loanSummary.observedInterestPaid)}
                  </strong>
                </div>
              </div>
              <LoanTrendTab details={loanDemo.details} records={loanDemo.records} />
            </article>

            {/* Widget 3: Crypto Asset Account Valuation (Bitcoin & Ethereum) */}
            <article className="card intro-widget-card">
              <div className="intro-widget-header">
                <div>
                  <div className="intro-widget-title-row">
                    <h3>Crypto Asset Valuation: Bitcoin &amp; Ethereum</h3>
                    <span className="badge-account-type badge-asset">Asset</span>
                  </div>
                  <p className="text-muted">
                    Track holdings across storage locations and update unit valuations to graph
                    combined portfolio worth over time.
                  </p>
                </div>
                <span className="intro-demo-pill">Sample Data &middot; BTC &amp; ETH</span>
              </div>
              <div className="intro-crypto-holdings-bar">
                {cryptoDemo.holdings.map((holding) => (
                  <div key={holding.symbol} className="intro-crypto-holding-chip">
                    <div className="intro-crypto-holding-top">
                      <strong>
                        {holding.name} ({holding.symbol})
                      </strong>
                      <span className="intro-crypto-storage">{holding.storageLabel}</span>
                    </div>
                    <div className="intro-crypto-holding-meta">
                      <span>
                        {holding.quantity} {holding.symbol} &times;{' '}
                        {formatCurrency(holding.unitPrice)}
                      </span>
                      <strong>{formatCurrency(holding.totalValue)}</strong>
                    </div>
                  </div>
                ))}
                <div className="intro-crypto-holding-chip intro-crypto-total-chip">
                  <div className="intro-crypto-holding-top">
                    <strong>Combined Portfolio Value</strong>
                    <span className="badge-account-type badge-asset">Live Formula</span>
                  </div>
                  <div className="intro-crypto-holding-meta">
                    <span>Sum of quantity &times; latest price</span>
                    <strong>{formatCurrency(cryptoDemo.totalValue)}</strong>
                  </div>
                </div>
              </div>
              <AssetTrendGraph points={cryptoDemo.points} />
            </article>
          </div>
        </section>

        {/* Capabilities & Defense-in-Depth Security */}
        <IntroCapabilitiesAndSecurity />

        {/* Bottom CTA */}
        <section className="intro-bottom-cta" aria-labelledby="intro-bottom-cta-heading">
          <h2 id="intro-bottom-cta-heading">
            Your Financial Overview Doesn&apos;t Need to Train Someone Else&apos;s Model.
          </h2>
          <p>
            Get deterministic clarity, hardened security defaults, and complete ownership of your
            financial records—with zero AI ingestion and zero vendor lock-in.
          </p>
          <div className="intro-cta-row">
            {!readOnly && (
              <button type="button" className="btn-primary intro-cta-btn" onClick={onGetStarted}>
                Get Started
              </button>
            )}
            <button type="button" className="btn-secondary intro-cta-btn intro-login-btn" onClick={onLogin}>
              Login
            </button>
          </div>
          <p className="intro-bookmark-note">
            Returning users automatically skip this page on this browser (using local browser
            storage, zero cookies) or can bookmark <code>/?view=login</code> on any device.
          </p>
        </section>
      </div>
    </main>
  );
}
