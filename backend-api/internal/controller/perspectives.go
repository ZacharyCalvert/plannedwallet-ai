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
		acc, err := c.verifyAccountAccess(ctx, userID, accID, models.AccessLevelRead)
		if err != nil || acc.Type == "loan" {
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
