'use client';

const AI_EXPOSURE_RISKS = [
  {
    number: '01',
    title: 'Behavioral Data Mining',
    body: 'Transaction memos, merchant names, timestamps, and recurring schedules form a high-resolution behavioral graph—revealing paycheck timing, merchant loyalty, and major life events long before you search for a product.',
  },
  {
    number: '02',
    title: 'Direct Marketing & Financial Profiling',
    body: 'Once spending patterns enter data brokers or ad ecosystems, they power targeted credit offers, impulse-buy promotions, and financial upsells timed to when your ledger suggests you are most likely to click.',
  },
  {
    number: '03',
    title: 'Algorithmic Surge & Personalized Pricing',
    body: 'When downstream pricing models infer household income, cash cushion, or urgency from aggregated telemetry, "personalized" pricing stops looking like a discount and starts charging more simply because you can absorb it.',
  },
];

const PLATFORM_HIGHLIGHTS = [
  {
    title: 'Unified Perspectives & Runway Forecasting',
    body: 'Combine checking, savings, credit card, loan, snapshot, or asset accounts into unified net-worth views with interactive daily, weekly, monthly, or yearly windows and $0 runway projections.',
  },
  {
    title: 'Spend & Ledger Budgets',
    body: 'Set daily spend targets across accounts and categories with Budget by Spend, or track dedicated Budget by Ledger entries with visual savings trends and category breakdowns.',
  },
  {
    title: 'Recurring Schedules & Due-Date Alerts',
    body: 'Configure weekly, bi-monthly, monthly, or yearly bills and income with advance reminder banners and one-click transaction logging, plus monthly payment alerts on credit cards and loans.',
  },
  {
    title: 'Full Portability, Zero Vendor Lock-In',
    body: 'Export any individual account as CSV or download your entire workspace as a structured ZIP archive anytime. Planned Wallet competes on value—never by trapping your data.',
  },
];

const SECURITY_DEFAULTS = [
  {
    title: 'No Bank Logins or Government IDs',
    body: 'Manual entry and CSV imports by design. Planned Wallet never asks for or stores bank credentials, PINs, account or routing numbers, or Social Security / Taxpayer IDs.',
  },
  {
    title: 'US-Only Isolation & Encryption',
    body: 'Hosted exclusively in United States cloud regions behind web-application firewall protection and private VPC subnets, with TLS/HTTPS in transit and AES-256 encrypted PostgreSQL storage at rest.',
  },
  {
    title: 'Mandatory MFA & Hardened Recovery',
    body: 'Visual CAPTCHA on signup and recovery, salted bcrypt passwords, mandatory RFC 6238 TOTP two-factor authentication on every login, and single-use 12-word Argon2id recovery phrases.',
  },
  {
    title: '15-Minute Sessions, Zero Caching & Purge',
    body: 'Short-lived 900-second JWTs refresh only during active UI focus, paired with strict no-store headers, zero tracking cookies, and user-controlled account deletion purges.',
  },
];

export function IntroHiddenCostSection() {
  return (
    <section className="intro-section" aria-labelledby="intro-hidden-cost-heading">
      <div className="intro-section-header">
        <span className="intro-eyebrow">Why Zero-AI Matters</span>
        <h2 id="intro-hidden-cost-heading">The Hidden Cost of AI-Integrated Financial Tools</h2>
        <p className="intro-section-subtitle">
          Every record in your financial ledger reveals when you get paid, where you shop, how much
          cushion you carry, and how sensitive you are to price increases. Mainstream cloud
          spreadsheets and automated aggregators quietly turn that biography into training data.
        </p>
      </div>

      <div className="intro-risks-grid">
        {AI_EXPOSURE_RISKS.map((risk) => (
          <div key={risk.number} className="card intro-risk-card">
            <span className="intro-risk-number">{risk.number}</span>
            <h3>{risk.title}</h3>
            <p>{risk.body}</p>
          </div>
        ))}
      </div>

      <div className="intro-zero-ai-callout">
        <span className="intro-zero-ai-pill">Zero AI Ingestion</span>
        <p>
          Every balance, trend chart, category breakdown, and runway forecast in Planned Wallet is
          computed strictly in <strong>deterministic, auditable code</strong>—never sent to an LLM
          prompt, generative AI API, ad network, or external machine-learning pipeline.
        </p>
      </div>
    </section>
  );
}

export function IntroCapabilitiesAndSecurity() {
  return (
    <>
      <section className="intro-section" aria-labelledby="intro-capabilities-heading">
        <div className="intro-section-header">
          <span className="intro-eyebrow">Built for Financial Operations</span>
          <h2 id="intro-capabilities-heading">
            Perspectives, Budgets, Schedules &amp; Complete Portability
          </h2>
        </div>
        <div className="intro-pillars-grid">
          {PLATFORM_HIGHLIGHTS.map((item) => (
            <div key={item.title} className="card intro-pillar-card">
              <h3>{item.title}</h3>
              <p>{item.body}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="intro-section" aria-labelledby="intro-security-heading">
        <div className="intro-section-header">
          <span className="intro-eyebrow">Defense in Depth</span>
          <h2 id="intro-security-heading">Security Mechanisms Built In by Default</h2>
          <p className="intro-section-subtitle">
            Privacy without security is an empty promise. Planned Wallet enforces hardened identity,
            transport, and isolation controls from day one.
          </p>
        </div>
        <div className="intro-pillars-grid">
          {SECURITY_DEFAULTS.map((item) => (
            <div key={item.title} className="card intro-pillar-card intro-security-card">
              <h3>{item.title}</h3>
              <p>{item.body}</p>
            </div>
          ))}
        </div>
      </section>
    </>
  );
}
