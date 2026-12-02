package controller

import (
	"math"
	"sort"
	"time"

	"github.com/plannedwallet/internal/models"
)

const transferMatchWindowDays = 5

func roundCents(val float64) float64 {
	return math.Round(val*100) / 100
}

func recurringDailyAmount(rt *models.RecurringTransaction) float64 {
	interval := rt.Interval
	if interval < 1 {
		interval = 1
	}
	absAmt := math.Abs(rt.Amount)
	switch rt.Frequency {
	case models.RecurringFrequencyWeekly:
		return absAmt / float64(7*interval)
	case models.RecurringFrequencyBiMonthly:
		return (absAmt * 24.0) / 365.0
	case models.RecurringFrequencyMonthly:
		return (absAmt * 12.0) / (365.0 * float64(interval))
	case models.RecurringFrequencyYearly:
		return absAmt / (365.0 * float64(interval))
	default:
		return 0
	}
}

func computeBudgetRates(txs []*models.RecurringTransaction) (float64, float64) {
	var dailyIncome, dailyBills float64
	for _, rt := range txs {
		if rt.Amount > 0 {
			dailyIncome += recurringDailyAmount(rt)
		} else if rt.Amount < 0 {
			dailyBills += recurringDailyAmount(rt)
		}
	}
	return roundCents(dailyIncome), roundCents(dailyBills)
}

type transferCandidate struct {
	id        string
	accountID string
	cents     int64
	dateDays  int
}

func parseDateDays(isoDate string) (int, bool) {
	t, err := time.Parse("2006-01-02", isoDate)
	if err != nil {
		return 0, false
	}
	return int(t.Unix() / 86400), true
}

func buildTransferBuckets(records []*models.CheckingRecord) ([]transferCandidate, map[int64][]transferCandidate) {
	var debits []transferCandidate
	creditsByCents := make(map[int64][]transferCandidate)
	for _, r := range records {
		if r.ExcludeFromBudget {
			continue
		}
		days, ok := parseDateDays(r.DateSent)
		if !ok {
			continue
		}
		cents := int64(math.Round(math.Abs(r.Value) * 100))
		if cents == 0 {
			continue
		}
		cand := transferCandidate{id: r.ID, accountID: r.AccountID, cents: cents, dateDays: days}
		if r.Value < 0 {
			debits = append(debits, cand)
		} else {
			creditsByCents[cents] = append(creditsByCents[cents], cand)
		}
	}
	return debits, creditsByCents
}

func findClosestTransferMatch(d transferCandidate, credits []transferCandidate, used map[string]bool) int {
	bestIdx := -1
	bestDiff := transferMatchWindowDays + 1
	for i, c := range credits {
		if used[c.id] || c.accountID == d.accountID {
			continue
		}
		diff := d.dateDays - c.dateDays
		if diff < 0 {
			diff = -diff
		}
		if diff <= transferMatchWindowDays && diff < bestDiff {
			bestDiff = diff
			bestIdx = i
		}
	}
	return bestIdx
}

// detectInternalTransferIDs pairs -X debits and +X credits across distinct budgeted accounts within ±5 days.
func detectInternalTransferIDs(records []*models.CheckingRecord) map[string]bool {
	debits, creditsByCents := buildTransferBuckets(records)
	sort.Slice(debits, func(i, j int) bool {
		if debits[i].dateDays == debits[j].dateDays {
			return debits[i].id < debits[j].id
		}
		return debits[i].dateDays < debits[j].dateDays
	})
	matched := make(map[string]bool)
	for _, d := range debits {
		credits := creditsByCents[d.cents]
		idx := findClosestTransferMatch(d, credits, matched)
		if idx >= 0 {
			matched[d.id] = true
			matched[credits[idx].id] = true
		}
	}
	return matched
}

