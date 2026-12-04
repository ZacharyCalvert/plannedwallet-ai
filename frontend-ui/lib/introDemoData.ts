import type {
  AccountRecord,
  AccountSnapshotFlow,
  AssetAccountTrendPoint,
  Category,
  LoanDetails,
  LoanRecord,
} from './types.ts';
import { getLocalTodayIso } from './bills.ts';

export interface IntroCryptoHolding {
  symbol: string;
  name: string;
  storageLabel: string;
  quantity: number;
  unitPrice: number;
  totalValue: number;
}

export interface IntroCryptoDemoData {
  holdings: IntroCryptoHolding[];
  totalValue: number;
  points: AssetAccountTrendPoint[];
  flows: AccountSnapshotFlow[];
}

export interface IntroCategoryDemoData {
  categories: Category[];
  records: AccountRecord[];
  startDate: string;
  endDate: string;
}

export interface IntroLoanDemoData {
  details: LoanDetails;
  records: LoanRecord[];
}

function shiftIsoDays(baseIso: string, deltaDays: number): string {
  const [y, m, d] = baseIso.slice(0, 10).split('-').map(Number);
  const dt = new Date(Date.UTC(y, (m || 1) - 1, (d || 1) + deltaDays));
  const yy = dt.getUTCFullYear();
  const mm = String(dt.getUTCMonth() + 1).padStart(2, '0');
  const dd = String(dt.getUTCDate()).padStart(2, '0');
  return `${yy}-${mm}-${dd}`;
}

function roundCents(v: number): number {
  return Math.round(v * 100) / 100;
}

/**
 * Generates sample 30-day spending records across everyday categories using generic merchants.
 */
export function buildIntroCategoryDemoData(todayIso?: string): IntroCategoryDemoData {
  const today = todayIso || getLocalTodayIso();
  const ts = `${today}T12:00:00Z`;
  const categories: Category[] = [
    { id: 'demo-cat-housing', name: 'Housing', is_default: true, created_at: ts, updated_at: ts },
    { id: 'demo-cat-groceries', name: 'Groceries', is_default: true, created_at: ts, updated_at: ts },
    { id: 'demo-cat-dining', name: 'Dining', is_default: true, created_at: ts, updated_at: ts },
    { id: 'demo-cat-utilities', name: 'Utilities', is_default: true, created_at: ts, updated_at: ts },
    { id: 'demo-cat-transport', name: 'Transportation', is_default: true, created_at: ts, updated_at: ts },
    { id: 'demo-cat-health', name: 'Healthcare', is_default: true, created_at: ts, updated_at: ts },
  ];

  const entries: Array<[number, number, string, string, string]> = [
    [27, -1650.0, 'Oakwood Apartments', 'Monthly rent', 'demo-cat-housing'],
    [25, -148.4, 'Corner Grocery', 'Weekly groceries', 'demo-cat-groceries'],
    [23, -64.5, 'City Electric & Water', 'Utility statement', 'demo-cat-utilities'],
    [21, -46.2, 'Neighborhood Cafe', 'Lunch with friends', 'demo-cat-dining'],
    [19, -58.0, 'Corner Fuel Station', 'Commute fuel', 'demo-cat-transport'],
    [17, -162.85, 'Fresh Market', 'Produce and pantry', 'demo-cat-groceries'],
    [14, -112.0, 'Municipal Fiber Net', 'Home internet', 'demo-cat-utilities'],
    [12, -84.5, 'Local Bistro', 'Dinner out', 'demo-cat-dining'],
    [10, -135.0, 'Community Clinic', 'Annual checkup copay', 'demo-cat-health'],
    [8, -174.15, 'Corner Grocery', 'Household groceries', 'demo-cat-groceries'],
    [5, -52.3, 'Metro Transit Pass', 'Monthly transit reload', 'demo-cat-transport'],
    [3, -71.4, 'Downtown Diner', 'Weekend brunch', 'demo-cat-dining'],
    [1, -129.6, 'Fresh Market', 'Weekly staples', 'demo-cat-groceries'],
  ];

  const records: AccountRecord[] = entries.map(([daysAgo, value, entity, description, catId], idx) => {
    const date = shiftIsoDays(today, -daysAgo);
    return {
      id: `demo-rec-${idx + 1}`,
      account_id: 'demo-checking',
      category_id: catId,
      value,
      date_sent: date,
      date_cleared: date,
      entity,
      description,
      created_at: `${date}T12:00:00Z`,
      updated_at: `${date}T12:00:00Z`,
    };
  });

  return {
    categories,
    records,
    startDate: shiftIsoDays(today, -29),
    endDate: today,
  };
}

/**
 * Generates a fictional 12-month auto loan demonstrating principal paydown and observed interest.
 */
