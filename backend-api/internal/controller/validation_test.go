package controller

import (
	"testing"
	"time"

	"github.com/plannedwallet/internal/auth"
	"github.com/plannedwallet/internal/repository"
)

func TestValidateRequiredISODate(t *testing.T) {
	if err := validateRequiredISODate("2026-04-15", "MISSING", "req", "INVALID", "bad"); err != nil {
		t.Fatalf("expected valid date, got %v", err)
	}
	err := validateRequiredISODate("   ", "MISSING", "req", "INVALID", "bad")
	appErr, ok := err.(*AppError)
	if !ok || appErr.Code != "MISSING" {
		t.Fatalf("expected MISSING AppError, got %v", err)
	}
	err = validateRequiredISODate("04/15/2026", "MISSING", "req", "INVALID", "bad")
	appErr, ok = err.(*AppError)
	if !ok || appErr.Code != "INVALID" {
		t.Fatalf("expected INVALID AppError, got %v", err)
	}
}

func TestValidateDefaultedAndOptionalISODate(t *testing.T) {
	fixed := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	got, err := validateDefaultedISODate("", fixed, "INVALID", "bad")
	if err != nil || got != "2026-06-01" {
		t.Fatalf("expected defaulted 2026-06-01, got %q err=%v", got, err)
	}
	empty := "  "
	opt, err := validateOptionalISODate(&empty, "INVALID", "bad")
	if err != nil || opt != nil {
		t.Fatalf("expected nil for empty optional date, got %v err=%v", opt, err)
	}
	valid := " 2026-07-04 "
	opt, err = validateOptionalISODate(&valid, "INVALID", "bad")
	if err != nil || opt == nil || *opt != "2026-07-04" {
		t.Fatalf("expected trimmed 2026-07-04, got %v err=%v", opt, err)
	}
}

func TestControllerInjectableClock(t *testing.T) {
	ctrl := NewController(repository.NewMemoryRepository(), auth.NewService("test-secret", 3600))
	fixed := time.Date(2026, 8, 15, 9, 30, 0, 0, time.FixedZone("CST", -6*3600))
	ctrl.SetClock(func() time.Time { return fixed })

	got := ctrl.nowUTC()
	want := fixed.UTC()
	if !got.Equal(want) {
		t.Fatalf("expected %v, got %v", want, got)
	}

	ctrl.SetClock(nil)
	if time.Since(ctrl.nowUTC()) > 5*time.Second {
		t.Fatalf("expected SetClock(nil) to restore real clock")
	}
}
