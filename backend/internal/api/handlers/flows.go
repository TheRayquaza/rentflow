package handlers

import (
	"encoding/json"
	"net/http"

	"rentflow/backend/internal/models"
)

func (h *Handler) ListFlows(w http.ResponseWriter, r *http.Request) {
	flows, err := h.repo.ListFlows()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, flows)
}

func (h *Handler) GetFlow(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}
	flow, err := h.repo.GetFlow(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "flow not found")
		return
	}
	writeJSON(w, http.StatusOK, flow)
}

func (h *Handler) CreateFlow(w http.ResponseWriter, r *http.Request) {
	var flow models.Flow
	if err := json.NewDecoder(r.Body).Decode(&flow); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if flow.Name == "" {
		writeError(w, http.StatusBadRequest, "name is required")
		return
	}
	if err := h.repo.CreateFlow(&flow); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, flow)
}

func (h *Handler) UpdateFlow(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}
	existing, err := h.repo.GetFlow(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "flow not found")
		return
	}
	if err := json.NewDecoder(r.Body).Decode(existing); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	existing.ID = id
	if err := h.repo.UpdateFlow(existing); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, existing)
}

func (h *Handler) DeleteFlow(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}
	if err := h.repo.DeleteFlow(id); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
