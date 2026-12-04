package controller

import (
	"context"
	"math"
	"sort"
	"time"

	"github.com/plannedwallet/internal/models"
)

func (c *Controller) calculateSnapshotCurrentValue(ctx context.Context, accountID string) float64 {
	snaps, err := c.repo.ListAccountSnapshots(ctx, accountID, nil, nil)
	if err == nil && len(snaps) > 0 {
		return snaps[len(snaps)-1].Value
	}
	return 0.0
}

func (c *Controller) calculateCheckingCurrentValue(ctx context.Context, accountID string) float64 {
	recs, err := c.repo.ListCheckingRecords(ctx, accountID, nil, nil, nil)
	if err != nil {
		return 0.0
	}
	var sum float64
	for _, r := range recs {
		sum += r.Value
	}
	return sum
}

func (c *Controller) calculateAssetCurrentValue(ctx context.Context, accountID string) float64 {
	stores, err := c.repo.ListAssetStores(ctx, accountID)
	if err != nil {
		return 0.0
	}
	var sum float64
	for _, s := range stores {
		sum += s.TotalValue
	}
	return sum
}

func (c *Controller) calculateLoanCurrentValue(ctx context.Context, accountID string) float64 {
	recs, err := c.repo.ListLoanRecords(ctx, accountID, nil, nil)
	if err == nil && len(recs) > 0 {
		return -recs[len(recs)-1].PrincipalRemaining
	}
	details, err := c.repo.GetLoanDetails(ctx, accountID)
	if err != nil || details == nil {
		return 0.0
	}
	if details.TrackingStartPrincipal != nil {
		return -*details.TrackingStartPrincipal
	}
	return -details.OriginalPrincipal
}

func (c *Controller) calculateAccountCurrentValue(ctx context.Context, acc *models.Account) float64 {
	switch acc.Type {
	case "snapshot":
		return c.calculateSnapshotCurrentValue(ctx, acc.ID)
	case "checking", "savings", "credit card", "credit_card":
		return c.calculateCheckingCurrentValue(ctx, acc.ID)
	case "asset", "assets":
		return c.calculateAssetCurrentValue(ctx, acc.ID)
	case "loan":
		return c.calculateLoanCurrentValue(ctx, acc.ID)
	default:
		return 0.0
	}
}

func (c *Controller) collectSnapshotDailyValues(ctx context.Context, accountID string) map[string]float64 {
	points := make(map[string]float64)
	snaps, err := c.repo.ListAccountSnapshots(ctx, accountID, nil, nil)
	if err == nil {
		for _, s := range snaps {
			points[s.SnapshotDate] = s.Value
		}
	}
	return points
}

func (c *Controller) collectCheckingDailyValues(ctx context.Context, accountID string) map[string]float64 {
	points := make(map[string]float64)
	recs, err := c.repo.ListCheckingRecords(ctx, accountID, nil, nil, nil)
	if err != nil || len(recs) == 0 {
		return points
	}
	sort.Slice(recs, func(i, j int) bool { return recs[i].DateSent < recs[j].DateSent })
	var running float64
	for _, r := range recs {
		running += r.Value
		points[r.DateSent] = running
	}
	return points
}

func (c *Controller) collectAssetDailyValues(ctx context.Context, accountID string) map[string]float64 {
	points := make(map[string]float64)
	stores, _ := c.repo.ListAssetStores(ctx, accountID)
	var trend []*models.AssetAccountTrendPoint
	var err error
	if len(stores) > 0 {
		trend, err = c.computeStoresAccountTrend(ctx, accountID, stores, nil, nil)
	} else {
		trend, err = c.computeLegacyAccountTrend(ctx, accountID, nil, nil)
	}
	if err != nil {
		return points
	}
	for _, pt := range trend {
		points[pt.Date] = pt.TotalValue
	}
	return points
}

func (c *Controller) collectLoanDailyValues(ctx context.Context, accountID string) map[string]float64 {
	points := make(map[string]float64)
	details, err := c.repo.GetLoanDetails(ctx, accountID)
	if err == nil && details != nil {
		if details.StartDate != "" {
			points[details.StartDate] = -details.OriginalPrincipal
		}
		if details.TrackingStartDate != nil && details.TrackingStartPrincipal != nil {
			points[*details.TrackingStartDate] = -*details.TrackingStartPrincipal
		}
	}
	recs, err := c.repo.ListLoanRecords(ctx, accountID, nil, nil)
	if err == nil {
		for _, r := range recs {
			points[r.PaymentDate] = -r.PrincipalRemaining
		}
	}
	return points
}

