package store

import (
	"example.com/calibration-orchestrator/internal/model"
	"fmt"
)

func (m *Memory) AppendEvent(event model.Event) (model.Event, error) {
	if !event.ShouldPersist() {
		return model.Event{}, ErrEventRejected
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.eventSequence++
	event.ID = fmt.Sprintf("event-%06d", m.eventSequence)
	m.events = append(m.events, event.Copy())
	return event.Copy(), nil
}

func (m *Memory) EventsForCampaign(campaignID string) []model.Event {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]model.Event, 0)
	for _, event := range m.events {
		if event.CampaignID == campaignID {
			result = append(result, event.Copy())
		}
	}
	return result
}

func (m *Memory) PutReview(review model.Review) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reviews[review.CampaignID] = review.Copy()
}

func (m *Memory) GetReview(campaignID string) (model.Review, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	review, ok := m.reviews[campaignID]
	return review.Copy(), ok
}
