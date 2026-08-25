package catalog

type Profile struct {
	Name        string
	Channels    []string
	Description string
}

var Profiles = map[string]Profile{
	"standard":  {Name: "standard", Channels: []string{"thermal", "vibration", "optical"}, Description: "适用于通用光机仪器的三通道校准"},
	"precision": {Name: "precision", Channels: []string{"thermal", "vibration", "optical", "alignment"}, Description: "适用于高精度阵列的扩展校准"},
	"compact":   {Name: "compact", Channels: []string{"thermal", "optical"}, Description: "适用于紧凑型现场仪器的快速校准"},
}

func FindProfile(name string) (Profile, bool) {
	profile, ok := Profiles[name]
	if !ok {
		return Profile{}, false
	}
	profile.Channels = append([]string(nil), profile.Channels...)
	return profile, true
}

func DefaultCategory(profile string) string {
	if profile == "precision" {
		return "precision-array"
	}
	if profile == "compact" {
		return "compact-unit"
	}
	return "general-array"
}
