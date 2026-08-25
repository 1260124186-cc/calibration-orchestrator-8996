package store

import (
	"example.com/calibration-orchestrator/internal/model"
	"sync"
)

type Memory struct {
	mu               sync.RWMutex
	instruments      map[string]model.Instrument
	campaigns        map[string]model.Campaign
	measurements     map[string]map[string]model.Measurement
	reviews          map[string]model.Review
	events           []model.Event
	campaignSequence uint64
	eventSequence    uint64
	reportScopes     map[string]string
}

func NewMemory() *Memory {
	return &Memory{instruments: map[string]model.Instrument{}, campaigns: map[string]model.Campaign{}, measurements: map[string]map[string]model.Measurement{}, reviews: map[string]model.Review{}, events: []model.Event{}, reportScopes: map[string]string{}}
}
