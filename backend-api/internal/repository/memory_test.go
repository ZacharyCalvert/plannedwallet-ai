package repository_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
)

func TestMemoryRepo_AssetUniqueness(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	u1, u2 := "user-1", "user-2"
	a1 := &models.Asset{
		ID: "a-1", UserID: &u1, Label: "btc", Description: "Bitcoin", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAsset(ctx, a1); err != nil {
		t.Fatalf("failed to create a1: %v", err)
	}

	// Duplicate label for same user
	a1Dup := &models.Asset{
		ID: "a-1-dup", UserID: &u1, Label: "BTC", Description: "Dup Bitcoin", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAsset(ctx, a1Dup); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate user label, got: %v", err)
	}

	// Same label for different user is allowed
	a2 := &models.Asset{
		ID: "a-2", UserID: &u2, Label: "btc", Description: "U2 Bitcoin", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAsset(ctx, a2); err != nil {
		t.Fatalf("expected different user with same label to succeed, got: %v", err)
	}
}

func TestMemoryRepo_GlobalAssetUniqueness(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	sys1 := &models.Asset{
		ID: "sys-1", UserID: nil, Label: "gold", Description: "Gold ounce", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAsset(ctx, sys1); err != nil {
		t.Fatalf("failed to create sys1: %v", err)
	}

	sys1Dup := &models.Asset{
		ID: "sys-2", UserID: nil, Label: "GOLD", Description: "Dup gold", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAsset(ctx, sys1Dup); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate global system asset label, got: %v", err)
	}
}

func TestMemoryRepo_AssetValueMultiDayAndUniqueness(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	u := "user-1"
	asset := &models.Asset{
		ID: "a-btc", UserID: &u, Label: "btc", Description: "Bitcoin", CreatedAt: now, UpdatedAt: now,
	}
	_ = repo.CreateAsset(ctx, asset)

	dates := []string{"2026-11-09", "2026-11-10", "2026-11-11"}
	for i, d := range dates {
		av := &models.AssetValue{
			ID: "v-" + d, AssetID: asset.ID, Value: 90000.0 + float64(i*1000), ValueDate: d, CreatedAt: now, UpdatedAt: now,
		}
		if err := repo.CreateAssetValue(ctx, av); err != nil {
			t.Fatalf("failed to create asset value for %s: %v", d, err)
		}
	}

	// Duplicate date for same asset must fail
	dupVal := &models.AssetValue{
		ID: "v-dup", AssetID: asset.ID, Value: 91500.0, ValueDate: "2026-11-10", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAssetValue(ctx, dupVal); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate asset date, got: %v", err)
	}

	values, err := repo.ListAssetValues(ctx, asset.ID, nil, nil)
	if err != nil || len(values) != 3 {
		t.Fatalf("expected 3 values, got %d (%v)", len(values), err)
	}
}

func TestMemoryRepo_AssetCascadeDelete(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	u := "user-1"
	asset := &models.Asset{
		ID: "a-eth", UserID: &u, Label: "eth", Description: "Ethereum", CreatedAt: now, UpdatedAt: now,
	}
	_ = repo.CreateAsset(ctx, asset)

	av := &models.AssetValue{
		ID: "v-eth-1", AssetID: asset.ID, Value: 3000.0, ValueDate: "2026-11-09", CreatedAt: now, UpdatedAt: now,
	}
	_ = repo.CreateAssetValue(ctx, av)

	if err := repo.DeleteAsset(ctx, asset.ID); err != nil {
		t.Fatalf("failed to delete asset: %v", err)
	}

	// Asset values should be gone
	vals, _ := repo.ListAssetValues(ctx, asset.ID, nil, nil)
	if len(vals) != 0 {
		t.Fatalf("expected 0 asset values after cascade delete, got %d", len(vals))
	}
}

func TestMemoryRepo_AccountAssetOperations(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	u := "user-1"
	acc := &models.Account{
		ID: "acc-pm", AdminID: u, Name: "Precious Metals", Type: "asset", Description: "Metals", CreatedAt: now, UpdatedAt: now,
	}
	_ = repo.CreateAccount(ctx, acc)

	asset := &models.Asset{
		ID: "asset-slv", UserID: &u, Label: "slv-oz", Description: "Silver ounce", CreatedAt: now, UpdatedAt: now,
	}
	_ = repo.CreateAsset(ctx, asset)
	_ = repo.CreateAssetValue(ctx, &models.AssetValue{
		ID: "v-slv-1", AssetID: asset.ID, Value: 30.0, ValueDate: "2026-11-09", CreatedAt: now, UpdatedAt: now,
	})
	_ = repo.CreateAssetValue(ctx, &models.AssetValue{
		ID: "v-slv-2", AssetID: asset.ID, Value: 32.50, ValueDate: "2026-11-10", CreatedAt: now, UpdatedAt: now,
	})

	aa := &models.AccountAsset{
		ID: "aa-1", AccountID: acc.ID, AssetID: asset.ID, Quantity: 45.209, AssetDate: "2026-11-10", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.AddAccountAsset(ctx, aa); err != nil {
		t.Fatalf("failed to add account asset: %v", err)
	}

	// Conflict on duplicate asset in same account on same date
	aaDup := &models.AccountAsset{
		ID: "aa-dup", AccountID: acc.ID, AssetID: asset.ID, Quantity: 10.0, AssetDate: "2026-11-10", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.AddAccountAsset(ctx, aaDup); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate asset in account on same date, got %v", err)
	}

	// Different date succeeds
	aaDate2 := &models.AccountAsset{
		ID: "aa-2", AccountID: acc.ID, AssetID: asset.ID, Quantity: 50.0, AssetDate: "2026-11-12", CreatedAt: now.Add(time.Hour), UpdatedAt: now.Add(time.Hour),
	}
	if err := repo.AddAccountAsset(ctx, aaDate2); err != nil {
		t.Fatalf("failed to add account asset on different date: %v", err)
	}

	details, err := repo.ListAccountAssets(ctx, acc.ID)
	if err != nil || len(details) != 2 {
		t.Fatalf("expected 2 details, got %d (%v)", len(details), err)
	}
	// Ordered by AssetDate DESC
	if details[0].AssetDate != "2026-11-12" || details[0].Quantity != 50.0 {
		t.Errorf("unexpected newest detail: %+v", details[0])
	}
	if details[1].AssetDate != "2026-11-10" || details[1].Quantity != 45.209 {
		t.Errorf("unexpected older detail: %+v", details[1])
	}
}

func TestMemoryRepo_AccountSnapshotOperations(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	acc := &models.Account{
		ID: "acc-snap", AdminID: "u1", Name: "Trading Account", Type: "snapshot", Description: "Brokerage", CreatedAt: now, UpdatedAt: now,
	}
	_ = repo.CreateAccount(ctx, acc)

	s1 := &models.AccountSnapshot{
		ID: "snap-1", AccountID: acc.ID, Value: 1200.0, SnapshotDate: "2026-11-11", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAccountSnapshot(ctx, s1); err != nil {
		t.Fatalf("failed to create snapshot: %v", err)
	}

	s2 := &models.AccountSnapshot{
		ID: "snap-2", AccountID: acc.ID, Value: 1210.0, SnapshotDate: "2026-11-12", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAccountSnapshot(ctx, s2); err != nil {
		t.Fatalf("failed to create snapshot 2: %v", err)
	}

	// Duplicate date conflict
	sDup := &models.AccountSnapshot{
		ID: "snap-dup", AccountID: acc.ID, Value: 1215.0, SnapshotDate: "2026-11-12", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAccountSnapshot(ctx, sDup); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected ErrConflict on duplicate snapshot date, got %v", err)
	}

	list, err := repo.ListAccountSnapshots(ctx, acc.ID, nil, nil)
	if err != nil || len(list) != 2 {
		t.Fatalf("expected 2 snapshots, got %d (%v)", len(list), err)
	}
	if list[0].Value != 1200.0 || list[1].Value != 1210.0 {
		t.Errorf("unexpected list ordering or values: %+v", list)
	}

	// Delete
	if err := repo.DeleteAccountSnapshot(ctx, acc.ID, s1.ID); err != nil {
		t.Fatalf("failed to delete snapshot: %v", err)
	}
}

func TestMemoryRepo_AccountSnapshotFlowCRUD(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	acc := &models.Account{ID: "acc-snap-flow", Name: "Trading Portfolio", Type: "snapshot", AdminID: "u-1", CreatedAt: now, UpdatedAt: now}
	_ = repo.CreateAccount(ctx, acc)

	f1 := &models.AccountSnapshotFlow{
		ID: "flow-1", AccountID: acc.ID, Amount: 10000.0, FlowDate: "2026-01-10", Description: "Initial funding", CreatedAt: now, UpdatedAt: now,
	}
	f2 := &models.AccountSnapshotFlow{
		ID: "flow-2", AccountID: acc.ID, Amount: 5000.0, FlowDate: "2026-01-10", Description: "Same-day top up", CreatedAt: now.Add(time.Second), UpdatedAt: now.Add(time.Second),
	}
	f3 := &models.AccountSnapshotFlow{
		ID: "flow-3", AccountID: acc.ID, Amount: -4000.0, FlowDate: "2026-03-15", Description: "Partial withdrawal", CreatedAt: now.Add(2 * time.Second), UpdatedAt: now.Add(2 * time.Second),
	}
	for _, f := range []*models.AccountSnapshotFlow{f1, f2, f3} {
		if err := repo.CreateAccountSnapshotFlow(ctx, f); err != nil {
			t.Fatalf("CreateAccountSnapshotFlow(%s) failed: %v", f.ID, err)
		}
	}

	// Multiple flows on the same date are allowed and ordered by flow_date ASC, created_at ASC
	list, err := repo.ListAccountSnapshotFlows(ctx, acc.ID, nil, nil)
	if err != nil || len(list) != 3 {
		t.Fatalf("expected 3 flows, got %d (%v)", len(list), err)
	}
	if list[0].ID != "flow-1" || list[1].ID != "flow-2" || list[2].ID != "flow-3" {
		t.Fatalf("unexpected flow ordering: %+v", list)
	}

	// Date range filtering
	start := "2026-02-01"
	filtered, err := repo.ListAccountSnapshotFlows(ctx, acc.ID, &start, nil)
	if err != nil || len(filtered) != 1 || filtered[0].ID != "flow-3" {
		t.Fatalf("expected 1 filtered flow, got %+v (%v)", filtered, err)
	}

	// Update
	f3.Amount = -4500.0
	f3.Description = "Updated withdrawal"
	if err := repo.UpdateAccountSnapshotFlow(ctx, f3); err != nil {
		t.Fatalf("UpdateAccountSnapshotFlow failed: %v", err)
	}
	got, err := repo.GetAccountSnapshotFlowByID(ctx, acc.ID, f3.ID)
	if err != nil || got.Amount != -4500.0 || got.Description != "Updated withdrawal" {
		t.Fatalf("unexpected updated flow: %+v (%v)", got, err)
	}

	// Delete single flow
	if err := repo.DeleteAccountSnapshotFlow(ctx, acc.ID, f1.ID); err != nil {
		t.Fatalf("DeleteAccountSnapshotFlow failed: %v", err)
	}
	if _, err := repo.GetAccountSnapshotFlowByID(ctx, acc.ID, f1.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}

	// Cascade delete when account is deleted
	if err := repo.DeleteAccount(ctx, acc.ID, acc.AdminID); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}
	remaining, err := repo.ListAccountSnapshotFlows(ctx, acc.ID, nil, nil)
	if err != nil || len(remaining) != 0 {
		t.Fatalf("expected 0 flows after account delete cascade, got %d (%v)", len(remaining), err)
	}
}

func TestMemoryRepo_CaptchaLifecycleAndExpiration(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()

	// 1. Set and Get (clear=false)
	digits := []byte{1, 2, 3, 4, 5, 6}
	if err := repo.SetCaptcha(ctx, "c-1", digits); err != nil {
		t.Fatalf("SetCaptcha failed: %v", err)
	}
	got, err := repo.GetCaptcha(ctx, "c-1", false)
	if err != nil || len(got) != 6 {
		t.Fatalf("GetCaptcha (clear=false) failed: %v, got %v", err, got)
	}

	// 2. Get (clear=true)
	got2, err := repo.GetCaptcha(ctx, "c-1", true)
	if err != nil || len(got2) != 6 {
		t.Fatalf("GetCaptcha (clear=true) failed: %v, got %v", err, got2)
	}

	// 3. Subsequent Get should return nil (consumed)
	got3, err := repo.GetCaptcha(ctx, "c-1", false)
	if err != nil || got3 != nil {
		t.Fatalf("expected nil for consumed captcha, got %v (%v)", got3, err)
	}

	// 4. DeleteExpiredCaptchas
	_ = repo.SetCaptcha(ctx, "c-2", digits)
	deleted, err := repo.DeleteExpiredCaptchas(ctx, -1*time.Second)
	if err != nil || deleted != 1 {
		t.Fatalf("expected 1 deleted expired captcha, got %d (%v)", deleted, err)
	}
}

func TestMemoryRepo_AssetStoreAndRecords(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	acc := &models.Account{ID: "acc-asset-1", AdminID: "u-1", Name: "Crypto Portfolio", Type: "asset"}
	_ = repo.CreateAccount(ctx, acc)
	btc := &models.Asset{ID: "asset-alpha", Label: "Coin Alpha"}
	_ = repo.CreateAsset(ctx, btc)
	_ = repo.CreateAssetValue(ctx, &models.AssetValue{ID: "v1", AssetID: btc.ID, Value: 50000.0, ValueDate: "2026-01-01"})
	_ = repo.CreateAssetValue(ctx, &models.AssetValue{ID: "v2", AssetID: btc.ID, Value: 60000.0, ValueDate: "2026-06-01"})

	// 1. Create store 'red'
	storeRed := &models.AssetStore{ID: "store-red", AccountID: acc.ID, AssetID: btc.ID, Label: "red", Description: "Red hardware key", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateAssetStore(ctx, storeRed); err != nil {
		t.Fatalf("failed to create store: %v", err)
	}

	// 2. Duplicate label + same asset in same account
	storeDup := &models.AssetStore{ID: "store-dup", AccountID: acc.ID, AssetID: btc.ID, Label: "RED", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateAssetStore(ctx, storeDup); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected conflict on duplicate store label + asset, got: %v", err)
	}

	// 2b. Same label with a DIFFERENT asset class in the same account succeeds
	eth := &models.Asset{ID: "asset-beta", Label: "Coin Beta"}
	_ = repo.CreateAsset(ctx, eth)
	storeRedBeta := &models.AssetStore{ID: "store-red-beta", AccountID: acc.ID, AssetID: eth.ID, Label: "red", Description: "Red hardware key (Beta)", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateAssetStore(ctx, storeRedBeta); err != nil {
		t.Fatalf("expected same store label for different asset class to succeed, got: %v", err)
	}

	// 2c. Same label + same asset in a DIFFERENT account succeeds
	acc2 := &models.Account{ID: "acc-asset-2", AdminID: "u-1", Name: "Backup Portfolio", Type: "asset"}
	_ = repo.CreateAccount(ctx, acc2)
	storeRedAcc2 := &models.AssetStore{ID: "store-red-acc2", AccountID: acc2.ID, AssetID: btc.ID, Label: "red", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateAssetStore(ctx, storeRedAcc2); err != nil {
		t.Fatalf("expected same store label in different account to succeed, got: %v", err)
	}

	// 3. Add records for 'red': Jan 1 (0.2), Feb 1 (0.3), Oct 1 (0.5)
	r1 := &models.AssetStoreRecord{ID: "r1", AssetStoreID: storeRed.ID, Quantity: 0.2, RecordDate: "2026-01-01", CreatedAt: now, UpdatedAt: now}
	r2 := &models.AssetStoreRecord{ID: "r2", AssetStoreID: storeRed.ID, Quantity: 0.3, RecordDate: "2026-02-01", CreatedAt: now, UpdatedAt: now}
	r3 := &models.AssetStoreRecord{ID: "r3", AssetStoreID: storeRed.ID, Quantity: 0.5, RecordDate: "2026-10-01", CreatedAt: now, UpdatedAt: now}
	_ = repo.CreateAssetStoreRecord(ctx, r1)
	_ = repo.CreateAssetStoreRecord(ctx, r2)
	_ = repo.CreateAssetStoreRecord(ctx, r3)

	// Duplicate date record
	rDup := &models.AssetStoreRecord{ID: "rDup", AssetStoreID: storeRed.ID, Quantity: 0.99, RecordDate: "2026-10-01", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateAssetStoreRecord(ctx, rDup); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected conflict on duplicate record date, got: %v", err)
	}

	// 4. Check store detail (latest quantity 0.5, latest value 60000.0 => total 30000.0)
	detail, err := repo.GetAssetStoreByID(ctx, acc.ID, storeRed.ID)
	if err != nil {
		t.Fatalf("failed to get store detail: %v", err)
	}
	if detail.LatestQuantity != 0.5 || detail.LatestValue != 60000.0 || detail.TotalValue != 30000.0 {
		t.Errorf("unexpected detail: %+v", detail)
	}

	// 5. Store trend
	trend, err := repo.GetAssetStoreTrend(ctx, storeRed.ID)
	if err != nil || len(trend) == 0 {
		t.Fatalf("expected trend points, got %d (%v)", len(trend), err)
	}

	// 6. Delete store (cascades records)
	if err := repo.DeleteAssetStore(ctx, acc.ID, storeRed.ID); err != nil {
		t.Fatalf("failed to delete store: %v", err)
	}
	recs, _ := repo.ListAssetStoreRecords(ctx, storeRed.ID)
	if len(recs) != 0 {
		t.Errorf("expected 0 records after cascade delete, got %d", len(recs))
	}
}

func TestMemoryRepo_SubscriptionsCRUD(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()
	user := &models.User{ID: "sub-user-1", Username: "subuser", Email: "sub@example.com"}
	_ = repo.CreateUser(ctx, user)

	sub := &models.Subscription{
		ID: "sub-1", UserID: user.ID, PaidDate: "2026-11-01",
		SubscriberEnds: "2026-12-01", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateSubscription(ctx, sub); err != nil {
		t.Fatalf("CreateSubscription failed: %v", err)
	}
	// duplicate fails
	if err := repo.CreateSubscription(ctx, sub); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected ErrConflict, got: %v", err)
	}
	// nonexistent user fails
	orphan := &models.Subscription{ID: "sub-orphan", UserID: "nonexistent"}
	if err := repo.CreateSubscription(ctx, orphan); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing user, got: %v", err)
	}

	got, err := repo.GetSubscriptionByID(ctx, "sub-1")
	if err != nil || got.ID != "sub-1" {
		t.Fatalf("GetSubscriptionByID failed: %v", err)
	}
	list, err := repo.ListSubscriptionsByUserID(ctx, user.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("ListSubscriptionsByUserID failed: %v", err)
	}
	if err := repo.DeleteSubscription(ctx, "sub-1"); err != nil {
		t.Fatalf("DeleteSubscription failed: %v", err)
	}
}

func TestMemoryRepo_IsUserSubscriber(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	user := &models.User{ID: "sub-user-2", Username: "subuser2", Email: "sub2@example.com"}
	_ = repo.CreateUser(ctx, user)

	isSub, _ := repo.IsUserSubscriber(ctx, user.ID)
	if isSub {
		t.Fatal("expected false for user without subscription")
	}

	// Expired subscription
	expired := &models.Subscription{
		ID: "sub-exp", UserID: user.ID, PaidDate: "2020-01-01", SubscriberEnds: "2020-01-31",
	}
	_ = repo.CreateSubscription(ctx, expired)
	isSub, _ = repo.IsUserSubscriber(ctx, user.ID)
	if isSub {
		t.Fatal("expected false for expired subscription")
	}

	// Active subscription (future end date)
	active := &models.Subscription{
		ID: "sub-act", UserID: user.ID, PaidDate: "2026-01-01", SubscriberEnds: "2099-12-31",
	}
	_ = repo.CreateSubscription(ctx, active)
	isSub, _ = repo.IsUserSubscriber(ctx, user.ID)
	if !isSub {
		t.Fatal("expected true for active subscription")
	}
}

func TestMemoryRepo_PerspectiveCRUD(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	p := &models.Perspective{
		ID: "p-1", UserID: "u-1", Name: "Retirement", Description: "All retirement accounts",
		CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreatePerspective(ctx, p); err != nil {
		t.Fatalf("failed to create perspective: %v", err)
	}
	got, err := repo.GetPerspectiveByID(ctx, "p-1")
	if err != nil || got.Name != "Retirement" {
		t.Fatalf("unexpected get result: %v, %v", got, err)
	}

	p.Name = "Updated Retirement"
	p.UpdatedAt = now.Add(time.Hour)
	if err := repo.UpdatePerspective(ctx, p); err != nil {
		t.Fatalf("failed to update: %v", err)
	}

	// Settings (including ShowEarmarks persistence and toggling)
	settings := &models.PerspectiveSettings{
		ID: "ps-1", PerspectiveID: "p-1", ShowFinancialTrend: true, ShowEarmarks: true,
		CalculateAverageDailySpend: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.UpsertPerspectiveSettings(ctx, settings); err != nil {
		t.Fatalf("failed to upsert settings: %v", err)
	}
	gotSettings, err := repo.GetPerspectiveSettings(ctx, "p-1")
	if err != nil || !gotSettings.CalculateAverageDailySpend || !gotSettings.ShowEarmarks {
		t.Fatalf("unexpected settings: %v, %v", gotSettings, err)
	}
	settings.ShowEarmarks = false
	if err := repo.UpsertPerspectiveSettings(ctx, settings); err != nil {
		t.Fatalf("failed to toggle show_earmarks off: %v", err)
	}
	gotSettings, err = repo.GetPerspectiveSettings(ctx, "p-1")
	if err != nil || gotSettings.ShowEarmarks {
		t.Fatalf("expected ShowEarmarks=false after upsert, got %+v, err=%v", gotSettings, err)
	}

	if err := repo.DeletePerspective(ctx, "p-1"); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
	if _, err := repo.GetPerspectiveByID(ctx, "p-1"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestMemoryRepo_PerspectiveSharingAndAccounts(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	p := &models.Perspective{ID: "p-2", UserID: "u-1", Name: "General Wealth", CreatedAt: now, UpdatedAt: now}
	_ = repo.CreatePerspective(ctx, p)

	pa := &models.PerspectiveAccount{ID: "pa-1", PerspectiveID: "p-2", AccountID: "acc-1", CreatedAt: now}
	if err := repo.AddPerspectiveAccount(ctx, pa); err != nil {
		t.Fatalf("failed to add account link: %v", err)
	}
	if err := repo.AddPerspectiveAccount(ctx, pa); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected conflict on duplicate account link: %v", err)
	}

	accIDs, err := repo.ListPerspectiveAccountIDs(ctx, "p-2")
	if err != nil || len(accIDs) != 1 || accIDs[0] != "acc-1" {
		t.Fatalf("unexpected account IDs: %v, %v", accIDs, err)
	}

	// Access
	access := &models.PerspectiveAccess{
		ID: "pacc-1", PerspectiveID: "p-2", UserID: "u-2", AccessLevel: models.AccessLevelRead,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.GrantPerspectiveAccess(ctx, access); err != nil {
		t.Fatalf("failed to grant access: %v", err)
	}

	u2Perspectives, _ := repo.ListPerspectivesByUserID(ctx, "u-2")
	if len(u2Perspectives) != 1 || u2Perspectives[0].ID != "p-2" {
		t.Fatalf("expected u-2 to see shared perspective, got %v", u2Perspectives)
	}

	_ = repo.RemovePerspectiveAccount(ctx, "p-2", "acc-1")
	accIDsAfter, _ := repo.ListPerspectiveAccountIDs(ctx, "p-2")
	if len(accIDsAfter) != 0 {
		t.Fatalf("expected 0 accounts after removal, got %v", accIDsAfter)
	}
}

func TestMemoryRepo_DeleteAccountCascade(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()

	acc := &models.Account{ID: "acc-del", AdminID: "u-1", Name: "Everyday Checking", Type: "checking"}
	_ = repo.CreateAccount(ctx, acc)
	_ = repo.CreateCheckingRecord(ctx, &models.CheckingRecord{ID: "cr-1", AccountID: acc.ID, Value: 100})
	_ = repo.CreateAccountSnapshot(ctx, &models.AccountSnapshot{ID: "snap-1", AccountID: acc.ID, Value: 200, SnapshotDate: "2026-01-01"})

	// Defensive check: non-matching adminID must return ErrNotFound
	if err := repo.DeleteAccount(ctx, acc.ID, "wrong-admin"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for non-creator adminID, got %v", err)
	}

	// Matching adminID succeeds
	if err := repo.DeleteAccount(ctx, acc.ID, acc.AdminID); err != nil {
		t.Fatalf("expected successful delete: %v", err)
	}

	if _, err := repo.GetAccountByID(ctx, acc.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for deleted account, got %v", err)
	}
	if err := repo.DeleteAccount(ctx, acc.ID, acc.AdminID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got %v", err)
	}
}

func TestMemoryRepo_CategoryDefaultsAndUniqueness(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()
	u1, u2 := "user-1", "user-2"

	cats, err := repo.ListCategoriesForUser(ctx, u1)
	if err != nil {
		t.Fatalf("ListCategoriesForUser failed: %v", err)
	}
	if len(cats) != 8 {
		t.Fatalf("expected 8 seeded default categories, got %d", len(cats))
	}

	c1 := &models.Category{ID: "cat-1", UserID: &u1, Name: "Dining", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateCategory(ctx, c1); err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}
	c1Dup := &models.Category{ID: "cat-1-dup", UserID: &u1, Name: "dining", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateCategory(ctx, c1Dup); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected ErrConflict on case-insensitive duplicate, got %v", err)
	}
	c2 := &models.Category{ID: "cat-2", UserID: &u2, Name: "Dining", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateCategory(ctx, c2); err != nil {
		t.Fatalf("expected same name for different user to succeed, got %v", err)
	}
	if _, err := repo.GetCategoryByID(ctx, "missing-id"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing category, got %v", err)
	}
}

func TestMemoryRepo_DeleteCategoryNullifiesRecordsAndSharedVisibility(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()
	owner, shared := "owner-1", "shared-1"

	cat := &models.Category{ID: "cat-shared", UserID: &owner, Name: "Pet Care", CreatedAt: now, UpdatedAt: now}
	_ = repo.CreateCategory(ctx, cat)
	acc := &models.Account{ID: "acc-1", AdminID: owner, Name: "Shared Checking", Type: "checking", CreatedAt: now, UpdatedAt: now}
	_ = repo.CreateAccount(ctx, acc)
	_ = repo.GrantAccountAccess(ctx, &models.AccountAccess{
		ID: "aa-1", AccountID: acc.ID, UserID: shared, AccessLevel: models.AccessLevelRead, CreatedAt: now, UpdatedAt: now,
	})

	catID := cat.ID
	rec := &models.CheckingRecord{
		ID: "rec-1", AccountID: acc.ID, CategoryID: &catID, Value: -55.0, DateSent: "2026-11-10", Entity: "Pet Clinic", CreatedAt: now, UpdatedAt: now,
	}
	_ = repo.CreateCheckingRecord(ctx, rec)

	sharedCats, err := repo.ListCategoriesForUser(ctx, shared)
	if err != nil {
		t.Fatalf("ListCategoriesForUser failed: %v", err)
	}
	if len(sharedCats) != 9 {
		t.Fatalf("expected shared user to see 9 categories, got %d", len(sharedCats))
	}

	if err := repo.DeleteCategory(ctx, cat.ID); err != nil {
		t.Fatalf("DeleteCategory failed: %v", err)
	}
	if err := repo.DeleteCategory(ctx, cat.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got %v", err)
	}
	updated, err := repo.GetCheckingRecordByID(ctx, acc.ID, rec.ID)
	if err != nil || updated.CategoryID != nil {
		t.Fatalf("expected record CategoryID to be nil after category deletion, got %+v err=%v", updated, err)
	}
}

func TestMemoryRepo_ReconcileReports(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()
	acc := &models.Account{ID: "acc-rec", AdminID: "u-1", Name: "Credit Card", Type: "credit card", CreatedAt: now, UpdatedAt: now}
	_ = repo.CreateAccount(ctx, acc)

	existingCleared := "2026-11-05"
	r1 := &models.CheckingRecord{ID: "r1", AccountID: acc.ID, Value: -50.0, DateSent: "2026-11-04", DateCleared: &existingCleared, Entity: "Cafe", CreatedAt: now, UpdatedAt: now}
	r2 := &models.CheckingRecord{ID: "r2", AccountID: acc.ID, Value: -25.0, DateSent: "2026-11-06", DateCleared: nil, Entity: "Market", CreatedAt: now, UpdatedAt: now}
	_ = repo.CreateCheckingRecord(ctx, r1)
	_ = repo.CreateCheckingRecord(ctx, r2)

	rep := &models.ReconcileReport{
		ID: "rep-1", AccountID: acc.ID, Name: "Nov2026", ReportDate: "2026-11-16",
		StartingBalance: 0, EndingBalance: -75.0, CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateReconcileReport(ctx, rep, []string{"r1", "r2"}); err != nil {
		t.Fatalf("CreateReconcileReport failed: %v", err)
	}

	got1, _ := repo.GetCheckingRecordByID(ctx, acc.ID, "r1")
	got2, _ := repo.GetCheckingRecordByID(ctx, acc.ID, "r2")
	if got1.ReconcileReportID == nil || *got1.ReconcileReportID != "rep-1" || *got1.DateCleared != "2026-11-05" {
		t.Fatalf("unexpected r1 after reconcile: %+v", got1)
	}
	if got2.ReconcileReportID == nil || got2.DateCleared == nil || *got2.DateCleared != "2026-11-16" {
		t.Fatalf("expected r2 DateCleared to default to report date 2026-11-16, got %+v", got2)
	}

	rep2 := &models.ReconcileReport{ID: "rep-2", AccountID: acc.ID, ReportDate: "2026-11-20", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateReconcileReport(ctx, rep2, []string{"r1"}); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected ErrConflict when reconciling already-reconciled record, got %v", err)
	}
	if err := repo.CreateReconcileReport(ctx, rep2, []string{"missing"}); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing record, got %v", err)
	}
	reports, grouped, err := repo.ListReconcileReports(ctx, acc.ID)
	if err != nil || len(reports) != 1 || len(grouped["rep-1"]) != 2 {
		t.Fatalf("unexpected ListReconcileReports output: reports=%d grouped=%d err=%v", len(reports), len(grouped["rep-1"]), err)
	}

	if err := repo.DeleteReconcileReport(ctx, acc.ID, "rep-1"); err != nil {
		t.Fatalf("DeleteReconcileReport failed: %v", err)
	}
	if err := repo.DeleteReconcileReport(ctx, acc.ID, "rep-1"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second delete, got %v", err)
	}
	r1After, err := repo.GetCheckingRecordByID(ctx, acc.ID, "r1")
	if err != nil || r1After.ReconcileReportID != nil {
		t.Fatalf("expected r1 preserved with ReconcileReportID=nil after delete, got %+v err=%v", r1After, err)
	}
}

func TestMemoryRepo_RecurringTransactionsLifecycleAndCascades(t *testing.T) {
	ctx := context.Background()
	repo := repository.NewMemoryRepository()
	now := time.Now().UTC()

	u1 := "rec-u1"
	u2 := "rec-u2"
	acc := &models.Account{ID: "rec-acc-1", AdminID: u1, Name: "Primary Checking", Type: "checking", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateAccount(ctx, acc); err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}
	cat := &models.Category{ID: "rec-cat-1", UserID: &u1, Name: "Utilities Custom", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateCategory(ctx, cat); err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}

	day := 1
	applied := "2026-10-01"
	notifyDays := 14
	rt := &models.RecurringTransaction{
		ID: "rt-1", UserID: u1, AccountID: &acc.ID, CategoryID: &cat.ID,
		Amount: -120.50, LastDateApplied: &applied, Frequency: models.RecurringFrequencyMonthly, Interval: 6,
		Schedule: &models.RecurringSchedule{Type: models.RecurringScheduleTypeDayOfPeriod, Scope: models.RecurringScheduleScopeMonth, Day: &day},
		Name:     "Electric", Entity: "Electric Utility", Description: "Monthly power bill", Reminder: true,
		NotifyDays: &notifyDays, Earmark: true, CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateRecurringTransaction(ctx, rt); err != nil {
		t.Fatalf("CreateRecurringTransaction failed: %v", err)
	}
	stored, err := repo.GetRecurringTransactionByID(ctx, u1, rt.ID)
	if err != nil || stored.Interval != 6 || stored.Name != "Electric" || stored.NotifyDays == nil || *stored.NotifyDays != 14 || !stored.Earmark {
		t.Fatalf("expected Interval=6, Name=Electric, NotifyDays=14, Earmark=true, got %+v err=%v", stored, err)
	}
	if _, err := repo.GetRecurringTransactionByID(ctx, u2, rt.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for non-owner user, got %v", err)
	}

	if err := repo.DeleteCategory(ctx, cat.ID); err != nil {
		t.Fatalf("DeleteCategory failed: %v", err)
	}
	afterCat, err := repo.GetRecurringTransactionByID(ctx, u1, rt.ID)
	if err != nil || afterCat.CategoryID != nil || afterCat.AccountID == nil || *afterCat.AccountID != acc.ID {
		t.Fatalf("expected CategoryID=nil and AccountID kept after category delete, got %+v err=%v", afterCat, err)
	}

	newApplied := "2026-11-01"
	afterCat.LastDateApplied = &newApplied
	rec := &models.CheckingRecord{
		ID: "rt-rec-1", AccountID: acc.ID, Value: afterCat.Amount,
		DateSent: newApplied, Entity: afterCat.Entity, Description: afterCat.Description,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.ApplyRecurringTransactionToAccount(ctx, afterCat, rec, nil, nil); err != nil {
		t.Fatalf("ApplyRecurringTransactionToAccount failed: %v", err)
	}
	storedRec, err := repo.GetCheckingRecordByID(ctx, acc.ID, rec.ID)
	if err != nil || storedRec.Value != -120.50 {
		t.Fatalf("expected applied checking record, got %+v err=%v", storedRec, err)
	}

	if err := repo.DeleteAccount(ctx, acc.ID, u1); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}
	afterAcc, err := repo.GetRecurringTransactionByID(ctx, u1, rt.ID)
	if err != nil || afterAcc.AccountID != nil || afterAcc.CategoryID != nil {
		t.Fatalf("expected AccountID=nil and CategoryID=nil after account delete, got %+v err=%v", afterAcc, err)
	}
	if err := repo.DeleteRecurringTransaction(ctx, u1, rt.ID); err != nil {
		t.Fatalf("DeleteRecurringTransaction failed: %v", err)
	}
}

func TestMemoryRepo_UpdateAccount(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	createdAt := time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC)

	acc := &models.Account{
		ID: "acc-rename", AdminID: "user-1", Name: "Primary Everyday Checking",
		Type: "checking", Description: "Household operating account",
		CreatedAt: createdAt, UpdatedAt: createdAt,
	}
	if err := repo.CreateAccount(ctx, acc); err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}

	updatedAt := createdAt.Add(2 * time.Hour)
	updated, err := repo.UpdateAccount(ctx, acc.ID, "Joint Household Checking", "Updated joint household expenses", updatedAt)
	if err != nil {
		t.Fatalf("UpdateAccount failed: %v", err)
	}
	if updated.Name != "Joint Household Checking" || updated.Description != "Updated joint household expenses" || !updated.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("unexpected updated fields: %+v", updated)
	}
	if updated.Type != "checking" || updated.AdminID != "user-1" {
		t.Fatalf("UpdateAccount unexpectedly modified immutable fields: %+v", updated)
	}

	if _, err := repo.UpdateAccount(ctx, "missing-id", "Nope", "Desc", updatedAt); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing account, got %v", err)
	}
}

func seedUserCascadeFixtures(ctx context.Context, t *testing.T, repo repository.Repository) (string, string, string, string) {
	t.Helper()
	now := time.Now().UTC()
	u1, u2 := "del-u1", "del-u2"
	_ = repo.CreateUser(ctx, &models.User{ID: u1, Username: "deluser1", Email: "du1@test.com", CreatedAt: now})
	_ = repo.CreateUser(ctx, &models.User{ID: u2, Username: "deluser2", Email: "du2@test.com", CreatedAt: now})
	_ = repo.CreateAccount(ctx, &models.Account{ID: "du1-acc", AdminID: u1, Name: "U1 Checking", Type: "checking", Description: "d", CreatedAt: now, UpdatedAt: now})
	_ = repo.CreateAccount(ctx, &models.Account{ID: "du2-acc", AdminID: u2, Name: "U2 Checking", Type: "checking", Description: "d", CreatedAt: now, UpdatedAt: now})
	_ = repo.GrantAccountAccess(ctx, &models.AccountAccess{ID: "aa-du1", AccountID: "du2-acc", UserID: u1, AccessLevel: models.AccessLevelEdit, CreatedAt: now, UpdatedAt: now})
	_ = repo.CreateCategory(ctx, &models.Category{ID: "du1-cat", UserID: &u1, Name: "U1 Cat", CreatedAt: now, UpdatedAt: now})
	catID := "du1-cat"
	_ = repo.CreateCheckingRecord(ctx, &models.CheckingRecord{ID: "du1-rec", AccountID: "du1-acc", CategoryID: &catID, Value: -10, DateSent: "2026-11-10", Entity: "Market", CreatedAt: now, UpdatedAt: now})
	_ = repo.CreateCheckingRecord(ctx, &models.CheckingRecord{ID: "du2-rec", AccountID: "du2-acc", CategoryID: &catID, Value: -20, DateSent: "2026-11-10", Entity: "Grocer", CreatedAt: now, UpdatedAt: now})
	_ = repo.CreateAsset(ctx, &models.Asset{ID: "du1-ast", UserID: &u1, Label: "u1-gold", Description: "Gold", CreatedAt: now, UpdatedAt: now})
	_ = repo.CreatePerspective(ctx, &models.Perspective{ID: "du1-p", UserID: u1, Name: "Net Worth", CreatedAt: now, UpdatedAt: now})
	_ = repo.CreateSubscription(ctx, &models.Subscription{ID: "du1-sub", UserID: u1, PaidDate: "2026-01-01", SubscriberEnds: "2099-01-01", CreatedAt: now, UpdatedAt: now})
	_ = repo.CreateRecurringTransaction(ctx, &models.RecurringTransaction{ID: "du1-rt", UserID: u1, Amount: -50, Frequency: models.RecurringFrequencyMonthly, Interval: 1, Entity: "Power", CreatedAt: now, UpdatedAt: now})
	return u1, u2, "du1-acc", "du2-acc"
}

func TestMemoryRepo_DeleteUserCascadesAllData(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	u1, _, u1Acc, u2Acc := seedUserCascadeFixtures(ctx, t, repo)

	if err := repo.DeleteUser(ctx, u1); err != nil {
		t.Fatalf("DeleteUser failed: %v", err)
	}
	if _, err := repo.GetUserByID(ctx, u1); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for deleted user, got %v", err)
	}
	if _, err := repo.GetAccountByID(ctx, u1Acc); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected U1 account deleted, got %v", err)
	}
	if _, err := repo.GetAccountAccess(ctx, u2Acc, u1); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected U1 access grant removed, got %v", err)
	}
	u2Rec, err := repo.GetCheckingRecordByID(ctx, u2Acc, "du2-rec")
	if err != nil || u2Rec.CategoryID != nil {
		t.Fatalf("expected U2 record intact with CategoryID=nil, got %+v err=%v", u2Rec, err)
	}
	if list, _ := repo.ListRecurringTransactionsByUserID(ctx, u1); len(list) != 0 {
		t.Fatalf("expected 0 recurring transactions for deleted user, got %d", len(list))
	}
	if err := repo.DeleteUser(ctx, u1); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound deleting already-deleted user, got %v", err)
	}
}

func TestMemoryRepo_PolicyAgreementLedger(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()
	_ = repo.CreateUser(ctx, &models.User{ID: "pa-u1", Username: "policyuser", Email: "p@test.com", CreatedAt: now})
	hash1, hash2 := strings.Repeat("a", 64), strings.Repeat("b", 64)

	if _, err := repo.GetActivePolicyAgreement(ctx, "pa-u1"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound before any agreement, got %v", err)
	}
	_ = repo.CreatePolicyAgreement(ctx, &models.PolicyAgreement{
		ID: "pa-1", UserID: "pa-u1", TermsSHA256: hash1, PrivacySHA256: hash2, TermsApproved: true,
		PrivacyApproved: true, USAdultConsumerConfirmed: true, Active: true, ClientIP: "198.51.100.7", AgreedAt: now,
	})
	_ = repo.CreatePolicyAgreement(ctx, &models.PolicyAgreement{
		ID: "pa-2", UserID: "pa-u1", TermsSHA256: hash2, PrivacySHA256: hash1, TermsApproved: true,
		PrivacyApproved: true, USAdultConsumerConfirmed: true, Active: true, ClientIP: "198.51.100.8", AgreedAt: now.Add(time.Second),
	})
	active, err := repo.GetActivePolicyAgreement(ctx, "pa-u1")
	if err != nil || active.ID != "pa-2" || active.ClientIP != "198.51.100.8" {
		t.Fatalf("expected active agreement pa-2 with client IP, got %+v err=%v", active, err)
	}
	if all, _ := repo.ListPolicyAgreementsByUserID(ctx, "pa-u1"); len(all) != 2 || all[1].Active {
		t.Fatalf("expected 2 agreements with pa-1 deactivated, got %+v", all)
	}
	if err := repo.DeactivateAllPolicyAgreements(ctx); err != nil {
		t.Fatalf("DeactivateAllPolicyAgreements failed: %v", err)
	}
	if _, err := repo.GetActivePolicyAgreement(ctx, "pa-u1"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after deactivation, got %v", err)
	}
	_ = repo.DeleteUser(ctx, "pa-u1")
	if items, _ := repo.ListPolicyAgreementsByUserID(ctx, "pa-u1"); len(items) != 0 {
		t.Fatalf("expected 0 policy agreements after user delete, got %d", len(items))
	}
}

func TestMemoryRepo_RecoveryKeyLedgerAndRotation(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()
	u := &models.User{ID: "rk-u1", Username: "recuser", Email: "rk@test.com", PasswordHash: "h1", TOTPSecret: "S1", CreatedAt: now}
	k1 := &models.UserRecoveryKey{ID: "rk-1", UserID: "rk-u1", KeyHash: "$argon2id$h1", KeyHint: "••••1111", Active: true, CreatedAt: now}
	if err := repo.CreateUserWithRecoveryKey(ctx, u, k1); err != nil {
		t.Fatalf("CreateUserWithRecoveryKey failed: %v", err)
	}
	k2 := &models.UserRecoveryKey{ID: "rk-2", UserID: "rk-u1", KeyHash: "$argon2id$h2", KeyHint: "••••2222", Active: true, CreatedAt: now.Add(time.Second)}
	if err := repo.CompleteAccountRecovery(ctx, "rk-u1", "h2", "S2", "rk-1", "198.51.100.5", now.Add(time.Second), k2); err != nil {
		t.Fatalf("CompleteAccountRecovery failed: %v", err)
	}
	if err := repo.CompleteAccountRecovery(ctx, "rk-u1", "h3", "S3", "rk-1", "198.51.100.6", now.Add(2*time.Second), k2); !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected ErrConflict re-using spent key, got %v", err)
	}
	active, _ := repo.GetActiveRecoveryKeyByUserID(ctx, "rk-u1")
	updatedUser, _ := repo.GetUserByID(ctx, "rk-u1")
	if active.ID != "rk-2" || updatedUser.PasswordHash != "h2" || updatedUser.TOTPSecret != "S2" {
		t.Fatalf("unexpected recovery state: key=%+v user=%+v", active, updatedUser)
	}
	_ = repo.DeleteUser(ctx, "rk-u1")
	if all, _ := repo.ListRecoveryKeysByUserID(ctx, "rk-u1"); len(all) != 0 {
		t.Fatalf("expected 0 recovery keys after user delete, got %d", len(all))
	}
}

func TestMemoryRepo_CreateCheckingRecordsBulk(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	records := []*models.CheckingRecord{
		{ID: "bulk-1", AccountID: "acc-b1", Value: -10.5, DateSent: "2026-11-01", Entity: "Store A", CreatedAt: now, UpdatedAt: now},
		{ID: "bulk-2", AccountID: "acc-b1", Value: 25.0, DateSent: "2026-11-02", Entity: "Store B", CreatedAt: now, UpdatedAt: now},
	}
	if err := repo.CreateCheckingRecordsBulk(ctx, records); err != nil {
		t.Fatalf("CreateCheckingRecordsBulk failed: %v", err)
	}

	got, err := repo.ListCheckingRecords(ctx, "acc-b1", nil, nil, nil)
	if err != nil {
		t.Fatalf("ListCheckingRecords failed: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("expected 2 records, got %d", len(got))
	}
}

func TestMemoryRepo_UserSettings(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	if _, err := repo.GetUserSettings(ctx, "user-1"); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}

	in := &models.UserSettings{
		ID:     "us-1",
		UserID: "user-1",
		Settings: models.UserSettingsPayload{
			AccountOrder:     []string{"acc-2", "acc-1"},
			DailyUpdateOrder: []string{"snapshot:acc-2", "asset:a-1"},
			PinnedBalances:   []models.PinnedBalanceRef{{Kind: "account", ID: "acc-1"}},
		},
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := repo.UpsertUserSettings(ctx, in); err != nil {
		t.Fatalf("UpsertUserSettings failed: %v", err)
	}

	got, err := repo.GetUserSettings(ctx, "user-1")
	if err != nil {
		t.Fatalf("GetUserSettings failed: %v", err)
	}
	if len(got.Settings.AccountOrder) != 2 || got.Settings.AccountOrder[0] != "acc-2" {
		t.Fatalf("unexpected account order: %+v", got.Settings.AccountOrder)
	}
	if len(got.Settings.PinnedBalances) != 1 || got.Settings.PinnedBalances[0].ID != "acc-1" {
		t.Fatalf("unexpected pinned balances: %+v", got.Settings.PinnedBalances)
	}
}

func TestMemoryRepo_UpdateUserPassword(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()

	user := &models.User{
		ID:           "user-pw-1",
		Username:     "pw_alice",
		Email:        "pw_alice@example.com",
		PasswordHash: "old-hash",
		TOTPSecret:   "SECRET",
		CreatedAt:    time.Now(),
	}
	if err := repo.CreateUser(ctx, user); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	if err := repo.UpdateUserPassword(ctx, user.ID, "new-hash"); err != nil {
		t.Fatalf("UpdateUserPassword failed: %v", err)
	}

	got, err := repo.GetUserByID(ctx, user.ID)
	if err != nil {
		t.Fatalf("GetUserByID failed: %v", err)
	}
	if got.PasswordHash != "new-hash" {
		t.Fatalf("expected PasswordHash new-hash, got %s", got.PasswordHash)
	}

	if err := repo.UpdateUserPassword(ctx, "nonexistent-user", "x"); err != repository.ErrNotFound {
		t.Fatalf("expected ErrNotFound for unknown user, got %v", err)
	}
}

func TestMemoryRepo_MobileTokensAndRevocation(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	user := &models.User{
		ID: "user-mob-1", Username: "mob_alice", Email: "mob_alice@example.com", PasswordHash: "h", TOTPSecret: "s", CreatedAt: now,
	}
	if err := repo.CreateUser(ctx, user); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}

	tok := &models.MobileToken{
		ID:         "mob-jti-1",
		UserID:     user.ID,
		DeviceHash: "abc123hash",
		ExpiresAt:  now.Add(180 * 24 * time.Hour),
		CreatedAt:  now,
	}
	if err := repo.CreateMobileToken(ctx, tok); err != nil {
		t.Fatalf("CreateMobileToken failed: %v", err)
	}
	if err := repo.CreateMobileToken(ctx, tok); err != repository.ErrConflict {
		t.Fatalf("expected ErrConflict on duplicate token ID, got %v", err)
	}

	got, err := repo.GetMobileTokenByID(ctx, tok.ID)
	if err != nil {
		t.Fatalf("GetMobileTokenByID failed: %v", err)
	}
	if got.DeviceHash != tok.DeviceHash || got.RevokedAt != nil {
		t.Fatalf("unexpected token: %+v", got)
	}

	if err := repo.RevokeMobileTokensByUserID(ctx, user.ID, now); err != nil {
		t.Fatalf("RevokeMobileTokensByUserID failed: %v", err)
	}
	revoked, _ := repo.GetMobileTokenByID(ctx, tok.ID)
	if revoked.RevokedAt == nil {
		t.Fatal("expected RevokedAt to be set")
	}

	if err := repo.DeleteUser(ctx, user.ID); err != nil {
		t.Fatalf("DeleteUser failed: %v", err)
	}
	if _, err := repo.GetMobileTokenByID(ctx, tok.ID); err != repository.ErrNotFound {
		t.Fatalf("expected ErrNotFound after DeleteUser cascade, got %v", err)
	}

	// Verify expired token cleanup removes expired tokens/revocations while retaining active/unexpired ones
	expiredRevoked := now.Add(-1 * time.Hour)
	_ = repo.CreateMobileToken(ctx, &models.MobileToken{
		ID: "mob-exp-1", UserID: user.ID, DeviceHash: "h1", ExpiresAt: now.Add(-time.Minute), RevokedAt: &expiredRevoked, CreatedAt: now.Add(-181 * 24 * time.Hour),
	})
	_ = repo.CreateMobileToken(ctx, &models.MobileToken{
		ID: "mob-unexp-revoked", UserID: user.ID, DeviceHash: "h2", ExpiresAt: now.Add(24 * time.Hour), RevokedAt: &expiredRevoked, CreatedAt: now,
	})
	deleted, err := repo.DeleteExpiredMobileTokens(ctx, now)
	if err != nil || deleted != 1 {
		t.Fatalf("expected 1 expired mobile token deleted, got %d (err=%v)", deleted, err)
	}
	if _, err := repo.GetMobileTokenByID(ctx, "mob-exp-1"); err != repository.ErrNotFound {
		t.Fatalf("expected expired mobile token to be deleted, got %v", err)
	}
	if _, err := repo.GetMobileTokenByID(ctx, "mob-unexp-revoked"); err != nil {
		t.Fatalf("expected unexpired revoked token to remain until JWT expiration, got %v", err)
	}
}

func TestMemoryRepo_RecurringTransactionEarmark(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	rt := &models.RecurringTransaction{
		ID: "rt-ear-1", UserID: "u-1", Amount: -1200, Frequency: models.RecurringFrequencyYearly,
		Interval: 1, Name: "Property Tax", Entity: "County Tax Collector", Earmark: true,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateRecurringTransaction(ctx, rt); err != nil {
		t.Fatalf("CreateRecurringTransaction failed: %v", err)
	}
	got, err := repo.GetRecurringTransactionByID(ctx, "u-1", rt.ID)
	if err != nil || !got.Earmark {
		t.Fatalf("expected Earmark=true persisted, got %+v err=%v", got, err)
	}
	rt.Earmark = false
	if err := repo.UpdateRecurringTransaction(ctx, rt); err != nil {
		t.Fatalf("UpdateRecurringTransaction failed: %v", err)
	}
	got, err = repo.GetRecurringTransactionByID(ctx, "u-1", rt.ID)
	if err != nil || got.Earmark {
		t.Fatalf("expected Earmark=false after update, got %+v err=%v", got, err)
	}
}

func TestMemoryRepo_TokenVersionAndTOTPStepReplay(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	u := &models.User{
		ID: "u-sec-1", Username: "sec_user", Email: "sec@example.com",
		PasswordHash: "hash1", TOTPSecret: "SECRET", CreatedAt: now,
	}
	if err := repo.CreateUser(ctx, u); err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	got, _ := repo.GetUserByID(ctx, u.ID)
	if got.TokenVersion != 1 {
		t.Fatalf("expected initial TokenVersion=1, got %d", got.TokenVersion)
	}
	if err := repo.UpdateUserPassword(ctx, u.ID, "hash2"); err != nil {
		t.Fatalf("UpdateUserPassword failed: %v", err)
	}
	got, _ = repo.GetUserByID(ctx, u.ID)
	if got.TokenVersion != 2 {
		t.Fatalf("expected TokenVersion=2 after password update, got %d", got.TokenVersion)
	}
	if err := repo.ConsumeTOTPStep(ctx, u.ID, 100); err != nil {
		t.Fatalf("expected first TOTP step 100 to succeed: %v", err)
	}
	if err := repo.ConsumeTOTPStep(ctx, u.ID, 100); err != repository.ErrConflict {
		t.Fatalf("expected ErrConflict replaying step 100, got %v", err)
	}
	if err := repo.ConsumeTOTPStep(ctx, u.ID, 99); err != repository.ErrConflict {
		t.Fatalf("expected ErrConflict for older step 99, got %v", err)
	}
	if err := repo.ConsumeTOTPStep(ctx, u.ID, 101); err != nil {
		t.Fatalf("expected newer step 101 to succeed: %v", err)
	}
}

func TestMemoryRepo_AccountAlertsAndUpdateAccountAlert(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	alertOn := "2026-01-31"
	alertDay := 31
	acc := &models.Account{
		ID: "acc-cc-1", AdminID: "u-1", Name: "Rewards Card", Type: "credit card",
		Description: "Monthly card", AlertOn: &alertOn, AlertDay: &alertDay,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAccount(ctx, acc); err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}
	got, err := repo.GetAccountByID(ctx, acc.ID)
	if err != nil {
		t.Fatalf("GetAccountByID failed: %v", err)
	}
	if got.AlertOn == nil || *got.AlertOn != "2026-01-31" || got.AlertDay == nil || *got.AlertDay != 31 {
		t.Fatalf("expected alert fields persisted, got alert_on=%v alert_day=%v", got.AlertOn, got.AlertDay)
	}

	// UpdateAccount (name/description only) must preserve alert fields.
	updated, err := repo.UpdateAccount(ctx, acc.ID, "Renamed Card", "Updated desc", now.Add(time.Minute))
	if err != nil {
		t.Fatalf("UpdateAccount failed: %v", err)
	}
	if updated.AlertOn == nil || *updated.AlertOn != "2026-01-31" || updated.AlertDay == nil || *updated.AlertDay != 31 {
		t.Fatalf("expected UpdateAccount to preserve alert fields, got alert_on=%v alert_day=%v", updated.AlertOn, updated.AlertDay)
	}

	nextOn := "2026-02-28"
	updated, err = repo.UpdateAccountAlert(ctx, acc.ID, &nextOn, &alertDay, now.Add(2*time.Minute))
	if err != nil {
		t.Fatalf("UpdateAccountAlert failed: %v", err)
	}
	if updated.AlertOn == nil || *updated.AlertOn != "2026-02-28" {
		t.Fatalf("expected alert_on=2026-02-28, got %v", updated.AlertOn)
	}

	// Clear alert
	cleared, err := repo.UpdateAccountAlert(ctx, acc.ID, nil, nil, now.Add(3*time.Minute))
	if err != nil {
		t.Fatalf("UpdateAccountAlert clear failed: %v", err)
	}
	if cleared.AlertOn != nil || cleared.AlertDay != nil {
		t.Fatalf("expected nil alert fields after clear, got alert_on=%v alert_day=%v", cleared.AlertOn, cleared.AlertDay)
	}
	if _, err := repo.UpdateAccountAlert(ctx, "missing", nil, nil, now); err != repository.ErrNotFound {
		t.Fatalf("expected ErrNotFound for missing account, got %v", err)
	}
}

func TestMemoryRepo_BudgetCRUDAndCascades(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	acc := &models.Account{
		ID: "acc-b-1", AdminID: "u-1", Name: "Checking", Type: "checking",
		Description: "Operating", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAccount(ctx, acc); err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}
	catOwner := "u-1"
	cat := &models.Category{ID: "cat-b-1", UserID: &catOwner, Name: "Rent", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateCategory(ctx, cat); err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}

	b := &models.Budget{
		ID: "b-1", UserID: "u-1", Name: "Everyday Spend", Description: "Daily cap",
		BudgetType: models.BudgetTypeSpend, DailySpendLimit: 75.50,
		AccountIDs: []string{acc.ID}, ExcludedCategoryIDs: []string{cat.ID},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateBudget(ctx, b); err != nil {
		t.Fatalf("CreateBudget failed: %v", err)
	}

	got, err := repo.GetBudgetByID(ctx, "u-1", "b-1")
	if err != nil || len(got.AccountIDs) != 1 || len(got.ExcludedCategoryIDs) != 1 {
		t.Fatalf("unexpected GetBudgetByID: %+v err=%v", got, err)
	}
	if _, err := repo.GetBudgetByID(ctx, "u-other", "b-1"); err != repository.ErrNotFound {
		t.Fatalf("expected ErrNotFound for other user, got %v", err)
	}

	// Deleting account or category unlinks without deleting budget
	if err := repo.DeleteAccount(ctx, acc.ID, "u-1"); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}
	if err := repo.DeleteCategory(ctx, cat.ID); err != nil {
		t.Fatalf("DeleteCategory failed: %v", err)
	}
	got, err = repo.GetBudgetByID(ctx, "u-1", "b-1")
	if err != nil || len(got.AccountIDs) != 0 || len(got.ExcludedCategoryIDs) != 0 {
		t.Fatalf("expected links unlinked after deletes while preserving budget, got %+v err=%v", got, err)
	}

	if err := repo.DeleteBudget(ctx, "u-1", "b-1"); err != nil {
		t.Fatalf("DeleteBudget failed: %v", err)
	}
	if _, err := repo.GetBudgetByID(ctx, "u-1", "b-1"); err != repository.ErrNotFound {
		t.Fatalf("expected ErrNotFound after DeleteBudget, got %v", err)
	}
}

func TestMemoryRepo_BudgetLedgerEntriesAndSetNullCascades(t *testing.T) {
	repo := repository.NewMemoryRepository()
	ctx := context.Background()
	now := time.Now().UTC()

	acc := &models.Account{
		ID: "acc-led-1", AdminID: "u-1", Name: "Checking", Type: "checking",
		Description: "Operating", CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateAccount(ctx, acc); err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}
	catOwner := "u-1"
	cat := &models.Category{ID: "cat-led-1", UserID: &catOwner, Name: "Dining", CreatedAt: now, UpdatedAt: now}
	if err := repo.CreateCategory(ctx, cat); err != nil {
		t.Fatalf("CreateCategory failed: %v", err)
	}
	sd := "2026-04-01"
	b := &models.Budget{
		ID: "b-led-1", UserID: "u-1", Name: "Ledger Budget", Description: "",
		BudgetType: models.BudgetTypeLedger, DailySpendLimit: 60, StartDate: &sd,
		AccountIDs: []string{acc.ID}, ExcludedCategoryIDs: []string{},
		CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateBudget(ctx, b); err != nil {
		t.Fatalf("CreateBudget failed: %v", err)
	}

	e := &models.BudgetLedgerEntry{
		ID: "e-1", BudgetID: b.ID, SourceAccountID: &acc.ID, CategoryID: &cat.ID,
		Amount: -24.50, EntryDate: "2026-04-10", Entity: "Cafe", Description: "Lunch",
		CreatedAt: now, UpdatedAt: now,
	}
	if err := repo.CreateBudgetLedgerEntry(ctx, e); err != nil {
		t.Fatalf("CreateBudgetLedgerEntry failed: %v", err)
	}

	// Deleting source account or category sets FK pointers to nil without deleting ledger entry
	if err := repo.DeleteAccount(ctx, acc.ID, "u-1"); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}
	if err := repo.DeleteCategory(ctx, cat.ID); err != nil {
		t.Fatalf("DeleteCategory failed: %v", err)
	}
	got, err := repo.GetBudgetLedgerEntryByID(ctx, b.ID, e.ID)
	if err != nil {
		t.Fatalf("GetBudgetLedgerEntryByID failed: %v", err)
	}
	if got.SourceAccountID != nil || got.CategoryID != nil || got.Amount != -24.50 {
		t.Fatalf("expected source_account_id and category_id nullified, got %+v", got)
	}
}
