package handlers

import (
	"fmt"
	"net/http"
	"time"

	"rentflow/backend/internal/reports"
)

// DownloadReport generates and streams an Excel report for a flow.
func (h *Handler) DownloadReport(w http.ResponseWriter, r *http.Request) {
	flowID, err := parseUintParam(r, "flowID")
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid flow ID")
		return
	}

	flow, err := h.repo.GetFlow(flowID)
	if err != nil {
		writeError(w, http.StatusNotFound, "flow not found")
		return
	}

	listings, err := h.repo.ListListings(flowID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	f, err := reports.GenerateFlowReport(flow, listings)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("report generation: %s", err))
		return
	}
	defer f.Close()

	filename := fmt.Sprintf("rentflow_%s_%s.xlsx",
		sanitizeFilename(flow.Name),
		time.Now().Format("20060102_150405"),
	)

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))

	if err := f.Write(w); err != nil {
		// Headers already sent — can't send error JSON
		return
	}
}

func sanitizeFilename(name string) string {
	out := make([]byte, 0, len(name))
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' {
			out = append(out, c)
		} else if c == ' ' {
			out = append(out, '_')
		}
	}
	if len(out) == 0 {
		return "flow"
	}
	return string(out)
}