func (c *Controller) collectAccountDailyValues(ctx context.Context, acc *models.Account) map[string]float64 {
	switch acc.Type {
	case "snapshot":
		return c.collectSnapshotDailyValues(ctx, acc.ID)
	case "checking", "savings", "credit card", "credit_card":
		return c.collectCheckingDailyValues(ctx, acc.ID)
	case "asset", "assets":
		return c.collectAssetDailyValues(ctx, acc.ID)
	case "loan":
		return c.collectLoanDailyValues(ctx, acc.ID)
	default:
		return make(map[string]float64)
	}
}

func collectDistinctDates(maps []map[string]float64) []string {
	dateSet := make(map[string]struct{})
	for _, m := range maps {
		for d := range m {
			dateSet[d] = struct{}{}
		}
	}
	var dates []string
	for d := range dateSet {
		dates = append(dates, d)
	}
	sort.Strings(dates)
	return dates
}

func buildPerspectiveTrend(accIDs []string, accTrends []map[string]float64) []models.PerspectiveTrendPoint {
	dates := collectDistinctDates(accTrends)
	if len(dates) == 0 {
		return nil
	}
	known := make([]float64, len(accIDs))
	var trend []models.PerspectiveTrendPoint
	for _, d := range dates {
		var total float64
		accVals := make(map[string]float64)
		for i, id := range accIDs {
			if v, ok := accTrends[i][d]; ok {
				known[i] = v
			}
			accVals[id] = known[i]
			total += known[i]
		}
		trend = append(trend, models.PerspectiveTrendPoint{
			Date:          d,
			TotalValue:    total,
			AccountValues: accVals,
		})
	}
	return trend
}

func (c *Controller) calculatePerspectiveSpend(ctx context.Context, accIDs []string) float64 {
	var totalExpense float64
	var earliest, latest string
	for _, id := range accIDs {
		recs, err := c.repo.ListCheckingRecords(ctx, id, nil, nil, nil)
		if err != nil {
			continue
		}
		for _, r := range recs {
			if r.Value < 0 {
				totalExpense += math.Abs(r.Value)
				if earliest == "" || r.DateSent < earliest {
					earliest = r.DateSent
				}
				if latest == "" || r.DateSent > latest {
					latest = r.DateSent
				}
			}
		}
	}
	return computeDailySpendFromRange(totalExpense, earliest, latest)
}

func computeDailySpendFromRange(totalExpense float64, earliest, latest string) float64 {
	if totalExpense <= 0 || earliest == "" || latest == "" {
		return 0.0
	}
	t0, err0 := time.Parse("2006-01-02", earliest)
	tn, errN := time.Parse("2006-01-02", latest)
	if err0 != nil || errN != nil {
		return 0.0
	}
	days := tn.Sub(t0).Hours()/24.0 + 1.0
	if days < 1.0 {
		days = 1.0
	}
	return totalExpense / days
}

func calculateRuinedForecast(currentTotal, dailySpend float64) (*string, *int) {
	if dailySpend <= 0 {
		return nil, nil
	}
	if currentTotal <= 0 {
		today := time.Now().UTC().Format("2006-01-02")
		zero := 0
		return &today, &zero
	}
	days := int(currentTotal / dailySpend)
	ruined := time.Now().UTC().AddDate(0, 0, days).Format("2006-01-02")
	return &ruined, &days
}

func (c *Controller) resolvePerspectiveDailySpend(ctx context.Context, s *models.PerspectiveSettings, accIDs []string) float64 {
	if s.CustomDailySpend != nil && *s.CustomDailySpend > 0 {
		return *s.CustomDailySpend
	}
	return c.calculatePerspectiveSpend(ctx, accIDs)
}

func (c *Controller) computePerspectiveAnalytics(ctx context.Context, s *models.PerspectiveSettings, accIDs []string, currentTotal float64) (*float64, *string, *int) {
	var avgSpend *float64
	dailySpend := c.resolvePerspectiveDailySpend(ctx, s, accIDs)
	if s.CalculateAverageDailySpend {
		avgSpend = &dailySpend
	}
	var ruinedDate *string
	var daysUntilRuined *int
	if s.TrackRuinedDate {
		ruinedDate, daysUntilRuined = calculateRuinedForecast(currentTotal, dailySpend)
	}
	return avgSpend, ruinedDate, daysUntilRuined
}