export function buildIntroLoanDemoData(todayIso?: string): IntroLoanDemoData {
  const today = todayIso || getLocalTodayIso();
  const startDate = shiftIsoDays(today, -360);
  const originalPrincipal = 32000;

  const monthlySteps: Array<[number, number, number, string]> = [
    [330, 620, 31540, 'Monthly payment'],
    [300, 620, 31076, 'Monthly payment'],
    [270, 620, 30608, 'Monthly payment'],
    [240, 820, 29936, 'Monthly + extra principal'],
    [210, 620, 29460, 'Monthly payment'],
    [180, 620, 28980, 'Monthly payment'],
    [150, 620, 28496, 'Monthly payment'],
    [120, 920, 27710, 'Monthly + bonus principal'],
    [90, 620, 27218, 'Monthly payment'],
    [60, 620, 26722, 'Monthly payment'],
    [30, 620, 26222, 'Monthly payment'],
    [2, 620, 25718, 'Monthly payment'],
  ];

  const records: LoanRecord[] = monthlySteps.map(
    ([daysAgo, paymentAmount, principalRemaining, description], idx) => {
      const date = shiftIsoDays(today, -daysAgo);
      return {
        id: `demo-loan-rec-${idx + 1}`,
        account_id: 'demo-loan',
        payment_date: date,
        payment_amount: paymentAmount,
        principal_remaining: principalRemaining,
        description,
        created_at: `${date}T12:00:00Z`,
        updated_at: `${date}T12:00:00Z`,
      };
    }
  );

  const details: LoanDetails = {
    start_date: startDate,
    original_principal: originalPrincipal,
    last_paid_date: records[records.length - 1].payment_date,
  };

  return { details, records };
}

/**
 * Generates a fictional crypto asset account holding Bitcoin (BTC) and Ethereum (ETH)
 * with dynamic quantity * unit-price valuation history and deposit cash flows.
 */
export function buildIntroCryptoDemoData(todayIso?: string): IntroCryptoDemoData {
  const today = todayIso || getLocalTodayIso();

  // Timeline: [daysAgo, btcQty, btcPrice, ethQty, ethPrice]
  const timeline: Array<[number, number, number, number, number]> = [
    [165, 0.25, 61200, 3.0, 2480],
    [150, 0.25, 64800, 3.0, 2620],
    [135, 0.25, 62900, 3.0, 2510],
    [120, 0.30, 67500, 3.8, 2790],
    [105, 0.30, 71400, 3.8, 2940],
    [90, 0.30, 69200, 3.8, 2810],
    [75, 0.30, 74800, 3.8, 3120],
    [60, 0.35, 78900, 4.8, 3290],
    [45, 0.35, 83400, 4.8, 3460],
    [30, 0.35, 81100, 4.8, 3380],
    [15, 0.35, 87600, 4.8, 3610],
    [0, 0.35, 91200, 4.8, 3740],
  ];

  const points: AssetAccountTrendPoint[] = timeline.map(
    ([daysAgo, btcQty, btcPrice, ethQty, ethPrice]) => ({
      date: shiftIsoDays(today, -daysAgo),
      total_value: roundCents(btcQty * btcPrice + ethQty * ethPrice),
    })
  );

  const flowSpecs: Array<[number, number, string]> = [
    [165, 22740, 'Initial Bitcoin & Ethereum allocation'],
    [120, 5607, 'Additional BTC & ETH purchase'],
    [60, 7235, 'Quarterly digital asset contribution'],
  ];

  const flows: AccountSnapshotFlow[] = flowSpecs.map(([daysAgo, amount, description], idx) => {
    const date = shiftIsoDays(today, -daysAgo);
    return {
      id: `demo-crypto-flow-${idx + 1}`,
      account_id: 'demo-crypto',
      amount,
      flow_date: date,
      description,
      created_at: `${date}T12:00:00Z`,
      updated_at: `${date}T12:00:00Z`,
    };
  });

  const latest = timeline[timeline.length - 1];
  const btcTotal = roundCents(latest[1] * latest[2]);
  const ethTotal = roundCents(latest[3] * latest[4]);

  const holdings: IntroCryptoHolding[] = [
    {
      symbol: 'BTC',
      name: 'Bitcoin',
      storageLabel: 'Hardware Vault',
      quantity: latest[1],
      unitPrice: latest[2],
      totalValue: btcTotal,
    },
    {
      symbol: 'ETH',
      name: 'Ethereum',
      storageLabel: 'Cold Storage',
      quantity: latest[3],
      unitPrice: latest[4],
      totalValue: ethTotal,
    },
  ];

  return {
    holdings,
    totalValue: roundCents(btcTotal + ethTotal),
    points,
    flows,
  };
}
