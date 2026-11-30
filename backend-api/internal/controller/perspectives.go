package controller

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/plannedwallet/internal/models"
	"github.com/plannedwallet/internal/repository"
	"github.com/plannedwallet/internal/trace"
)

var (
	ErrPerspectiveNotFound  = NewAppError(http.StatusNotFound, "PERSPECTIVE_NOT_FOUND", "Perspective not found.")
	ErrAccountAlreadyLinked = NewAppError(http.StatusConflict, "ACCOUNT_ALREADY_LINKED", "Account is already linked to perspective.")
	ErrAccountNotLinked     = NewAppError(http.StatusNotFound, "ACCOUNT_NOT_LINKED", "Account is not linked to perspective.")
)

func (c *Controller) verifyAccountAccess(ctx context.Context, userID, accountID string, minLevel models.AccessLevel) (*models.Account, error) {
	acc, err := c.repo.GetAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to retrieve account.")
	}
	if acc.AdminID == userID {
		return acc, nil
	}
	access, err := c.repo.GetAccountAccess(ctx, accountID, userID)
	if err != nil || access == nil {
		return nil, ErrAccountNotFound
	}
	if !checkAccessLevel(access.AccessLevel, minLevel) {
		return nil, NewAppError(http.StatusForbidden, "FORBIDDEN", "Insufficient permissions for account.")
	}
	return acc, nil
}

func (c *Controller) verifyPerspectiveAccess(ctx context.Context, userID, perspectiveID string, minLevel models.AccessLevel) (*models.Perspective, models.AccessLevel, error) {
	p, err := c.repo.GetPerspectiveByID(ctx, perspectiveID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, "", ErrPerspectiveNotFound
		}
		return nil, "", NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get perspective.")
	}
	if p.UserID == userID {
		return p, models.AccessLevelAdmin, nil
	}
	access, err := c.repo.GetPerspectiveAccess(ctx, perspectiveID, userID)
	if err != nil || access == nil {
		return nil, "", ErrPerspectiveNotFound
	}
	if !checkAccessLevel(access.AccessLevel, minLevel) {
		return nil, "", NewAppError(http.StatusForbidden, "FORBIDDEN", "Insufficient permissions for perspective.")
	}
	return p, access.AccessLevel, nil
}

func applyBoolPtr(dst, src *bool) {
	if src != nil {
		*dst = *src
	}
}

func sanitizeSettingsForUser(s *models.PerspectiveSettings, isOwner bool) *models.PerspectiveSettings {
	if s == nil || isOwner {
		return s
	}
	copied := *s
	copied.ShowEarmarks = false
	return &copied
}

func defaultPerspectiveSettings(perspectiveID string, now time.Time, in *models.PerspectiveSettingsInput) *models.PerspectiveSettings {
	s := &models.PerspectiveSettings{
		ID:                         uuid.New().String(),
		PerspectiveID:              perspectiveID,
		ShowFinancialTrend:         true,
		ShowCategories:             false,
		ShowEarmarks:               false,
		CalculateAverageDailySpend: false,
		TrackRuinedDate:            false,
		CreatedAt:                  now,
		UpdatedAt:                  now,
	}
	if in == nil {
		return s
	}
	applyBoolPtr(&s.ShowFinancialTrend, in.ShowFinancialTrend)
	applyBoolPtr(&s.ShowCategories, in.ShowCategories)
	applyBoolPtr(&s.ShowEarmarks, in.ShowEarmarks)
	applyBoolPtr(&s.CalculateAverageDailySpend, in.CalculateAverageDailySpend)
	applyBoolPtr(&s.TrackRuinedDate, in.TrackRuinedDate)
	s.CustomDailySpend = in.CustomDailySpend
	return s
}

func (c *Controller) linkInitialAccounts(ctx context.Context, userID, pID string, accIDs []string, now time.Time) {
	for _, accID := range accIDs {
		accID = strings.TrimSpace(accID)
		if accID == "" {
			continue
		}
		if _, err := c.verifyAccountAccess(ctx, userID, accID, models.AccessLevelRead); err != nil {
			continue
		}
		pa := &models.PerspectiveAccount{
			ID:            uuid.New().String(),
			PerspectiveID: pID,
			AccountID:     accID,
			CreatedAt:     now,
		}
		_ = c.repo.AddPerspectiveAccount(ctx, pa)
	}
}

