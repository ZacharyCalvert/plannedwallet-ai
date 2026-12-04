package handlers

import (
	"github.com/gin-gonic/gin"
)

// RegisterRoutes registers all API routes according to schema.yml
func (h *Handler) RegisterRoutes(r *gin.Engine) {
	r.GET("/api/health", h.Health)
	api := r.Group("/api/v1")
	api.Use(h.MaxBodyBytesMiddleware())
	api.Use(h.ReadOnlyMiddleware())
	authRateLimit := h.AuthRateLimitMiddleware()
	h.registerPublicRoutes(api, authRateLimit)

	protected := api.Group("")
	protected.Use(h.auth.Middleware())
	protected.Use(h.PolicyEnforcementMiddleware())
	protected.Use(h.UUIDPathValidationMiddleware())
	protected.GET("/users/:username", h.GetUser)
	protected.GET("/users/:username/settings", h.GetUserSettings)
	protected.PATCH("/users/:username/settings", h.PatchUserSettings)
	protected.POST("/users/:username/token/refresh", h.SessionValidationMiddleware(), h.RefreshToken)
	protected.POST("/users/:username/policy-agreements", h.RecordPolicyAgreement)
	protected.GET("/users/:username/policy-agreements", h.ListPolicyAgreements)
	protected.POST("/users/:username/recovery-key/rotate", authRateLimit, h.RotateRecoveryKey)
	protected.POST("/users/:username/password", authRateLimit, h.ChangePassword)
	protected.DELETE("/users/:username", h.DeleteUser)
	protected.POST("/mobile/token", h.IssueMobileToken)
	h.registerAccountRoutes(protected)
	h.registerStoreAndSnapshotRoutes(protected)
	h.registerLoanRoutes(protected)
	h.registerAssetRoutes(protected)
	h.registerCategoryRoutes(protected)
	h.registerPerspectiveRoutes(protected)
	h.registerBudgetRoutes(protected)
	h.registerRecurringTransactionRoutes(protected)

	mobile := api.Group("/mobile")
	mobile.Use(h.auth.MobileMiddleware())
	mobile.Use(h.MobileTokenValidationMiddleware())
	mobile.Use(h.PolicyEnforcementMiddleware())
	mobile.Use(h.UUIDPathValidationMiddleware())
	mobile.GET("/accounts", h.ListMobileTargets)
	mobile.POST("/accounts/:accountId/records", h.CreateMobileRecord)
}

func (h *Handler) registerPublicRoutes(api *gin.RouterGroup, authRateLimit gin.HandlerFunc) {
	api.GET("/health", h.Health)
	api.GET("/hello", h.Hello)
	api.GET("/features", h.GetFeatures)
	api.GET("/version", h.GetVersion)
	api.GET("/captcha", authRateLimit, h.GetCaptcha)
	api.GET("/captcha/:captchaId", authRateLimit, h.GetCaptchaImage)
	api.POST("/users", authRateLimit, h.RegisterUser)
	api.POST("/users/:username/token", authRateLimit, h.ExchangePasswordForToken)
	api.POST("/users/:username/recover", authRateLimit, h.RecoverAccount)
}

