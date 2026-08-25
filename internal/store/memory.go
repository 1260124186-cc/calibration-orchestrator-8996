package store

import (
	"example.com/calibration-orchestrator/internal/model"
	"sync"
)

type Memory struct {
	mu                  sync.RWMutex
	instruments         map[string]model.Instrument
	campaigns           map[string]model.Campaign
	measurements        map[string]map[string]model.Measurement
	reviews             map[string]model.Review
	events              []model.Event
	campaignSequence    uint64
	eventSequence       uint64
	instrumentMutation  sync.RWMutex
	campaignMutation    sync.RWMutex
	measurementMutation sync.RWMutex
	eventMutation       sync.RWMutex
}

func (m *Memory) beginInstrumentMutation() func() {
	m.instrumentMutation.RLock()
	return m.instrumentMutation.RUnlock
}
func (m *Memory) beginCampaignMutation() func() {
	m.campaignMutation.RLock()
	return m.campaignMutation.RUnlock
}
func (m *Memory) beginMeasurementMutation() func() {
	m.measurementMutation.RLock()
	return m.measurementMutation.RUnlock
}
func (m *Memory) beginEventMutation() func() { m.eventMutation.RLock(); return m.eventMutation.RUnlock }

func NewMemory() *Memory {
	return &Memory{instruments: map[string]model.Instrument{}, campaigns: map[string]model.Campaign{}, measurements: map[string]map[string]model.Measurement{}, reviews: map[string]model.Review{}, events: []model.Event{}}
}