func validatePerspectiveCreateIDs(req models.PerspectiveCreateRequest) error {
	if err := validateUUIDSlice(req.AccountIDs, "account_ids"); err != nil {
		return err
	}
	return validateUUIDSlice(req.RecurringTransactionIDs, "recurring_transaction_ids")
}

// CreatePerspective creates a new perspective, default settings, and initial linked accounts.
func (c *Controller) CreatePerspective(ctx context.Context, userID string, req models.PerspectiveCreateRequest) (*models.PerspectiveResponse, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, NewAppError(http.StatusBadRequest, "MISSING_NAME", "Perspective name is required.")
	}
	if err := validatePerspectiveCreateIDs(req); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	p := &models.Perspective{
		ID:          uuid.New().String(),
		UserID:      userID,
		Name:        name,
		Description: strings.TrimSpace(req.Description),
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := c.repo.CreatePerspective(ctx, p); err != nil {
		trace.LogError(ctx, err, "Failed to create perspective")
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to create perspective.")
	}
	settings := defaultPerspectiveSettings(p.ID, now, req.Settings)
	_ = c.repo.UpsertPerspectiveSettings(ctx, settings)
	c.linkInitialAccounts(ctx, userID, p.ID, req.AccountIDs, now)
	c.linkInitialRecurringTransactions(ctx, userID, p.ID, req.RecurringTransactionIDs, now)

	linked, _ := c.repo.ListPerspectiveAccountIDs(ctx, p.ID)
	linkedRecurring, _ := c.repo.ListPerspectiveRecurringTransactionIDs(ctx, p.ID)
	return &models.PerspectiveResponse{
		ID:                      p.ID,
		UserID:                  p.UserID,
		Name:                    p.Name,
		Description:             p.Description,
		AccessLevel:             models.AccessLevelAdmin,
		Settings:                settings,
		AccountIDs:              linked,
		RecurringTransactionIDs: linkedRecurring,
		CreatedAt:               p.CreatedAt,
		UpdatedAt:               p.UpdatedAt,
	}, nil
}

func (c *Controller) visiblePerspectiveAccountIDs(ctx context.Context, p *models.Perspective, viewerID string) []string {
	linkedIDs, _ := c.repo.ListPerspectiveAccountIDs(ctx, p.ID)
	visible := make([]string, 0, len(linkedIDs))
	for _, accID := range linkedIDs {
		acc, err := c.repo.GetAccountByID(ctx, accID)
		if err == nil && c.canViewPerspectiveAccount(ctx, p, viewerID, acc) {
			visible = append(visible, acc.ID)
		}
	}
	return visible
}

// ListPerspectives returns all perspectives accessible by the user.
func (c *Controller) ListPerspectives(ctx context.Context, userID string) ([]*models.PerspectiveResponse, error) {
	list, err := c.repo.ListPerspectivesByUserID(ctx, userID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list perspectives.")
	}
	var res []*models.PerspectiveResponse
	for _, p := range list {
		lvl := models.AccessLevelAdmin
		if p.UserID != userID {
			acc, _ := c.repo.GetPerspectiveAccess(ctx, p.ID, userID)
			if acc != nil {
				lvl = acc.AccessLevel
			}
		}
		settings, _ := c.repo.GetPerspectiveSettings(ctx, p.ID)
		settings = sanitizeSettingsForUser(settings, p.UserID == userID)
		accIDs := c.visiblePerspectiveAccountIDs(ctx, p, userID)
		recIDs, _ := c.repo.ListPerspectiveRecurringTransactionIDs(ctx, p.ID)
		res = append(res, &models.PerspectiveResponse{
			ID:                      p.ID,
			UserID:                  p.UserID,
			Name:                    p.Name,
			Description:             p.Description,
			AccessLevel:             lvl,
			Settings:                settings,
			AccountIDs:              accIDs,
			RecurringTransactionIDs: recIDs,
			CreatedAt:               p.CreatedAt,
			UpdatedAt:               p.UpdatedAt,
		})
	}
	return res, nil
}

