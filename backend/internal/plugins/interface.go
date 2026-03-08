package plugins

import (
	"context"

	"rentflow/backend/internal/models"
)

// Plugin defines the interface every scraper must implement.
// Add new sources by implementing this interface and registering in main.go.
type Plugin interface {
	// Name returns the unique, lowercase identifier (e.g. "seloger").
	Name() string

	// Description returns a human-readable label.
	Description() string

	// Scrape fetches listings matching the given constraints.
	// It should return as many relevant results as possible, without pre-filtering —
	// the AI agent will score and filter them.
	Scrape(ctx context.Context, constraints []models.Constraint) ([]models.Listing, error)

	// BuildSearchURL returns a browser-ready search URL based on constraints.
	// Useful for manual verification and linking in reports.
	BuildSearchURL(constraints []models.Constraint) string
}

// Info is a serialisable summary of a plugin, used by the /api/plugins endpoint.
type Info struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}
