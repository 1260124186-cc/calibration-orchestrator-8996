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

func (m *Memory) ClaimCaptureLease(campaignID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.captureLeases[campaignID] { return false }
	m.captureLeases[campaignID] = true
	return true
}
func (m *Memory) ReleaseCaptureLease(campaignID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.captureLeases, campaignID)
}
func (m *Memory) ClaimRequestLease(campaignID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.requestLeases[campaignID] { return false }
	m.requestLeases[campaignID] = true
	return true
}
func (m *Memory) ReleaseRequestLease(campaignID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.requestLeases, campaignID)
}
