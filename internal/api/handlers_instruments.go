package api

import (
	"errors"
	"example.com/calibration-orchestrator/internal/service"
	"net/http"
)

func (s *Server) createInstrument(w http.ResponseWriter, r *http.Request) {
	var input service.RegisterInstrumentInput
	if err := decodeJSON(r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "invalid instrument payload")
		return
	}
	instrument, err := s.service.RegisterInstrument(input)
	if err != nil {
		status := http.StatusBadRequest
		if !errors.Is(err, service.ErrValidation) {
			status = http.StatusInternalServerError
		}
		writeError(w, status, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, instrument)
}
func (s *Server) listInstruments(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"instruments": s.service.ListInstruments()})
}
