package api

import (
	"errors"
	"example.com/calibration-orchestrator/internal/service"
	"net/http"
)

func (s *Server) captureMeasurement(w http.ResponseWriter, r *http.Request, id string) {
	var input service.CaptureMeasurementInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid measurement payload")
		return
	}
	if !s.service.BeginCaptureRequest(id) {
		writeError(w, http.StatusConflict, service.ErrCaptureInProgress.Error())
		return
	}
	measurement, campaign, err := s.service.CaptureMeasurement(id, input)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, service.ErrCaptureInProgress) {
			status = http.StatusConflict
		}
		if errors.Is(err, service.ErrMissingCampaign) {
			status = http.StatusNotFound
		}
		writeError(w, status, err.Error())
		return
	}
	if !campaign.IsCollecting() {
		s.service.FinishCaptureRequest(id)
	}
	writeJSON(w, http.StatusCreated, map[string]any{"measurement": measurement, "campaign": campaign})
}
func (s *Server) reviewCampaign(w http.ResponseWriter, r *http.Request, id string) {
	var input service.ReviewCampaignInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid review payload")
		return
	}
	campaign, review, err := s.service.ReviewCampaign(id, input)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, service.ErrMissingCampaign) {
			status = http.StatusNotFound
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"campaign": campaign, "review": review})
}