func (h *Handler) registerAccountRoutes(p *gin.RouterGroup) {
	p.POST("/accounts", h.CreateAccount)
	p.GET("/accounts", h.ListAccounts)
	p.GET("/accounts/:accountId", h.GetAccount)
	p.PATCH("/accounts/:accountId", h.PatchAccount)
	p.POST("/accounts/:accountId/alert/paid", h.MarkAccountAlertPaid)
	p.DELETE("/accounts/:accountId", h.DeleteAccount)
	p.POST("/accounts/:accountId/access", h.GrantAccountAccess)
	p.GET("/accounts/:accountId/access/:userId", h.GetAccountAccess)
	p.DELETE("/accounts/:accountId/access/:userId", h.RevokeAccountAccess)

	p.POST("/accounts/:accountId/records", h.CreateCheckingRecord)
	p.POST("/accounts/:accountId/records/bulk", h.CreateCheckingRecordsBulk)
	p.GET("/accounts/:accountId/records", h.ListCheckingRecords)
	p.GET("/accounts/:accountId/records/categories", h.GetAccountCategorySummary)
	p.GET("/accounts/:accountId/records/:recordId", h.GetCheckingRecord)
	p.PUT("/accounts/:accountId/records/:recordId", h.UpdateCheckingRecord)
	p.PATCH("/accounts/:accountId/records/:recordId", h.PatchCheckingRecord)
	p.DELETE("/accounts/:accountId/records/:recordId", h.DeleteCheckingRecord)

	p.POST("/accounts/:accountId/reconcile-reports", h.CreateReconcileReport)
	p.GET("/accounts/:accountId/reconcile-reports", h.ListReconcileReports)
	p.GET("/accounts/:accountId/reconcile-reports/:reportId", h.GetReconcileReport)
	p.DELETE("/accounts/:accountId/reconcile-reports/:reportId", h.DeleteReconcileReport)

	p.POST("/accounts/:accountId/assets", h.AddAccountAsset)
	p.GET("/accounts/:accountId/assets", h.ListAccountAssets)
	p.GET("/accounts/:accountId/assets/summary", h.GetAssetAccountSummary)
	p.GET("/accounts/:accountId/assets/trend", h.GetAssetAccountTrend)
	p.GET("/accounts/:accountId/assets/:assetId", h.GetAccountAsset)
	p.PUT("/accounts/:accountId/assets/:assetId", h.UpdateAccountAsset)
	p.DELETE("/accounts/:accountId/assets/:assetId", h.DeleteAccountAsset)
}

func (h *Handler) registerStoreAndSnapshotRoutes(p *gin.RouterGroup) {
	p.POST("/accounts/:accountId/stores", h.CreateAssetStore)
	p.GET("/accounts/:accountId/stores", h.ListAssetStores)
	p.GET("/accounts/:accountId/stores/summary", h.GetAssetAccountSummary)
	p.GET("/accounts/:accountId/stores/trend", h.GetAssetAccountTrend)
	p.GET("/accounts/:accountId/stores/:storeId", h.GetAssetStore)
	p.PUT("/accounts/:accountId/stores/:storeId", h.UpdateAssetStore)
	p.DELETE("/accounts/:accountId/stores/:storeId", h.DeleteAssetStore)
	p.GET("/accounts/:accountId/stores/:storeId/trend", h.GetAssetStoreTrend)

	p.POST("/accounts/:accountId/stores/:storeId/records", h.CreateAssetStoreRecord)
	p.GET("/accounts/:accountId/stores/:storeId/records", h.ListAssetStoreRecords)
	p.GET("/accounts/:accountId/stores/:storeId/records/:recordId", h.GetAssetStoreRecord)
	p.PUT("/accounts/:accountId/stores/:storeId/records/:recordId", h.UpdateAssetStoreRecord)
	p.DELETE("/accounts/:accountId/stores/:storeId/records/:recordId", h.DeleteAssetStoreRecord)

	p.POST("/accounts/:accountId/snapshots", h.CreateAccountSnapshot)
	p.GET("/accounts/:accountId/snapshots", h.ListAccountSnapshots)
	p.GET("/accounts/:accountId/snapshots/:snapshotId", h.GetAccountSnapshot)
	p.PUT("/accounts/:accountId/snapshots/:snapshotId", h.UpdateAccountSnapshot)
	p.DELETE("/accounts/:accountId/snapshots/:snapshotId", h.DeleteAccountSnapshot)

	p.POST("/accounts/:accountId/flows", h.CreateAccountSnapshotFlow)
	p.GET("/accounts/:accountId/flows", h.ListAccountSnapshotFlows)
	p.GET("/accounts/:accountId/flows/:flowId", h.GetAccountSnapshotFlow)
	p.PUT("/accounts/:accountId/flows/:flowId", h.UpdateAccountSnapshotFlow)
	p.DELETE("/accounts/:accountId/flows/:flowId", h.DeleteAccountSnapshotFlow)
}

func (h *Handler) registerLoanRoutes(p *gin.RouterGroup) {
	p.POST("/accounts/:accountId/loan-records", h.CreateLoanRecord)
	p.GET("/accounts/:accountId/loan-records", h.ListLoanRecords)
	p.GET("/accounts/:accountId/loan-records/:recordId", h.GetLoanRecord)
	p.PUT("/accounts/:accountId/loan-records/:recordId", h.UpdateLoanRecord)
	p.DELETE("/accounts/:accountId/loan-records/:recordId", h.DeleteLoanRecord)
}

