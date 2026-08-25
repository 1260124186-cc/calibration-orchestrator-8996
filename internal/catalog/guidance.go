package catalog

import "example.com/calibration-orchestrator/internal/model"

type Guidance struct {
	Channel       string
	NominalNote   string
	AttentionNote string
	CriticalNote  string
}

var GuidanceByChannel = map[string]Guidance{
	"thermal":   {Channel: "thermal", NominalNote: "热稳定性在目标范围内", AttentionNote: "建议观察热漂移", CriticalNote: "应暂停复核并检查散热部件"},
	"vibration": {Channel: "vibration", NominalNote: "机械振动处于可接受范围", AttentionNote: "建议检查安装紧固件", CriticalNote: "应检查支撑结构和隔振装置"},
	"optical":   {Channel: "optical", NominalNote: "光学响应保持标称水平", AttentionNote: "建议清洁光路并重采", CriticalNote: "应检查光学组件与探测器"},
	"alignment": {Channel: "alignment", NominalNote: "对准偏差满足精度要求", AttentionNote: "建议重新核对基准点", CriticalNote: "应重新执行机械对准"},
}

func Advice(channel string, assessment model.Assessment) string {
	guide, ok := GuidanceByChannel[channel]
	if !ok {
		return "通道没有配置维护建议"
	}
	switch assessment {
	case model.AssessmentNominal:
		return guide.NominalNote
	case model.AssessmentAttention:
		return guide.AttentionNote
	default:
		return guide.CriticalNote
	}
}
