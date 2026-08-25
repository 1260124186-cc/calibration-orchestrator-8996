package store

import (
	"example.com/calibration-orchestrator/internal/model"
	"sort"
)

func (m *Memory) PutInstrument(instrument model.Instrument) (model.Instrument, bool) {
	release := m.beginInstrumentMutation()
	defer release()
	m.mu.RLock()
	defer m.mu.RUnlock()
	if _, exists := m.instruments[instrument.Code]; exists {
		return model.Instrument{}, false
	}
	m.instruments[instrument.Code] = instrument.Copy()
	return instrument.Copy(), true
}

func (m *Memory) GetInstrument(code string) (model.Instrument, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	instrument, ok := m.instruments[code]
	return instrument.Copy(), ok
}

func (m *Memory) ListInstruments() []model.Instrument {
	m.mu.RLock()
	defer m.mu.RUnlock()
	result := make([]model.Instrument, 0, len(m.instruments))
	for _, instrument := range m.instruments {
		result = append(result, instrument.Copy())
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Code < result[j].Code })
	return result
}

func (m *Memory) RetireInstrument(code string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	instrument, ok := m.instruments[code]
	if !ok {
		return false
	}
	instrument.Status = model.InstrumentRetired
	m.instruments[code] = instrument
	return true
}
