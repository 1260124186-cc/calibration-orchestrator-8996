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
	publishing       map[string]bool
	published        map[string]bool
}

func NewMemory() *Memory {
	return &Memory{instruments: map[string]model.Instrument{}, campaigns: map[string]model.Campaign{}, measurements: map[string]map[string]model.Measurement{}, reviews: map[string]model.Review{}, events: []model.Event{}, publishing: map[string]bool{}, published: map[string]bool{}}
}
