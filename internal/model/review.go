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
