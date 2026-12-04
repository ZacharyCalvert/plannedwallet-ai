package models

import (
	"time"
)

var ValidAccountTypes = map[string]bool{
	"checking":    true,
	"savings":     true,
	"credit card": true,
	"credit_card": true,
	"asset":       true,
	"assets":      true,
	"snapshot":    true,
	"loan":        true,
}

// ErrorResponse represents standardized API error responses.
type ErrorResponse struct {
	Error     string    `json:"error"`
	Message   string    `json:"message"`
	Timestamp time.Time `json:"timestamp"`
}

// FeaturesResponse represents active feature flags enabled on the backend.
type FeaturesResponse struct {
	Features []string `json:"features"`
}

// VersionResponse represents build provenance metadata stamped into the binary at compile time.
type VersionResponse struct {
	GitHubRun string `json:"github_run"`
	BuildDate string `json:"build_date"`
	GitSHA    string `json:"git_sha"`
	Tag       string `json:"tag"`
}