// GetPerspective retrieves a single perspective if user has access.
func (c *Controller) GetPerspective(ctx context.Context, userID, perspectiveID string) (*models.PerspectiveResponse, error) {
	p, lvl, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelRead)
	if err != nil {
		return nil, err
	}
	settings, _ := c.repo.GetPerspectiveSettings(ctx, p.ID)
	settings = sanitizeSettingsForUser(settings, p.UserID == userID)
	accIDs := c.visiblePerspectiveAccountIDs(ctx, p, userID)
	recIDs, _ := c.repo.ListPerspectiveRecurringTransactionIDs(ctx, p.ID)
	return &models.PerspectiveResponse{
		ID:                      p.ID,
		UserID:                  p.UserID,
		Name:                    p.Name,
		Description:             p.Description,
		AccessLevel:             lvl,
		Settings:                settings,
		AccountIDs:              accIDs,
		RecurringTransactionIDs: recIDs,
		CreatedAt:               p.CreatedAt,
		UpdatedAt:               p.UpdatedAt,
	}, nil
}

// UpdatePerspective updates a perspective name and description.
func (c *Controller) UpdatePerspective(ctx context.Context, userID, perspectiveID string, req models.PerspectiveUpdateRequest) (*models.PerspectiveResponse, error) {
	p, lvl, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelEdit)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return nil, NewAppError(http.StatusBadRequest, "MISSING_NAME", "Perspective name cannot be empty.")
	}
	p.Name = name
	p.Description = strings.TrimSpace(req.Description)
	p.UpdatedAt = time.Now().UTC()
	if err := c.repo.UpdatePerspective(ctx, p); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update perspective.")
	}
	settings, _ := c.repo.GetPerspectiveSettings(ctx, p.ID)
	settings = sanitizeSettingsForUser(settings, p.UserID == userID)
	accIDs := c.visiblePerspectiveAccountIDs(ctx, p, userID)
	return &models.PerspectiveResponse{
		ID:          p.ID,
		UserID:      p.UserID,
		Name:        p.Name,
		Description: p.Description,
		AccessLevel: lvl,
		Settings:    settings,
		AccountIDs:  accIDs,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}, nil
}

// DeletePerspective deletes a perspective. Requires admin access.
func (c *Controller) DeletePerspective(ctx context.Context, userID, perspectiveID string) error {
	p, lvl, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelAdmin)
	if err != nil {
		return err
	}
	if p.UserID != userID && lvl != models.AccessLevelAdmin {
		return NewAppError(http.StatusForbidden, "FORBIDDEN", "Only admin can delete perspective.")
	}
	if err := c.repo.DeletePerspective(ctx, perspectiveID); err != nil {
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to delete perspective.")
	}
	return nil
}

// GetPerspectiveSettings retrieves settings for a perspective.
func (c *Controller) GetPerspectiveSettings(ctx context.Context, userID, perspectiveID string) (*models.PerspectiveSettings, error) {
	p, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelRead)
	if err != nil {
		return nil, err
	}
	s, err := c.repo.GetPerspectiveSettings(ctx, perspectiveID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			now := time.Now().UTC()
			s = defaultPerspectiveSettings(perspectiveID, now, nil)
			_ = c.repo.UpsertPerspectiveSettings(ctx, s)
			return sanitizeSettingsForUser(s, p.UserID == userID), nil
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get settings.")
	}
	return sanitizeSettingsForUser(s, p.UserID == userID), nil
}

func applySettingsInput(s *models.PerspectiveSettings, in models.PerspectiveSettingsInput, now time.Time) {
	applyBoolPtr(&s.ShowFinancialTrend, in.ShowFinancialTrend)
	applyBoolPtr(&s.ShowCategories, in.ShowCategories)
	applyBoolPtr(&s.ShowEarmarks, in.ShowEarmarks)
	applyBoolPtr(&s.CalculateAverageDailySpend, in.CalculateAverageDailySpend)
	applyBoolPtr(&s.TrackRuinedDate, in.TrackRuinedDate)
	if in.CustomDailySpend != nil {
		s.CustomDailySpend = in.CustomDailySpend
	}
	s.UpdatedAt = now
}

