package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"rentflow/backend/internal/ai"
	"rentflow/backend/internal/plugins/registry"
	"rentflow/backend/internal/storage"
)

// Handler holds all dependencies injected at startup.
type Handler struct {
	repo     *storage.Repository
	registry *registry.Registry
	agent    *ai.Agent
}

func New(repo *storage.Repository, reg *registry.Registry, agent *ai.Agent) *Handler {
	return &Handler{
		repo:     repo,
		registry: reg,
		agent:    agent,
	}
}

// writeJSON encodes v as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) //nolint:errcheck
}

// writeError sends a JSON error body.
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// parseUintParam extracts a named URL parameter as uint.
func parseUintParam(r *http.Request, param string) (uint, error) {
	s := chi.URLParam(r, param)
	v, err := strconv.ParseUint(s, 10, 64)
	return uint(v), err
}
