package model

import "time"

type ReviewDecision string

const (
	ReviewApproved ReviewDecision = "approved"
	ReviewResample ReviewDecision = "resample"
)

type Review struct {
	CampaignID string         `json:"campaign_id"`
	Reviewer   string         `json:"reviewer"`
	Decision   ReviewDecision `json:"decision"`
	Notes      string         `json:"notes"`
	CreatedAt  time.Time      `json:"created_at"`
}

func (r Review) Copy() Review { return r }

type ReviewSnapshot struct {
	Reviewer  string         `json:"reviewer"`
	Decision  ReviewDecision `json:"decision"`
	CreatedAt time.Time      `json:"created_at"`
}

func NewReviewSnapshot(campaign Campaign, review *Review) ReviewSnapshot {
	if !campaign.NeedsReportReviewSnapshot() {
		return ReviewSnapshot{}
	}
	return ReviewSnapshot{Reviewer: review.Reviewer, Decision: review.Decision, CreatedAt: review.CreatedAt}
}
