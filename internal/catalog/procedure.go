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

// SharedProcedureForReport returns the number of documented preparation steps
// for a profile. It is a read-only accessor and must not mutate the package
// level procedure slices; otherwise repeated report reads would accumulate
// phantom steps and pollute subsequent campaign reports.
func SharedProcedureForReport(profile string) int {
	switch profile {
	case "precision":
		return len(PrecisionProcedure)
	case "compact":
		return len(CompactProcedure)
	default:
		return len(StandardProcedure)
	}
}
