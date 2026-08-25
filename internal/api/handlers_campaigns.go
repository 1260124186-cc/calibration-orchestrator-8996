package api

import (
	"errors"
	"example.com/calibration-orchestrator/internal/service"
	"net/http"
)

func (s *Server) createCampaign(w http.ResponseWriter, r *http.Request) {
	var input service.StartCampaignInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid activity payload")
		return
	}
	campaign, err := s.service.StartCampaign(input)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, service.ErrMissingInstrument) {
			status = http.StatusNotFound
		}
		if errors.Is(err, service.ErrCampaignPublicationIncomplete) {
			status = http.StatusConflict
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, campaign)
}
func (s *Server) listCampaigns(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"campaigns": s.service.ListCampaigns(), "summary": s.service.Summary()})
}
func (s *Server) campaignRoutes(w http.ResponseWriter, r *http.Request) {
	if id, ok := campaignIDFromPath(r.URL.Path, "/measurements"); ok && r.Method == http.MethodPost {
		s.captureMeasurement(w, r, id)
		return
	}
	if id, ok := campaignIDFromPath(r.URL.Path, "/review"); ok && r.Method == http.MethodPost {
		s.reviewCampaign(w, r, id)
		return
	}
	if id, ok := campaignIDFromPath(r.URL.Path, ""); ok && r.Method == http.MethodGet {
		s.getCampaign(w, r, id)
		return
	}
	writeError(w, http.StatusNotFound, "route not found")
}
func (s *Server) getCampaign(w http.ResponseWriter, r *http.Request, id string) {
	campaign, err := s.service.GetCampaign(id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	measurements, _ := s.service.Measurements(id)
	writeJSON(w, http.StatusOK, map[string]any{"campaign": campaign, "measurements": measurements})
}
