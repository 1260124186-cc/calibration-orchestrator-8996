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
	captureLeases    map[string]bool
	requestLeases    map[string]bool
}

func NewMemory() *Memory {
	return &Memory{instruments: map[string]model.Instrument{}, campaigns: map[string]model.Campaign{}, measurements: map[string]map[string]model.Measurement{}, reviews: map[string]model.Review{}, events: []model.Event{}, captureLeases: map[string]bool{}, requestLeases: map[string]bool{}}
}
