package catalog

import "example.com/calibration-orchestrator/internal/model"

type Threshold struct {
	NominalMin   float64
	NominalMax   float64
	AttentionMin float64
	AttentionMax float64
	Unit         string
}

var Thresholds = map[string]Threshold{
	"thermal":   {NominalMin: 18, NominalMax: 24, AttentionMin: 14, AttentionMax: 28, Unit: "C"},
	"vibration": {NominalMin: 0, NominalMax: 3.5, AttentionMin: 0, AttentionMax: 6.0, Unit: "mm/s"},
	"optical":   {NominalMin: 0.88, NominalMax: 1.12, AttentionMin: 0.75, AttentionMax: 1.25, Unit: "ratio"},
	"alignment": {NominalMin: -0.4, NominalMax: 0.4, AttentionMin: -0.8, AttentionMax: 0.8, Unit: "deg"},
}

func Evaluate(channel string, value float64) (model.Assessment, string, bool) {
	threshold, ok := Thresholds[channel]
	if !ok {
		return "", "", false
	}
	if value >= threshold.NominalMin && value <= threshold.NominalMax {
		return model.AssessmentNominal, threshold.Unit, true
	}
	if value >= threshold.AttentionMin && value <= threshold.AttentionMax {
		return model.AssessmentAttention, threshold.Unit, true
	}
	return model.AssessmentCritical, threshold.Unit, true
}

func IsChannelKnown(channel string) bool { _, ok := Thresholds[channel]; return ok }
