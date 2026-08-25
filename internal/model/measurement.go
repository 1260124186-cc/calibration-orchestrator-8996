package model

import "time"

type Assessment string

const (
	AssessmentNominal   Assessment = "nominal"
	AssessmentAttention Assessment = "attention"
	AssessmentCritical  Assessment = "critical"
)

type Measurement struct {
	CampaignID string     `json:"campaign_id"`
	Channel    string     `json:"channel"`
	Value      float64    `json:"value"`
	Unit       string     `json:"unit"`
	Assessment Assessment `json:"assessment"`
	ObservedAt time.Time  `json:"observed_at"`
	CapturedBy string     `json:"captured_by"`
}

func (m Measurement) Copy() Measurement { return m }
