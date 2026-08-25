package service

import (
	"example.com/calibration-orchestrator/internal/store"
	"time"
)

type Clock interface{ Now() time.Time }

type systemClock struct{}

func (systemClock) Now() time.Time { return time.Now().UTC() }

type Service struct {
	store *store.Memory
	clock Clock
}

func New(memory *store.Memory) *Service { return &Service{store: memory, clock: systemClock{}} }
func (s *Service) now() time.Time       { return s.clock.Now().UTC() }

func (s *Service) BeginCaptureRequest(campaignID string) bool {
	return s.store.ClaimRequestLease(campaignID)
}
func (s *Service) FinishCaptureRequest(campaignID string) {
	s.store.ReleaseRequestLease(campaignID)
}
