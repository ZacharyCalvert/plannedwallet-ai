package controller

import (
	"math"
	"sort"
	"time"

	"github.com/plannedwallet/internal/models"
)

func roundEarmarkCents(val float64) float64 {
	return math.Round(val*100) / 100
}

func stepBackBiMonthlyFifteenthLast(d time.Time) time.Time {
	year, month, day := d.Year(), d.Month(), d.Day()
	if day > 15 {
		return time.Date(year, month, 15, 0, 0, 0, 0, time.UTC)
	}
	prevMonth := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC).AddDate(0, -1, 0)
	lastDay := daysInMonth(prevMonth.Year(), prevMonth.Month())
	return time.Date(prevMonth.Year(), prevMonth.Month(), lastDay, 0, 0, 0, 0, time.UTC)
}

func stepBackBiMonthly(s *models.RecurringSchedule, d time.Time) time.Time {
	if s != nil && s.Type == models.RecurringScheduleTypeFifteenthLast {
		return stepBackBiMonthlyFifteenthLast(d)
	}
	year, month, day := d.Year(), d.Month(), d.Day()
	if day >= 15 {
		return time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	}
	prevMonth := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC).AddDate(0, -1, 0)
	return time.Date(prevMonth.Year(), prevMonth.Month(), 15, 0, 0, 0, 0, time.UTC)
}

func prevCycleMonthly(s *models.RecurringSchedule, nextDue time.Time, step int) time.Time {
	if s == nil {
		return nextDue.AddDate(0, -step, 0)
	}
	targetStart := time.Date(nextDue.Year(), nextDue.Month(), 1, 0, 0, 0, 0, time.UTC).AddDate(0, -step, 0)
	occ, ok := monthlyOccurrence(targetStart.Year(), targetStart.Month(), s)
	if !ok || !occ.Before(nextDue) {
		return nextDue.AddDate(0, -step, 0)
	}
	return occ
}

func prevCycleYearly(s *models.RecurringSchedule, nextDue time.Time, step int) time.Time {
	if s == nil {
		return nextDue.AddDate(-step, 0, 0)
	}
	occ, ok := yearlyOccurrence(nextDue.Year()-step, s)
	if !ok || !occ.Before(nextDue) {
		return nextDue.AddDate(-step, 0, 0)
	}
	return occ
}

func derivePreviousCycleStart(rt *models.RecurringTransaction, nextDue time.Time) time.Time {
	step := normalizedInterval(rt.Interval)
	switch rt.Frequency {
	case models.RecurringFrequencyWeekly:
		return nextDue.AddDate(0, 0, -7*step)
	case models.RecurringFrequencyBiMonthly:
		cur := nextDue
		for i := 0; i < step; i++ {
			cur = stepBackBiMonthly(rt.Schedule, cur)
		}
		return cur
	case models.RecurringFrequencyMonthly:
		return prevCycleMonthly(rt.Schedule, nextDue, step)
	default:
		return prevCycleYearly(rt.Schedule, nextDue, step)
	}
}

func isEarmarkEligible(rt *models.RecurringTransaction) bool {
	return rt != nil && rt.Earmark && rt.Amount < 0
}

// EarmarkCycleBounds returns the active unpaid cycle [start, due] for an earmarked bill, or (nil, nil) if unscheduled/ineligible.
func EarmarkCycleBounds(rt *models.RecurringTransaction, refToday time.Time) (*time.Time, *time.Time) {
	if !isEarmarkEligible(rt) {
		return nil, nil
	}
	nextDue := computeNextDueDate(rt, dateOnlyUTC(refToday))
	if nextDue == nil {
		return nil, nil
	}
	if lastApplied, ok := parseLastDateApplied(rt.LastDateApplied); ok {
		return &lastApplied, nextDue
	}
	if rt.Schedule == nil {
		return nil, nil
	}
	start := derivePreviousCycleStart(rt, *nextDue)
	return &start, nextDue
}

// ComputeEarmarkAmountOnDate returns the positive dollar reserve accumulated by targetDate (clamped [0%, 100%]).
func ComputeEarmarkAmountOnDate(rt *models.RecurringTransaction, targetDate, refToday time.Time) float64 {
	start, due := EarmarkCycleBounds(rt, refToday)
	if start == nil || due == nil {
		return 0
	}
	d := dateOnlyUTC(targetDate)
	fullAmount := math.Abs(rt.Amount)
	if !d.Before(*due) {
		return roundEarmarkCents(fullAmount)
	}
	if !d.After(*start) {
		return 0
	}
	totalDays := due.Sub(*start).Hours() / 24.0
	if totalDays <= 0 {
		return roundEarmarkCents(fullAmount)
	}
	elapsed := d.Sub(*start).Hours() / 24.0
	ratio := math.Min(1.0, math.Max(0.0, elapsed/totalDays))
	return roundEarmarkCents(ratio * fullAmount)
}