// UpdatePerspectiveSettings updates settings for a perspective. Requires edit access.
func (c *Controller) UpdatePerspectiveSettings(ctx context.Context, userID, perspectiveID string, in models.PerspectiveSettingsInput) (*models.PerspectiveSettings, error) {
	p, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelEdit)
	if err != nil {
		return nil, err
	}
	isOwner := p.UserID == userID
	if !isOwner {
		in.ShowEarmarks = nil
	}
	now := time.Now().UTC()
	s, err := c.repo.GetPerspectiveSettings(ctx, perspectiveID)
	if err != nil {
		s = defaultPerspectiveSettings(perspectiveID, now, &in)
	} else {
		applySettingsInput(s, in, now)
	}
	if err := c.repo.UpsertPerspectiveSettings(ctx, s); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to update settings.")
	}
	return sanitizeSettingsForUser(s, isOwner), nil
}

func (c *Controller) canViewPerspectiveAccount(ctx context.Context, p *models.Perspective, viewerID string, acc *models.Account) bool {
	if !c.userHasAccountAccess(ctx, acc, p.UserID) {
		return false
	}
	if viewerID == p.UserID || acc.AdminID == p.UserID {
		return true
	}
	return c.userHasAccountAccess(ctx, acc, viewerID)
}

// ListPerspectiveAccounts returns the full account details linked to a perspective.
func (c *Controller) ListPerspectiveAccounts(ctx context.Context, userID, perspectiveID string) ([]*models.AccountResponse, error) {
	p, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelRead)
	if err != nil {
		return nil, err
	}
	accIDs, err := c.repo.ListPerspectiveAccountIDs(ctx, perspectiveID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list accounts.")
	}
	var res []*models.AccountResponse
	for _, accID := range accIDs {
		acc, err := c.repo.GetAccountByID(ctx, accID)
		if err == nil && c.canViewPerspectiveAccount(ctx, p, userID, acc) {
			res = append(res, toAccountResponse(acc))
		}
	}
	return res, nil
}

// LinkPerspectiveAccount links an account to a perspective. Requires edit access on perspective and read on account.
func (c *Controller) LinkPerspectiveAccount(ctx context.Context, userID, perspectiveID, accountID string) error {
	if err := validateUUID(accountID, "account_id"); err != nil {
		return err
	}
	if _, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelEdit); err != nil {
		return err
	}
	if _, err := c.verifyAccountAccess(ctx, userID, accountID, models.AccessLevelRead); err != nil {
		return err
	}
	pa := &models.PerspectiveAccount{
		ID:            uuid.New().String(),
		PerspectiveID: perspectiveID,
		AccountID:     accountID,
		CreatedAt:     time.Now().UTC(),
	}
	if err := c.repo.AddPerspectiveAccount(ctx, pa); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return ErrAccountAlreadyLinked
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to link account.")
	}
	return nil
}

// UnlinkPerspectiveAccount removes an account from a perspective. Requires edit access.
func (c *Controller) UnlinkPerspectiveAccount(ctx context.Context, userID, perspectiveID, accountID string) error {
	if _, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelEdit); err != nil {
		return err
	}
	if err := c.repo.RemovePerspectiveAccount(ctx, perspectiveID, accountID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return ErrAccountNotLinked
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to unlink account.")
	}
	return nil
}

func (c *Controller) linkInitialRecurringTransactions(ctx context.Context, userID, pID string, recIDs []string, now time.Time) {
	for _, recID := range recIDs {
		recID = strings.TrimSpace(recID)
		if recID == "" {
			continue
		}
		rt, err := c.repo.GetRecurringTransactionByID(ctx, userID, recID)
		if err != nil || rt.UserID != userID {
			continue
		}
		link := &models.PerspectiveRecurringTransaction{
			ID:                     uuid.New().String(),
			PerspectiveID:          pID,
			RecurringTransactionID: recID,
			CreatedAt:              now,
		}
		_ = c.repo.AddPerspectiveRecurringTransaction(ctx, link)
	}
}

