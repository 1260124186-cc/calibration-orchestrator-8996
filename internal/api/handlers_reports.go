package api

import (
	"context"
	"net/http"
	"strings"
)

func (s *Server) reportRoute(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/v1/reports/campaigns/")
	id = strings.Trim(id, "/")
	if id == "" {
		writeError(w, http.StatusNotFound, "activity id is required")
		return
	}
	reportContext, releaseReport := context.WithCancel(r.Context())
	releaseReport()
	report, err := s.service.ReportWithContext(reportContext, id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}
