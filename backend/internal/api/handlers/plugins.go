package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"rentflow/backend/internal/models"
)

func (h *Handler) ListPlugins(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.registry.Infos())
}

// ScrapeListings triggers one or more plugin scrapers for the given flow.
// Body: {"plugins": ["seloger", "pap"]} — omit or empty to run all.
func (h *Handler) ScrapeListings(w http.ResponseWriter, r *http.Request) {
	flowID, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}

	var body struct {
		Plugins []string `json:"plugins"`
	}
	// Body is optional
	json.NewDecoder(r.Body).Decode(&body) //nolint:errcheck

	constraints, err := h.repo.ListConstraints(flowID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Determine which plugins to run
	var pluginsToRun []string
	if len(body.Plugins) == 0 {
		for _, p := range h.registry.All() {
			pluginsToRun = append(pluginsToRun, p.Name())
		}
	} else {
		pluginsToRun = body.Plugins
	}

	var allListings []models.Listing
	ctx := context.Background()

	for _, name := range pluginsToRun {
		p, err := h.registry.Get(name)
		if err != nil {
			continue // unknown plugin, skip silently
		}
		scraped, err := p.Scrape(ctx, constraints)
		if err != nil {
			continue
		}
		for i := range scraped {
			scraped[i].FlowID = flowID
			scraped[i].Status = models.ListingStatusNew
		}
		allListings = append(allListings, scraped...)
	}

	if err := h.repo.BulkCreateListings(allListings); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"scraped":  len(allListings),
		"listings": allListings,
	})
}
