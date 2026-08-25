package model

import "time"

type InstrumentStatus string

const (
	InstrumentActive  InstrumentStatus = "active"
	InstrumentRetired InstrumentStatus = "retired"
)

type Instrument struct {
	Code      string           `json:"code"`
	Label     string           `json:"label"`
	Site      string           `json:"site"`
	Category  string           `json:"category"`
	Status    InstrumentStatus `json:"status"`
	CreatedAt time.Time        `json:"created_at"`
	UpdatedAt time.Time        `json:"updated_at"`
}

func (i Instrument) IsUsable() bool { return i.Status == InstrumentActive }

func (i Instrument) Copy() Instrument { return i }
