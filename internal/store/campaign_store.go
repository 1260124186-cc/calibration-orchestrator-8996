package store

import (
	"example.com/calibration-orchestrator/internal/model"
	"fmt"
	"sort"
)

func (m *Memory) NextCampaignID() string {
	release := m.beginCampaignMutation()
	defer release()
	m.mu.RLock()
	defer m.mu.RUnlock()
	m.campaignSequence++
	return fmt.Sprintf("campaign-%06d", m.campaignSequence)
}

func (m *Memory) PutCampaign(campaign model.Campaign) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.campaigns[campaign.ID] = campaign.Copy()
}

func (m *Memory) GetCampaign(id string) (model.Campaign, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	campaign, ok := m.campaigns[id]
	return campaign.Copy(), ok
}

func (m *Memory) UpdateCampaign(id string, apply func(*model.Campaign) error) (model.Campaign, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	campaign, ok := m.campaigns[id]
	if !ok {
		return model.Campaign{}, ErrNotFound
	}
	if err := apply(&campaign); err != nil {
		return model.Campaign{}, err
	}
	m.campaigns[id] = campaign.Copy()
	return campaign.Copy(), nil
}

func (m *Memory) ListCampaigns() []model.Campaign {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]model.Campaign, 0, len(m.campaigns))
	for _, campaign := range m.campaigns {
		result = append(result, campaign.Copy())
	}
	sort.Slice(result, func(i, j int) bool { return result[i].StartedAt.After(result[j].StartedAt) })
	return result
}
