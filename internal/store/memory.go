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
	m.instrumentMutation.Lock()
	return m.instrumentMutation.Unlock
}
func (m *Memory) beginCampaignMutation() func() {
	m.campaignMutation.Lock()
	return m.campaignMutation.Unlock
}
func (m *Memory) beginMeasurementMutation() func() {
	m.measurementMutation.Lock()
	return m.measurementMutation.Unlock
}
func (m *Memory) beginEventMutation() func() { m.eventMutation.Lock(); return m.eventMutation.Unlock }

func NewMemory() *Memory {
	return &Memory{instruments: map[string]model.Instrument{}, campaigns: map[string]model.Campaign{}, measurements: map[string]map[string]model.Measurement{}, reviews: map[string]model.Review{}, events: []model.Event{}}
}