func (c *Controller) applyPerspectiveViewEarmarks(
	ctx context.Context,
	p *models.Perspective,
	userID string,
	settings *models.PerspectiveSettings,
	recIDs []string,
	recurringTxs []*models.RecurringTransactionResponse,
	trend []models.PerspectiveTrendPoint,
	currentTotal float64,
) ([]models.PerspectiveTrendPoint, float64) {
	if p.UserID != userID {
		stripRecurringEarmarkFields(recurringTxs)
		return trend, currentTotal
	}
	if !settings.ShowEarmarks {
		return trend, currentTotal
	}
	rawRecurring := c.loadOwnerRecurringEntities(ctx, p.UserID, recIDs)
	adjTrend, adjTotal, _ := ApplyEarmarksToPerspectiveView(rawRecurring, trend, currentTotal, time.Now().UTC())
	return adjTrend, adjTotal
}

// GetPerspectiveView computes the aggregated financial trend and analytical metrics for a perspective.
func (c *Controller) GetPerspectiveView(ctx context.Context, userID, perspectiveID string) (*models.PerspectiveViewResponse, error) {
	p, lvl, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelRead)
	if err != nil {
		return nil, err
	}
	settings, err := c.GetPerspectiveSettings(ctx, userID, perspectiveID)
	if err != nil {
		return nil, err
	}
	accounts, accIDs, currentTotal := c.loadPerspectiveAccountsSummary(ctx, p, userID)
	recurringTxs, _ := c.ListPerspectiveRecurringTransactions(ctx, userID, perspectiveID)
	recIDs, _ := c.repo.ListPerspectiveRecurringTransactionIDs(ctx, perspectiveID)
	trend := c.computePerspectiveTrend(ctx, settings.ShowFinancialTrend, accounts)
	trend, currentTotal = c.applyPerspectiveViewEarmarks(ctx, p, userID, settings, recIDs, recurringTxs, trend, currentTotal)
	avgSpend, ruinedDate, daysRuined := c.computePerspectiveAnalytics(ctx, settings, accIDs, currentTotal)

	return &models.PerspectiveViewResponse{
		Perspective: &models.PerspectiveResponse{
			ID: p.ID, UserID: p.UserID, Name: p.Name, Description: p.Description,
			AccessLevel: lvl, Settings: settings, AccountIDs: accIDs,
			RecurringTransactionIDs: recIDs, CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt,
		},
		Settings: settings, Accounts: accounts, RecurringTransactions: recurringTxs,
		CurrentTotalValue: currentTotal, Trend: trend,
		AverageDailySpend: avgSpend, RuinedDate: ruinedDate, DaysUntilRuined: daysRuined,
	}, nil
}

func (c *Controller) loadOwnerRecurringEntities(ctx context.Context, ownerID string, recIDs []string) []*models.RecurringTransaction {
	res := make([]*models.RecurringTransaction, 0, len(recIDs))
	for _, recID := range recIDs {
		if rt, err := c.repo.GetRecurringTransactionByID(ctx, ownerID, recID); err == nil {
			res = append(res, rt)
		}
	}
	return res
}

func stripRecurringEarmarkFields(list []*models.RecurringTransactionResponse) {
	for _, rt := range list {
		rt.Earmark = false
		rt.CycleStartDate = nil
		rt.EarmarkedAmount = 0
	}
}

func (c *Controller) loadPerspectiveAccountsSummary(ctx context.Context, p *models.Perspective, viewerID string) ([]*models.AccountResponse, []string, float64) {
	linkedIDs, _ := c.repo.ListPerspectiveAccountIDs(ctx, p.ID)
	var accounts []*models.AccountResponse
	var visibleIDs []string
	var currentTotal float64
	for _, id := range linkedIDs {
		acc, err := c.repo.GetAccountByID(ctx, id)
		if err == nil && c.canViewPerspectiveAccount(ctx, p, viewerID, acc) {
			accounts = append(accounts, toAccountResponse(acc))
			visibleIDs = append(visibleIDs, acc.ID)
			currentTotal += c.calculateAccountCurrentValue(ctx, acc)
		}
	}
	return accounts, visibleIDs, currentTotal
}

func (c *Controller) computePerspectiveTrend(ctx context.Context, showTrend bool, accounts []*models.AccountResponse) []models.PerspectiveTrendPoint {
	if !showTrend || len(accounts) == 0 {
		return nil
	}
	accIDs := make([]string, 0, len(accounts))
	accTrends := make([]map[string]float64, 0, len(accounts))
	for _, accResp := range accounts {
		accIDs = append(accIDs, accResp.ID)
		accTrends = append(accTrends, c.collectAccountDailyValues(ctx, &models.Account{
			ID:   accResp.ID,
			Type: accResp.Type,
		}))
	}
	return buildPerspectiveTrend(accIDs, accTrends)
}