// ListPerspectiveRecurringTransactions returns the recurring transactions (bills/income) linked to a perspective.
func (c *Controller) ListPerspectiveRecurringTransactions(ctx context.Context, userID, perspectiveID string) ([]*models.RecurringTransactionResponse, error) {
	p, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelRead)
	if err != nil {
		return nil, err
	}
	recIDs, err := c.repo.ListPerspectiveRecurringTransactionIDs(ctx, perspectiveID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list recurring transactions.")
	}
	now := time.Now().UTC()
	res := make([]*models.RecurringTransactionResponse, 0, len(recIDs))
	for _, recID := range recIDs {
		rt, err := c.repo.GetRecurringTransactionByID(ctx, p.UserID, recID)
		if err == nil {
			item := toRecurringTransactionResponse(rt, now)
			res = append(res, &item)
		}
	}
	if p.UserID != userID {
		stripRecurringEarmarkFields(res)
	}
	return res, nil
}

// LinkPerspectiveRecurringTransaction links a user-owned recurring transaction (bill/income) to a perspective.
func (c *Controller) LinkPerspectiveRecurringTransaction(ctx context.Context, userID, perspectiveID, recurringID string) error {
	if err := validateUUID(recurringID, "recurring_transaction_id"); err != nil {
		return err
	}
	p, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelEdit)
	if err != nil {
		return err
	}
	if p.UserID != userID {
		return NewAppError(http.StatusForbidden, "FORBIDDEN", "Only the perspective owner can link recurring transactions.")
	}
	rt, err := c.repo.GetRecurringTransactionByID(ctx, userID, recurringID)
	if err != nil || rt.UserID != userID {
		return NewAppError(http.StatusNotFound, "RECURRING_TRANSACTION_NOT_FOUND", "Recurring transaction not found.")
	}
	link := &models.PerspectiveRecurringTransaction{
		ID:                     uuid.New().String(),
		PerspectiveID:          perspectiveID,
		RecurringTransactionID: recurringID,
		CreatedAt:              time.Now().UTC(),
	}
	if err := c.repo.AddPerspectiveRecurringTransaction(ctx, link); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return NewAppError(http.StatusConflict, "ALREADY_LINKED", "Recurring transaction is already linked to this perspective.")
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to link recurring transaction.")
	}
	return nil
}

// UnlinkPerspectiveRecurringTransaction removes a recurring transaction from a perspective. Requires edit access.
func (c *Controller) UnlinkPerspectiveRecurringTransaction(ctx context.Context, userID, perspectiveID, recurringID string) error {
	if _, _, err := c.verifyPerspectiveAccess(ctx, userID, perspectiveID, models.AccessLevelEdit); err != nil {
		return err
	}
	if err := c.repo.RemovePerspectiveRecurringTransaction(ctx, perspectiveID, recurringID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return NewAppError(http.StatusNotFound, "NOT_LINKED", "Recurring transaction is not linked to this perspective.")
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to unlink recurring transaction.")
	}
	return nil
}

