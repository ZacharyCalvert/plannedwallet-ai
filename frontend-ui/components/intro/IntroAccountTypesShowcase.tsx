'use client';

interface AccountTypePreview {
  slug: string;
  badgeLabel: string;
  sampleName: string;
  sampleValue: string;
  summary: string;
}

const ACCOUNT_TYPE_PREVIEWS: AccountTypePreview[] = [
  {
    slug: 'checking',
    badgeLabel: 'Checking',
    sampleName: 'Everyday Checking',
    sampleValue: '$6,420.50',
    summary: 'Running balances, cleared vs. pending status, statement reconciliation, and bulk CSV imports.',
  },
  {
    slug: 'savings',
    badgeLabel: 'Savings',
    sampleName: 'Emergency Reserve',
    sampleValue: '$18,500.00',
    summary: 'Dedicated cash reserves, sinking funds, and earmarked goals tracked alongside daily cash flow.',
  },
  {
    slug: 'credit-card',
    badgeLabel: 'Credit Card',
    sampleName: 'Everyday Rewards Card',
    sampleValue: '-$1,245.80',
    summary: 'Categorized spending visibility paired with monthly payment due reminders and one-click Paid tracking.',
  },
  {
    slug: 'loan',
    badgeLabel: 'Loan',
    sampleName: 'Family Vehicle Loan',
    sampleValue: '$25,718.00',
    summary: 'Track mortgages, auto, or education loans with principal paydown, observed interest paid, and due alerts.',
  },
  {
    slug: 'snapshot',
    badgeLabel: 'Snapshot',
    sampleName: 'Brokerage Snapshot',
    sampleValue: '$94,300.00',
    summary: 'Point-in-time investment valuations over time with optional cash-flow deposits and net gain/loss.',
  },
  {
    slug: 'asset',
    badgeLabel: 'Asset',
    sampleName: 'Digital Asset Vault',
    sampleValue: '$49,872.00',
    summary: 'Multi-holding portfolios like Bitcoin, Ethereum, or precious metals valued by quantity times latest price.',
  },
];

export function IntroAccountTypesShowcase() {
  return (
    <section className="intro-section" aria-labelledby="intro-account-types-heading">
      <div className="intro-section-header">
        <span className="intro-eyebrow">Six Purpose-Built Account Types</span>
        <h2 id="intro-account-types-heading">One Workspace for Your Entire Financial Picture</h2>
        <p className="intro-section-subtitle">
          Every account type is modeled around how it actually behaves—from daily transactional
          ledgers to loans, investment snapshots, and multi-asset vaults.
        </p>
      </div>

      <div className="intro-account-types-grid">
        {ACCOUNT_TYPE_PREVIEWS.map((item) => (
          <div key={item.slug} className={`intro-type-card account-card-${item.slug}`}>
            <div className="intro-type-card-top">
              <span className="intro-type-name">{item.sampleName}</span>
              <span className={`badge-account-type badge-${item.slug}`}>{item.badgeLabel}</span>
            </div>
            <div className="intro-type-value">{item.sampleValue}</div>
            <p className="intro-type-desc">{item.summary}</p>
          </div>
        ))}
      </div>
    </section>
  );
}