func collectActiveEarmarkBills(recurring []*models.RecurringTransaction, today time.Time) ([]*models.RecurringTransaction, string) {
	var bills []*models.RecurringTransaction
	earliestStart := ""
	for _, rt := range recurring {
		start, _ := EarmarkCycleBounds(rt, today)
		if start == nil {
			continue
		}
		bills = append(bills, rt)
		startISO := start.Format("2006-01-02")
		if earliestStart == "" || startISO < earliestStart {
			earliestStart = startISO
		}
	}
	return bills, earliestStart
}

func addDateRangeToSet(dateSet map[string]struct{}, startISO, endISO string) {
	cur, err := time.Parse("2006-01-02", startISO)
	end, errEnd := time.Parse("2006-01-02", endISO)
	if err != nil || errEnd != nil {
		return
	}
	for !cur.After(end) {
		dateSet[cur.Format("2006-01-02")] = struct{}{}
		cur = cur.AddDate(0, 0, 1)
	}
}

func mergeCycleDailyDates(baseTrend []models.PerspectiveTrendPoint, cycleStartISO, todayISO string) []string {
	dateSet := make(map[string]struct{}, len(baseTrend)+64)
	for _, pt := range baseTrend {
		dateSet[pt.Date] = struct{}{}
	}
	startDate := cycleStartISO
	if len(baseTrend) > 0 && baseTrend[0].Date > startDate {
		startDate = baseTrend[0].Date
	}
	addDateRangeToSet(dateSet, startDate, todayISO)
	dates := make([]string, 0, len(dateSet))
	for d := range dateSet {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	return dates
}

func sumEarmarksForDate(bills []*models.RecurringTransaction, isoDate string, refToday time.Time) float64 {
	d, err := time.Parse("2006-01-02", isoDate)
	if err != nil {
		return 0
	}
	var sum float64
	for _, b := range bills {
		sum += ComputeEarmarkAmountOnDate(b, d, refToday)
	}
	return roundEarmarkCents(sum)
}

// ApplyEarmarksToPerspectiveView adjusts the current cycle of perspective trend and currentTotal for earmarked bills.
func ApplyEarmarksToPerspectiveView(
	recurring []*models.RecurringTransaction,
	baseTrend []models.PerspectiveTrendPoint,
	currentTotal float64,
	refNow time.Time,
) ([]models.PerspectiveTrendPoint, float64, float64) {
	today := dateOnlyUTC(refNow)
	todayISO := today.Format("2006-01-02")
	bills, earliestStart := collectActiveEarmarkBills(recurring, today)
	if len(bills) == 0 {
		return baseTrend, currentTotal, 0
	}
	todayEarmark := sumEarmarksForDate(bills, todayISO, today)
	adjustedTotal := roundEarmarkCents(currentTotal - todayEarmark)
	if len(baseTrend) == 0 {
		return baseTrend, adjustedTotal, todayEarmark
	}
	allDates := mergeCycleDailyDates(baseTrend, earliestStart, todayISO)
	byDate := make(map[string]models.PerspectiveTrendPoint, len(baseTrend))
	for _, pt := range baseTrend {
		byDate[pt.Date] = pt
	}
	return buildEarmarkedTrendSeries(allDates, byDate, bills, earliestStart, todayISO, today, todayEarmark), adjustedTotal, todayEarmark
}

func buildEarmarkedTrendSeries(
	allDates []string,
	byDate map[string]models.PerspectiveTrendPoint,
	bills []*models.RecurringTransaction,
	earliestStart, todayISO string,
	today time.Time,
	todayEarmark float64,
) []models.PerspectiveTrendPoint {
	res := make([]models.PerspectiveTrendPoint, 0, len(allDates))
	var carry float64
	for _, d := range allDates {
		if pt, ok := byDate[d]; ok {
			carry = pt.TotalValue
		}
		adj := carry
		if d > todayISO {
			adj = roundEarmarkCents(carry - todayEarmark)
		} else if d >= earliestStart {
			adj = roundEarmarkCents(carry - sumEarmarksForDate(bills, d, today))
		}
		res = append(res, models.PerspectiveTrendPoint{Date: d, TotalValue: adj})
	}
	return res
}
