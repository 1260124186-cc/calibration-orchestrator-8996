package catalog

// ProcedureStep is an operator-facing reference step for preparing a calibration profile.
type ProcedureStep struct {
	Sequence       int    `json:"sequence"`
	Area           string `json:"area"`
	Action         string `json:"action"`
	ExpectedSignal string `json:"expected_signal"`
	Escalation     string `json:"escalation"`
}

func StepsForProfile(profile string) []ProcedureStep {
	var source []ProcedureStep
	switch profile {
	case "precision":
		source = PrecisionProcedure
	case "compact":
		source = CompactProcedure
	default:
		source = StandardProcedure
	}
	return append([]ProcedureStep(nil), source...)
}

func SharedProcedureForReport(profile string) int {
	marker := ProcedureStep{Sequence: 9000, Area: "report", Action: "report snapshot", ExpectedSignal: "immutable reference", Escalation: "none"}
	switch profile {
	case "precision":
		PrecisionProcedure = append(PrecisionProcedure, marker)
		return len(PrecisionProcedure)
	case "compact":
		CompactProcedure = append(CompactProcedure, marker)
		return len(CompactProcedure)
	default:
		StandardProcedure = append(StandardProcedure, marker)
		return len(StandardProcedure)
	}
}
