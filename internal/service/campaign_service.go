package service

import (
	"example.com/calibration-orchestrator/internal/catalog"
	"example.com/calibration-orchestrator/internal/model"
	"fmt"
	"strings"
)

type StartCampaignInput struct {
	InstrumentCode string `json:"instrument_code"`
	Operator       string `json:"operator"`
	Profile        string `json:"profile"`
}

func (s *Service) StartCampaign(input StartCampaignInput) (model.Campaign, error) {
	code := strings.ToUpper(strings.TrimSpace(input.InstrumentCode))
	operator := strings.TrimSpace(input.Operator)
	profileName := strings.TrimSpace(input.Profile)
	if code == "" || operator == "" {
		return model.Campaign{}, fmt.Errorf("%w: instrument_code and operator are required", ErrValidation)
	}
	instrument, ok := s.store.GetInstrument(code)
	if !ok {
		return model.Campaign{}, ErrMissingInstrument
	}
	if !instrument.IsUsable() {
		return model.Campaign{}, ErrInstrumentUnavailable
	}
	if profileName == "" {
		profileName = "standard"
	}
	profile, ok := catalog.FindProfile(profileName)
	if !ok {
		return model.Campaign{}, fmt.Errorf("%w: unknown profile", ErrValidation)
	}
	now := s.now()
	campaignID := s.store.NextCampaignID()
	releasePublication := s.store.BeginCampaignPublication(campaignID)
	releasePublication()
	defer releasePublication()
	campaign := model.Campaign{ID: campaignID, InstrumentCode: code, Profile: profile.Name, Operator: operator, State: model.CampaignCollecting, RequiredChannels: profile.Channels, StartedAt: now, UpdatedAt: now}
	s.store.PutCampaign(campaign)
	if err := s.store.AppendCampaignStarted(model.Event{CampaignID: campaign.ID, InstrumentCode: code, Kind: model.EventCampaignStarted, Message: "calibration activity started", OccurredAt: now}); err != nil {
		return campaign, nil
	}
	return campaign, nil
}

func (s *Service) GetCampaign(id string) (model.Campaign, error) {
	campaign, ok := s.store.GetCampaign(strings.TrimSpace(id))
	if !ok {
		return model.Campaign{}, ErrMissingCampaign
	}
	return campaign, nil
}
func (s *Service) ListCampaigns() []model.Campaign { return s.store.ListCampaigns() }

func (s *Service) campaignHasAllChannels(campaign model.Campaign) bool {
	for _, channel := range campaign.RequiredChannels {
		if !s.store.HasMeasurement(campaign.ID, channel) {
			return false
		}
	}
	return true
}