// computeRecordBudgetSpend returns net discretionary spend for a record:
// positive = spend against budget, negative = refund/credit or symmetric bill underage.
func computeRecordBudgetSpend(
	rec *models.CheckingRecord,
	linkedBills map[string]*models.RecurringTransaction,
	linkedIncomeIDs map[string]bool,
	transferIDs map[string]bool,
) float64 {
	if rec.ExcludeFromBudget || transferIDs[rec.ID] {
		return 0
	}
	if rec.RecurringTransactionID != nil {
		rtID := *rec.RecurringTransactionID
		if linkedIncomeIDs[rtID] {
			return 0
		}
		if bill, ok := linkedBills[rtID]; ok {
			// Symmetric variance: bill.Amount (-150) - rec.Value (-180) = +30 spend; (-150) - (-110) = -40 credit.
			return bill.Amount - rec.Value
		}
	}
	return -rec.Value
}

func resolveHistoryEntryForDate(date string, history []*models.BudgetHistoryEntry) *models.BudgetHistoryEntry {
	var matched *models.BudgetHistoryEntry
	for _, h := range history {
		if date < h.StartDate {
			continue
		}
		if h.EndDate == nil || date <= *h.EndDate {
			matched = h
		}
	}
	if matched == nil && len(history) > 0 {
		return history[0]
	}
	return matched
}

type budgetSummaryTotals struct {
	TotalDays            int
	DaysUnderDaily       int
	DaysFailedDaily      int
	DaysUnderCumulative  int
	DaysFailedCumulative int
	TotalVariance        float64
	TotalNetSavings      float64
}

func buildDailyPoint(date string, spend float64, entry *models.BudgetHistoryEntry, cumVar, cumSav float64) (models.BudgetDailyPoint, float64, float64) {
	var limit, inc, bills float64
	if entry != nil {
		limit = entry.DailySpendLimit
		inc = entry.DailyIncome
		bills = entry.DailyBills
	}
	dayVar := roundCents(limit - spend)
	nextCumVar := roundCents(cumVar + dayVar)
	nextCumSav := roundCents(cumSav + (inc - bills - spend))
	pt := models.BudgetDailyPoint{
		Date:                  date,
		DailyLimit:            roundCents(limit),
		DailyIncome:           roundCents(inc),
		DailyBills:            roundCents(bills),
		Spend:                 roundCents(spend),
		DayVariance:           dayVar,
		CumulativeVariance:    nextCumVar,
		CumulativeNetSavings:  nextCumSav,
		UnderBudgetDaily:      spend <= limit+0.0001,
		UnderBudgetCumulative: nextCumVar >= -0.0001,
	}
	return pt, nextCumVar, nextCumSav
}

func buildBudgetDailySeries(
	startDate, endDate string,
	history []*models.BudgetHistoryEntry,
	dailySpend map[string]float64,
) ([]models.BudgetDailyPoint, budgetSummaryTotals) {
	startT, err1 := time.Parse("2006-01-02", startDate)
	endT, err2 := time.Parse("2006-01-02", endDate)
	if err1 != nil || err2 != nil || endT.Before(startT) {
		return []models.BudgetDailyPoint{}, budgetSummaryTotals{}
	}
	var points []models.BudgetDailyPoint
	var totals budgetSummaryTotals
	var cumVar, cumSav float64
	for cur := startT; !cur.After(endT); cur = cur.AddDate(0, 0, 1) {
		dayStr := cur.Format("2006-01-02")
		entry := resolveHistoryEntryForDate(dayStr, history)
		pt, nextVar, nextSav := buildDailyPoint(dayStr, dailySpend[dayStr], entry, cumVar, cumSav)
		cumVar, cumSav = nextVar, nextSav
		points = append(points, pt)
		accumulateTotals(&totals, pt)
	}
	totals.TotalVariance = cumVar
	totals.TotalNetSavings = cumSav
	return points, totals
}

func accumulateTotals(t *budgetSummaryTotals, pt models.BudgetDailyPoint) {
	t.TotalDays++
	if pt.UnderBudgetDaily {
		t.DaysUnderDaily++
	} else {
		t.DaysFailedDaily++
	}
	if pt.UnderBudgetCumulative {
		t.DaysUnderCumulative++
	} else {
		t.DaysFailedCumulative++
	}
}