func (h *Handler) registerAssetRoutes(p *gin.RouterGroup) {
	p.POST("/assets", h.CreateAsset)
	p.GET("/assets", h.ListAssets)
	p.GET("/assets/:assetId", h.GetAsset)
	p.PUT("/assets/:assetId", h.UpdateAsset)
	p.DELETE("/assets/:assetId", h.DeleteAsset)

	p.POST("/assets/:assetId/values", h.CreateAssetValue)
	p.GET("/assets/:assetId/values", h.ListAssetValues)
	p.GET("/assets/:assetId/values/:valueId", h.GetAssetValue)
	p.PUT("/assets/:assetId/values/:valueId", h.UpdateAssetValue)
	p.DELETE("/assets/:assetId/values/:valueId", h.DeleteAssetValue)
}

func (h *Handler) registerCategoryRoutes(p *gin.RouterGroup) {
	p.POST("/categories", h.CreateCategory)
	p.GET("/categories", h.ListCategories)
	p.GET("/categories/:categoryId", h.GetCategory)
	p.DELETE("/categories/:categoryId", h.DeleteCategory)
}

func (h *Handler) registerPerspectiveRoutes(p *gin.RouterGroup) {
	p.POST("/perspectives", h.CreatePerspective)
	p.GET("/perspectives", h.ListPerspectives)
	p.GET("/perspectives/:perspectiveId", h.GetPerspective)
	p.PUT("/perspectives/:perspectiveId", h.UpdatePerspective)
	p.DELETE("/perspectives/:perspectiveId", h.DeletePerspective)

	p.GET("/perspectives/:perspectiveId/settings", h.GetPerspectiveSettings)
	p.PUT("/perspectives/:perspectiveId/settings", h.UpdatePerspectiveSettings)

	p.GET("/perspectives/:perspectiveId/accounts", h.ListPerspectiveAccounts)
	p.POST("/perspectives/:perspectiveId/accounts", h.LinkPerspectiveAccount)
	p.DELETE("/perspectives/:perspectiveId/accounts/:accountId", h.UnlinkPerspectiveAccount)

	p.GET("/perspectives/:perspectiveId/recurring-transactions", h.ListPerspectiveRecurringTransactions)
	p.POST("/perspectives/:perspectiveId/recurring-transactions", h.LinkPerspectiveRecurringTransaction)
	p.DELETE("/perspectives/:perspectiveId/recurring-transactions/:recurringId", h.UnlinkPerspectiveRecurringTransaction)

	p.GET("/perspectives/:perspectiveId/access", h.ListPerspectiveAccess)
	p.GET("/perspectives/:perspectiveId/access/:userId", h.GetPerspectiveAccess)
	p.POST("/perspectives/:perspectiveId/access", h.GrantPerspectiveAccess)
	p.DELETE("/perspectives/:perspectiveId/access/:userId", h.RevokePerspectiveAccess)

	p.GET("/perspectives/:perspectiveId/view", h.GetPerspectiveView)
}

func (h *Handler) registerBudgetRoutes(p *gin.RouterGroup) {
	p.POST("/budgets", h.CreateBudget)
	p.GET("/budgets", h.ListBudgets)
	p.GET("/budgets/:budgetId", h.GetBudget)
	p.PUT("/budgets/:budgetId", h.UpdateBudget)
	p.DELETE("/budgets/:budgetId", h.DeleteBudget)
	p.POST("/budgets/:budgetId/entries", h.CreateBudgetLedgerEntry)
	p.GET("/budgets/:budgetId/entries", h.ListBudgetLedgerEntries)
	p.PUT("/budgets/:budgetId/entries/:entryId", h.UpdateBudgetLedgerEntry)
	p.DELETE("/budgets/:budgetId/entries/:entryId", h.DeleteBudgetLedgerEntry)
}

func (h *Handler) registerRecurringTransactionRoutes(p *gin.RouterGroup) {
	p.POST("/recurring-transactions", h.CreateRecurringTransaction)
	p.GET("/recurring-transactions", h.ListRecurringTransactions)
	p.GET("/recurring-transactions/reminders", h.ListRecurringReminders)
	p.GET("/recurring-transactions/:recurringId", h.GetRecurringTransaction)
	p.PUT("/recurring-transactions/:recurringId", h.UpdateRecurringTransaction)
	p.DELETE("/recurring-transactions/:recurringId", h.DeleteRecurringTransaction)
	p.POST("/recurring-transactions/:recurringId/apply", h.ApplyRecurringTransactionToAccount)
}
