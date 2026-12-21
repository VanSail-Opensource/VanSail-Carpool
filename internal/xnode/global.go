package xnode

import (
	"encoding/hex"
	"encoding/json"
	"net/url"
	"strings"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func DefaultGlobal() GlobalConfig {
	hours := 24
	policy := wire.DefaultAbusePolicy()
	return GlobalConfig{
		AutomaticWhitelist:      defaultAutomaticWhitelist(),
		FirewallDetection:       DefaultFirewallDetection(),
		GeodataIntervalHours:    &hours,
		SourceGeoIP:             SourceGeoIPConfig{Selectors: []string{"geoip:cn"}},
		BlockedDomains:          []string{},
		Providers:               map[string]wire.Provider{},
		Torrent:                 wire.TorrentPolicy{BanSeconds: 600},
		AdvancedFeaturesEnabled: true,
		AdvancedMinAccountDays:  30,
		AbusePolicy:             &policy,
	}
}

// DecodeGlobal reads saved global settings after the Settings facade decrypts
// them, transparently stripping retired activeIpLimit and telemetry cadence keys.
func DecodeGlobal(raw string) (GlobalConfig, error) {
	config := DefaultGlobal()
	if len(raw) > wire.MaxFrameBytes {
		return config, ErrInvalid
	}
	if strings.TrimSpace(raw) == "" {
		return config, nil
	}
	config.GeodataIntervalHours = nil
	var document map[string]json.RawMessage
	if json.Unmarshal([]byte(raw), &document) != nil {
		return config, ErrInvalid
	}
	delete(document, "firewallUnbanPrice")
	delete(document, "firewallExemptionHours")
	delete(document, "activeIpLimit")
	delete(document, "telemetry")
	clean, err := json.Marshal(document)
	if err != nil {
		return config, err
	}
	if err := wire.Decode(clean, &config); err != nil {
		return config, ErrInvalid
	}
	if config.AutomaticWhitelist == nil {
		config.AutomaticWhitelist = defaultAutomaticWhitelist()
	}
	if config.AdvancedMinAccountDays <= 0 {
		config.AdvancedMinAccountDays = 30
	}
	if config.AbusePolicy == nil {
		policy := wire.DefaultAbusePolicy()
		config.AbusePolicy = &policy
	}
	if err := ValidateGlobal(config); err != nil {
		return config, err
	}
	return config, nil
}

func ValidateGlobal(config GlobalConfig) error {
	if config.AutomaticWhitelist != nil && (config.AutomaticWhitelist.DurationHours < 1 || config.AutomaticWhitelist.DurationHours > 8760) {
		return ErrInvalid
	}
	if err := config.FirewallDetection.Apply(wire.FirewallPolicy{}).ValidateDetection(); err != nil {
		return ErrInvalid
	}
	if err := validateNativeGlobal(config); err != nil {
		return err
	}
	if config.ConnectionLimit < 0 || config.ConnectionLimit > 1000000 {
		return ErrInvalid
	}
	if config.EstablishedConnectionLimit < 0 || config.EstablishedConnectionLimit > 1000000 {
		return ErrInvalid
	}
	if config.BlockNewAfterSeconds < 0 || config.BlockNewAfterSeconds > 86400 {
		return ErrInvalid
	}
	if config.AdvancedMinAccountDays < 0 || config.AdvancedMinAccountDays > 3650 {
		return ErrInvalid
	}
	if config.AbusePolicy != nil {
		if err := config.AbusePolicy.Validate(); err != nil {
			return ErrInvalid
		}
	}
	if _, err := ParseBlockedPorts(config.BlockedPorts); err != nil {
		return err
	}
	for _, raw := range []string{config.GeoIPURL, config.GeoSiteURL, config.SpeedtestDownloadURL, config.SpeedtestUploadURL} {
		if raw != "" && !validHTTPS(raw) {
			return ErrInvalid
		}
	}
	for _, hash := range []string{config.GeoIPHash, config.GeoSiteHash} {
		if hash != "" {
			value, err := hex.DecodeString(hash)
			if err != nil || len(value) != 32 {
				return ErrInvalid
			}
		}
	}
	validation := wire.Config{Xray: json.RawMessage(`{"inbounds":[]}`), Users: []wire.User{}, Providers: config.Providers, Torrent: config.Torrent, Updates: config.Updates, AbusePolicy: config.AbusePolicy}
	if err := validation.Validate(); err != nil {
		return ErrInvalid
	}
	return nil
}

func validHTTPS(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil && u.Fragment == ""
}

func GlobalWire(config GlobalConfig, native map[string]any) ([]wire.PortRange, map[string]string, error) {
	ports, err := ParseBlockedPorts(config.BlockedPorts)
	if err != nil {
		return nil, nil, err
	}
	assets := []map[string]string{}
	hashes := map[string]string{}
	for _, asset := range []struct{ file, url, hash string }{{"geosite.dat", config.GeoSiteURL, config.GeoSiteHash}} {
		if asset.url != "" {
			assets = append(assets, map[string]string{"file": asset.file, "url": asset.url})
			if asset.hash != "" {
				hashes[asset.file] = asset.hash
			}
		}
	}
	if len(assets) > 0 {
		policy := map[string]any{"assets": assets}
		if config.GeodataIntervalHours != nil {
			policy["interval_hours"] = *config.GeodataIntervalHours
		} else if config.GeodataCron != "" {
			policy["cron"] = config.GeodataCron
		}
		native["geodata"] = policy
	} else {
		delete(native, "geodata")
	}
	return ports, hashes, nil
}
