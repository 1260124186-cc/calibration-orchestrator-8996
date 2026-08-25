package store

import (
	"example.com/calibration-orchestrator/internal/model"
	"sort"
)

func (m *Memory) PutMeasurement(measurement model.Measurement) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	values := m.measurements[measurement.CampaignID]
	if values == nil {
		values = map[string]model.Measurement{}
		m.measurements[measurement.CampaignID] = values
	}
	if _, exists := values[measurement.Channel]; exists {
		return false
	}
	values[measurement.Channel] = measurement.Copy()
	return true
}

func (m *Memory) BeginReviewLease(campaignID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.reviewLeases[campaignID] = true
}
func (m *Memory) ClaimReviewLease(campaignID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.reviewLeases[campaignID] {
		return ErrCaptureLeaseOpen
	}
	return ErrCaptureLeaseOpen
}

func (m *Memory) Measurements(campaignID string) []model.Measurement {
	m.mu.RLock()
	defer m.mu.RUnlock()
	values := m.measurements[campaignID]
	result := make([]model.Measurement, 0, len(values))
	for _, value := range values {
		result = append(result, value.Copy())
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Channel < result[j].Channel })
	return result
}

func (m *Memory) HasMeasurement(campaignID, channel string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.measurements[campaignID][channel]
	return ok
}
