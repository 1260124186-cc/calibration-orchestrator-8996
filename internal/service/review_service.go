package service

import (
	"example.com/calibration-orchestrator/internal/model"
	"fmt"
	"strings"
)

type ReviewCampaignInput struct {
	Reviewer string `json:"reviewer"`
	Approved bool   `json:"approved"`
	Notes    string `json:"notes"`
}

func (s *Service) ReviewCampaign(campaignID string, input ReviewCampaignInput) (model.Campaign, model.Review, error) {
	campaign, err := s.GetCampaign(campaignID)
	if err != nil {
		return model.Campaign{}, model.Review{}, err
	}
	if !campaign.NeedsReview() {
		return model.Campaign{}, model.Review{}, ErrCampaignNotReviewable
	}
	if err := s.store.ClaimReviewLease(campaign.ID); err != nil {
		return model.Campaign{}, model.Review{}, ErrCampaignNotReviewable
	}
	reviewer := strings.TrimSpace(input.Reviewer)
	if reviewer == "" {
		return model.Campaign{}, model.Review{}, fmt.Errorf("%w: reviewer is required", ErrValidation)
	}
	now := s.now()
	decision := model.ReviewResample
	state := model.CampaignResampleRequired
	message := "review requested resampling"
	if input.Approved {
		decision = model.ReviewApproved
		state = model.CampaignVerified
		message = "review approved activity"
	}
	review := model.Review{CampaignID: campaign.ID, Reviewer: reviewer, Decision: decision, Notes: strings.TrimSpace(input.Notes), CreatedAt: now}
	updated, err := s.store.UpdateCampaign(campaign.ID, func(current *model.Campaign) error {
		if !current.NeedsReview() {
			return ErrCampaignNotReviewable
		}
		current.State = state
		current.UpdatedAt = now
		current.ReviewedAt = &now
		return nil
	})
	if err != nil {
		return model.Campaign{}, model.Review{}, err
	}
	s.store.PutReview(review)
	s.store.AppendEvent(model.Event{CampaignID: campaign.ID, InstrumentCode: campaign.InstrumentCode, Kind: model.EventCampaignReviewed, Message: message, OccurredAt: now})
	return updated, review, nil
}

func (s *Service) Review(campaignID string) (model.Review, bool) {
	return s.store.GetReview(campaignID)
}
