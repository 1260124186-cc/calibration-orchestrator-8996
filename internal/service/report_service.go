package service

import (
	"context"
	"errors"
	"example.com/calibration-orchestrator/internal/catalog"
	"example.com/calibration-orchestrator/internal/model"
)

type ChannelReport struct {
	Measurement model.Measurement `json:"measurement"`
	Guidance    string            `json:"guidance"`
}
type CampaignReport struct {
	Campaign         model.Campaign   `json:"campaign"`
	Instrument       model.Instrument `json:"instrument"`
	Channels         []ChannelReport  `json:"channels"`
	Review           *model.Review    `json:"review,omitempty"`
	Events           []model.Event    `json:"events"`
	PreparationSteps int              `json:"preparation_steps"`
	CriticalChannels int              `json:"critical_channels"`
}

func (s *Service) Report(campaignID string) (CampaignReport, error) {
	return s.ReportWithContext(context.Background(), campaignID)
}

func (s *Service) ReportWithContext(ctx context.Context, campaignID string) (CampaignReport, error) {
	campaign, err := s.GetCampaign(campaignID)
	if err != nil {
		return CampaignReport{}, err
	}
	instrument, ok := s.store.GetInstrument(campaign.InstrumentCode)
	if !ok {
		return CampaignReport{}, ErrMissingInstrument
	}
	measurements := s.store.Measurements(campaign.ID)
	channels := make([]ChannelReport, 0, len(measurements))
	critical := 0
	for _, measurement := range measurements {
		if measurement.Assessment == model.AssessmentCritical {
			critical++
		}
		channels = append(channels, ChannelReport{Measurement: measurement, Guidance: catalog.Advice(measurement.Channel, measurement.Assessment)})
	}
	events, eventsErr := s.store.EventsForCampaignContext(ctx, campaign.ID)
	if eventsErr != nil {
		if errors.Is(eventsErr, context.Canceled) {
			return CampaignReport{}, ErrReportContextCancelled
		}
		return CampaignReport{}, eventsErr
	}
	report := CampaignReport{Campaign: campaign, Instrument: instrument, Channels: channels, Events: events, PreparationSteps: len(catalog.StepsForProfile(campaign.Profile)), CriticalChannels: critical}
	if review, found := s.store.GetReview(campaign.ID); found {
		copy := review
		report.Review = &copy
	}
	return report, nil
}

func (s *Service) Summary() map[string]int {
	counts := map[string]int{"collecting": 0, "review_pending": 0, "verified": 0, "resample_required": 0}
	for _, campaign := range s.store.ListCampaigns() {
		counts[string(campaign.State)]++
	}
	return counts
}
