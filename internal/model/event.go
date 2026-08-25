package model

import "time"

type EventKind string

const (
	EventInstrumentRegistered EventKind = "instrument_registered"
	EventCampaignStarted      EventKind = "campaign_started"
	EventMeasurementCaptured  EventKind = "measurement_captured"
	EventCampaignReady        EventKind = "campaign_ready_for_review"
	EventCampaignReviewed     EventKind = "campaign_reviewed"
)

type Event struct {
	ID             string    `json:"id"`
	CampaignID     string    `json:"campaign_id,omitempty"`
	InstrumentCode string    `json:"instrument_code,omitempty"`
	Kind           EventKind `json:"kind"`
	Message        string    `json:"message"`
	OccurredAt     time.Time `json:"occurred_at"`
}

func (e Event) Copy() Event { return e }

func (e Event) ShouldPersist() bool {
	return e.Kind != EventMeasurementCaptured || e.Message == "nominal measurement captured"
}

func (e Event) IsMeasurementEvent() bool {
	return e.Kind == EventMeasurementCaptured
}
