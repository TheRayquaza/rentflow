package handlers

import (
	"encoding/json"
	"net/http"

	"rentflow/backend/internal/models"
)

func (h *Handler) ListConstraints(w http.ResponseWriter, r *http.Request) {
	flowID, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}
	constraints, err := h.repo.ListConstraints(flowID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, constraints)
}

func (h *Handler) CreateConstraint(w http.ResponseWriter, r *http.Request) {
	flowID, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}
	var c models.Constraint
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	c.FlowID = flowID
	if c.Weight == 0 {
		c.Weight = 1
	}
	if err := h.repo.CreateConstraint(&c); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

func (h *Handler) UpdateConstraint(w http.ResponseWriter, r *http.Request) {
	flowID, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}
	cID, err := parseUintParam(r, "constraintID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid constraint ID")
		return
	}
	var c models.Constraint
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	c.ID = cID
	c.FlowID = flowID
	if err := h.repo.UpdateConstraint(&c); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (h *Handler) DeleteConstraint(w http.ResponseWriter, r *http.Request) {
	cID, err := parseUintParam(r, "constraintID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid constraint ID")
		return
	}
	if err := h.repo.DeleteConstraint(cID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
