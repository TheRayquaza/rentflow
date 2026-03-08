package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"rentflow/backend/internal/models"
)

func (h *Handler) ListListings(w http.ResponseWriter, r *http.Request) {
	flowID, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}
	listings, err := h.repo.ListListings(flowID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, listings)
}

func (h *Handler) CreateListing(w http.ResponseWriter, r *http.Request) {
	flowID, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}
	var l models.Listing
	if err := json.NewDecoder(r.Body).Decode(&l); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	l.FlowID = flowID
	if err := h.repo.CreateListing(&l); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, l)
}

func (h *Handler) UpdateListing(w http.ResponseWriter, r *http.Request) {
	flowID, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}
	lID, err := parseUintParam(r, "listingID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid listing ID")
		return
	}
	existing, err := h.repo.GetListing(lID)
	if err != nil {
		writeError(w, http.StatusNotFound, "listing not found")
		return
	}
	if err := json.NewDecoder(r.Body).Decode(existing); err != nil {
		writeError(w, http.StatusBadRequest, "invalid body")
		return
	}
	existing.ID = lID
	existing.FlowID = flowID
	if err := h.repo.UpdateListing(existing); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, existing)
}

func (h *Handler) DeleteListing(w http.ResponseWriter, r *http.Request) {
	lID, err := parseUintParam(r, "listingID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid listing ID")
		return
	}
	if err := h.repo.DeleteListing(lID); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ReviewListings runs AI review on all "new" listings in the flow.
func (h *Handler) ReviewListings(w http.ResponseWriter, r *http.Request) {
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

	listings, err := h.repo.GetNewListings(flowID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	reviewed := make([]models.Listing, 0, len(listings))
	for _, l := range listings {
		result, err := h.agent.ReviewListing(context.Background(), &l, constraints)
		if err != nil {
			continue
		}
		l.AIScore = result.Score
		l.AIReview = result.Review
		if pros, err := json.Marshal(result.Pros); err == nil {
			l.AIPros = string(pros)
		}
		if cons, err := json.Marshal(result.Cons); err == nil {
			l.AICons = string(cons)
		}
		l.Status = models.ListingStatusReviewed
		if err := h.repo.UpdateListing(&l); err == nil {
			reviewed = append(reviewed, l)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"reviewed": len(reviewed),
		"listings": reviewed,
	})
}

// ReviewListing runs AI review on a single listing.
func (h *Handler) ReviewListing(w http.ResponseWriter, r *http.Request) {
	flowID, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}
	lID, err := parseUintParam(r, "listingID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid listing ID")
		return
	}

	constraints, err := h.repo.ListConstraints(flowID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	l, err := h.repo.GetListing(lID)
	if err != nil {
		writeError(w, http.StatusNotFound, "listing not found")
		return
	}

	result, err := h.agent.ReviewListing(context.Background(), l, constraints)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	l.AIScore = result.Score
	l.AIReview = result.Review
	if pros, err := json.Marshal(result.Pros); err == nil {
		l.AIPros = string(pros)
	}
	if cons, err := json.Marshal(result.Cons); err == nil {
		l.AICons = string(cons)
	}
	l.Status = models.ListingStatusReviewed

	if err := h.repo.UpdateListing(l); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, l)
}
