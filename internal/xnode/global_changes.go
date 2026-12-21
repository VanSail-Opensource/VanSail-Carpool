package xnode

import (
	"crypto/sha256"
	"encoding/json"
)

func globalRuntimeKey(config GlobalConfig) [32]byte {
	// Commerce and speedtest endpoint settings are not inputs to a serving native document.
	config.AutomaticWhitelist = nil
	config.SpeedtestDownloadURL = ""
	config.SpeedtestUploadURL = ""
	config.AdvancedFeaturesEnabled = false
	config.AdvancedMinAccountDays = 0
	raw, _ := json.Marshal(config)
	return sha256.Sum256(raw)
}

func globalPoliciesKey(config GlobalConfig) [32]byte {
	raw, _ := json.Marshal([]any{config.SourceGeoIP, config.BlockedDomains, config.GeoIPURL, config.GeoIPHash, config.GeoSiteURL, config.GeoSiteHash})
	return sha256.Sum256(raw)
}

func globalDocumentKey(config GlobalConfig) [32]byte {
	raw, _ := json.Marshal(config)
	return sha256.Sum256(raw)
}
