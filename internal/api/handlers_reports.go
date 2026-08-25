package api

import (
	"example.com/calibration-orchestrator/internal/catalog"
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
	_ = catalog.SharedProcedureForReport("standard")
	report, err := s.service.Report(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, report)
}
