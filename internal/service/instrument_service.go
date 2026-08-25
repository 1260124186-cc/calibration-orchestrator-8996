package service

import (
	"example.com/calibration-orchestrator/internal/catalog"
	"example.com/calibration-orchestrator/internal/model"
	"fmt"
	"strings"
)

type RegisterInstrumentInput struct {
	Code    string `json:"code"`
	Label   string `json:"label"`
	Site    string `json:"site"`
	Profile string `json:"profile"`
}

func (s *Service) RegisterInstrument(input RegisterInstrumentInput) (model.Instrument, error) {
	code := strings.ToUpper(strings.TrimSpace(input.Code))
	label := strings.TrimSpace(input.Label)
	site := strings.TrimSpace(input.Site)
	profile := strings.TrimSpace(input.Profile)
	if code == "" || label == "" || site == "" {
		return model.Instrument{}, fmt.Errorf("%w: code, label and site are required", ErrValidation)
	}
	if profile == "" {
		profile = "standard"
	}
	if _, ok := catalog.FindProfile(profile); !ok {
		return model.Instrument{}, fmt.Errorf("%w: unknown profile", ErrValidation)
	}
	now := s.now()
	instrument := model.Instrument{Code: code, Label: label, Site: site, Category: catalog.DefaultCategory(profile), Status: model.InstrumentActive, CreatedAt: now, UpdatedAt: now}
	created, ok := s.store.PutInstrument(instrument)
	if !ok {
		return model.Instrument{}, fmt.Errorf("%w: instrument %s already exists", ErrValidation, code)
	}
	_, _ = s.store.AppendEvent(model.Event{InstrumentCode: created.Code, Kind: model.EventInstrumentRegistered, Message: "instrument registered for calibration", OccurredAt: now})
	return created, nil
}

func (s *Service) ListInstruments() []model.Instrument { return s.store.ListInstruments() }
func (s *Service) RetireInstrument(code string) error {
	if !s.store.RetireInstrument(strings.ToUpper(strings.TrimSpace(code))) {
		return ErrMissingInstrument
	}
	return nil
}
