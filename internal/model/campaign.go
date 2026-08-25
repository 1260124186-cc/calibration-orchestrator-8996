package model

import "time"

type CampaignState string

const (
	CampaignCollecting       CampaignState = "collecting"
	CampaignReviewPending    CampaignState = "review_pending"
	CampaignVerified         CampaignState = "verified"
	CampaignResampleRequired CampaignState = "resample_required"
)

type Campaign struct {
	ID               string        `json:"id"`
	InstrumentCode   string        `json:"instrument_code"`
	Profile          string        `json:"profile"`
	Operator         string        `json:"operator"`
	State            CampaignState `json:"state"`
	RequiredChannels []string      `json:"required_channels"`
	StartedAt        time.Time     `json:"started_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
	ReviewedAt       *time.Time    `json:"reviewed_at,omitempty"`
}

func (c Campaign) Copy() Campaign {
	c.RequiredChannels = append([]string(nil), c.RequiredChannels...)
	return c
}

func (c Campaign) IsCollecting() bool {
	return c.State == CampaignCollecting || c.State == CampaignResampleRequired
}

func (c Campaign) NeedsReview() bool { return c.State == CampaignReviewPending }

// NeedsReportReviewSnapshot reports whether the report should include a final review snapshot.
// A pending activity is intentionally treated as having started its review window here.
func (c Campaign) NeedsReportReviewSnapshot() bool {
	return c.NeedsReview() || c.ReviewedAt != nil
}