// GrantPerspectiveAccess shares or updates access to a perspective. Requires admin access.
func (c *Controller) GrantPerspectiveAccess(ctx context.Context, adminUserID, perspectiveID, targetUserID string, level models.AccessLevel) (*models.PerspectiveAccessResponse, error) {
	if !models.ValidAccessLevels[level] {
		return nil, NewAppError(http.StatusBadRequest, "INVALID_ACCESS_LEVEL", "Access level must be read, edit, or admin.")
	}
	if err := validateUUID(targetUserID, "user_id"); err != nil {
		return nil, err
	}
	p, lvl, err := c.verifyPerspectiveAccess(ctx, adminUserID, perspectiveID, models.AccessLevelAdmin)
	if err != nil {
		return nil, err
	}
	if p.UserID != adminUserID && lvl != models.AccessLevelAdmin {
		return nil, NewAppError(http.StatusForbidden, "FORBIDDEN", "Only admin can grant access.")
	}
	if _, err := c.repo.GetUserByID(ctx, targetUserID); err != nil {
		return nil, NewAppError(http.StatusNotFound, "USER_NOT_FOUND", "Target user not found.")
	}
	now := time.Now().UTC()
	access := &models.PerspectiveAccess{
		ID:            uuid.New().String(),
		PerspectiveID: perspectiveID,
		UserID:        targetUserID,
		AccessLevel:   level,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := c.repo.GrantPerspectiveAccess(ctx, access); err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to grant access.")
	}
	return &models.PerspectiveAccessResponse{
		ID:            access.ID,
		PerspectiveID: access.PerspectiveID,
		UserID:        access.UserID,
		AccessLevel:   access.AccessLevel,
		CreatedAt:     access.CreatedAt,
		UpdatedAt:     access.UpdatedAt,
	}, nil
}

// GetPerspectiveAccess retrieves access level for a specific user on a perspective.
func (c *Controller) GetPerspectiveAccess(ctx context.Context, reqUserID, perspectiveID, targetUserID string) (*models.PerspectiveAccessResponse, error) {
	if _, _, err := c.verifyPerspectiveAccess(ctx, reqUserID, perspectiveID, models.AccessLevelRead); err != nil {
		return nil, err
	}
	access, err := c.repo.GetPerspectiveAccess(ctx, perspectiveID, targetUserID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, NewAppError(http.StatusNotFound, "ACCESS_NOT_FOUND", "Access grant not found.")
		}
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to get access.")
	}
	return &models.PerspectiveAccessResponse{
		ID:            access.ID,
		PerspectiveID: access.PerspectiveID,
		UserID:        access.UserID,
		AccessLevel:   access.AccessLevel,
		CreatedAt:     access.CreatedAt,
		UpdatedAt:     access.UpdatedAt,
	}, nil
}

// ListPerspectiveAccess lists all access grants on a perspective. Requires admin access.
func (c *Controller) ListPerspectiveAccess(ctx context.Context, reqUserID, perspectiveID string) ([]*models.PerspectiveAccessResponse, error) {
	if _, _, err := c.verifyPerspectiveAccess(ctx, reqUserID, perspectiveID, models.AccessLevelAdmin); err != nil {
		return nil, err
	}
	list, err := c.repo.ListPerspectiveAccess(ctx, perspectiveID)
	if err != nil {
		return nil, NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to list access.")
	}
	var res []*models.PerspectiveAccessResponse
	for _, a := range list {
		res = append(res, &models.PerspectiveAccessResponse{
			ID:            a.ID,
			PerspectiveID: a.PerspectiveID,
			UserID:        a.UserID,
			AccessLevel:   a.AccessLevel,
			CreatedAt:     a.CreatedAt,
			UpdatedAt:     a.UpdatedAt,
		})
	}
	return res, nil
}

// RevokePerspectiveAccess revokes access from a user. Requires admin access.
func (c *Controller) RevokePerspectiveAccess(ctx context.Context, adminUserID, perspectiveID, targetUserID string) error {
	p, lvl, err := c.verifyPerspectiveAccess(ctx, adminUserID, perspectiveID, models.AccessLevelAdmin)
	if err != nil {
		return err
	}
	if p.UserID != adminUserID && lvl != models.AccessLevelAdmin {
		return NewAppError(http.StatusForbidden, "FORBIDDEN", "Only admin can revoke access.")
	}
	if p.UserID == targetUserID {
		return NewAppError(http.StatusBadRequest, "CANNOT_REVOKE_OWNER", "Cannot revoke owner access.")
	}
	if err := c.repo.RevokePerspectiveAccess(ctx, perspectiveID, targetUserID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return NewAppError(http.StatusNotFound, "ACCESS_NOT_FOUND", "Access grant not found.")
		}
		return NewAppError(http.StatusInternalServerError, "INTERNAL_ERROR", "Failed to revoke access.")
	}
	return nil
}
