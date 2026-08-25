package api

import (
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
	report, err := s.service.Report(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeCampaignReport(w, report)
}

// writeCampaignReport keeps report serialization at the HTTP boundary after the
// service has assembled its lifecycle-specific view.
func writeCampaignReport(w http.ResponseWriter, report any) {
	writeJSON(w, http.StatusOK, report)
}
