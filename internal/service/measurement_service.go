package service

import (
	"errors"
	"example.com/calibration-orchestrator/internal/catalog"
	"example.com/calibration-orchestrator/internal/model"
	"fmt"
	"math"
	"strings"
	"time"
)

type CaptureMeasurementInput struct {
	Channel    string    `json:"channel"`
	Value      float64   `json:"value"`
	ObservedAt time.Time `json:"observed_at"`
	CapturedBy string    `json:"captured_by"`
}

func (s *Service) CaptureMeasurement(campaignID string, input CaptureMeasurementInput) (model.Measurement, model.Campaign, error) {
	campaign, err := s.GetCampaign(campaignID)
	if err != nil {
		return model.Measurement{}, model.Campaign{}, err
	}
	if !campaign.IsCollecting() {
		return model.Measurement{}, model.Campaign{}, ErrCampaignNotCollecting
	}
	channel := strings.TrimSpace(input.Channel)
	if !catalog.IsChannelKnown(channel) {
		return model.Measurement{}, model.Campaign{}, ErrUnknownChannel
	}
	allowed := false
	for _, required := range campaign.RequiredChannels {
		if required == channel {
			allowed = true
			break
		}
	}
	if !allowed {
		return model.Measurement{}, model.Campaign{}, ErrUnknownChannel
	}
	if math.IsNaN(input.Value) || math.IsInf(input.Value, 0) {
		return model.Measurement{}, model.Campaign{}, fmt.Errorf("%w: value must be finite", ErrValidation)
	}
	assessment, unit, _ := catalog.Evaluate(channel, input.Value)
	observed := input.ObservedAt.UTC()
	if observed.IsZero() {
		observed = s.now()
	}
	capturedBy := strings.TrimSpace(input.CapturedBy)
	if capturedBy == "" {
		capturedBy = campaign.Operator
	}
	measurement := model.Measurement{CampaignID: campaign.ID, Channel: channel, Value: input.Value, Unit: unit, Assessment: assessment, ObservedAt: observed, CapturedBy: capturedBy}
	if !s.store.PutMeasurement(measurement) {
		return model.Measurement{}, model.Campaign{}, ErrDuplicateMeasurement
	}
	now := s.now()
	s.store.AppendEvent(model.Event{CampaignID: campaign.ID, InstrumentCode: campaign.InstrumentCode, Kind: model.EventMeasurementCaptured, Message: fmt.Sprintf("%s channel captured as %s", channel, assessment), OccurredAt: now})
	if s.campaignHasAllChannels(campaign) {
		updated, updateErr := s.store.UpdateCampaign(campaign.ID, func(current *model.Campaign) error {
			if !current.IsCollecting() {
				return ErrCampaignNotCollecting
			}
			current.State = model.CampaignReviewPending
			current.UpdatedAt = now
			return nil
		})
		if updateErr != nil {
			if errors.Is(updateErr, ErrCampaignNotCollecting) {
				// Another concurrent capture already transitioned the campaign to
				// review pending. The measurement was saved and its event recorded,
				// so this is not a failure for the caller.
				updated, _ = s.store.GetCampaign(campaign.ID)
				return measurement, updated, nil
			}
			return model.Measurement{}, model.Campaign{}, updateErr
		}
		campaign = updated
		s.store.AppendEvent(model.Event{CampaignID: campaign.ID, InstrumentCode: campaign.InstrumentCode, Kind: model.EventCampaignReady, Message: "all required channels captured", OccurredAt: now})
	}
	return measurement, campaign, nil
}

func (s *Service) Measurements(campaignID string) ([]model.Measurement, error) {
	if _, err := s.GetCampaign(campaignID); err != nil {
		return nil, err
	}
	return s.store.Measurements(campaignID), nil
}
