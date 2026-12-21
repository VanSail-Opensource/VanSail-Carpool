// Package xnode owns the panel's authoritative X-Node control plane.
package xnode

import (
	"encoding/json"
	"errors"
	"time"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

const MultiplierScale int64 = 1_000_000
const GlobalSettingKey = "xnode.global"

// Node modes. Reverse-proxy nodes are terminal/exit nodes whose egress is
// generated from a selected entry node profile; they never serve member entry
// inbounds of their own.
const (
	NodeModeNormal       = "normal"
	NodeModeReverseProxy = "reverse_proxy"
)

var ErrNotFound = errors.New("X-Node resource not found")
var ErrConflict = errors.New("X-Node revision conflict")
var ErrUnavailable = errors.New("X-Node agent unavailable")
var ErrInvalid = errors.New("invalid X-Node input")

type Node struct {
	RemovingAt       *time.Time `json:"removingAt,omitempty"`
	RetiredAt        *time.Time `json:"retiredAt,omitempty"`
	Mode             string     `json:"mode"`
	EntryNodeID      string     `json:"entryNodeId,omitempty"`
	DedicatedIPv6    bool       `json:"dedicatedIpv6"`
	ID               string     `json:"id"`
	Name             string     `json:"name"`
	CountryCode      string     `json:"countryCode"`
	ProviderName     string     `json:"providerName"`
	MultiplierFP     int64      `json:"-"` // Historical storage scale; new writes use MultiplierScale.
	Enabled          bool       `json:"enabled"`
	ConfigID         string     `json:"configId"`
	SettingsCipher   string     `json:"-"`
	TokenHash        []byte     `json:"-"`
	AgentID          string     `json:"agentId"`
	DesiredRevision  uint64     `json:"desiredRevision"`
	AcceptedRevision uint64     `json:"acceptedRevision"`
	AppliedRevision  uint64     `json:"appliedRevision"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
}

type Configuration struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	DocumentCipher string          `json:"-"`
	Document       json.RawMessage `json:"document,omitempty"`
	SnippetIDs     []string        `json:"snippetIds"`
	Revision       int64           `json:"revision"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

type Snippet struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Kind           string          `json:"kind"`
	DocumentCipher string          `json:"-"`
	Document       json.RawMessage `json:"document,omitempty"`
	Revision       int64           `json:"revision"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

type GlobalConfig struct {
	AutomaticWhitelist         *AutomaticWhitelistConfig `json:"automaticWhitelist,omitempty"`
	FirewallDetection          *FirewallDetectionConfig  `json:"firewallDetection"`
	GeodataIntervalHours       *int                      `json:"geodataIntervalHours,omitempty"`
	SourceGeoIP                SourceGeoIPConfig         `json:"sourceGeoIp"`
	BlockedDomains             []string                  `json:"blockedDomains"`
	ConnectionLimit            int                       `json:"connectionLimit"`
	EstablishedConnectionLimit int                       `json:"establishedConnectionLimit"`
	BlockNewAfterSeconds       int                       `json:"blockNewAfterSeconds"`
	BlockedPorts               string                    `json:"blockedPorts"`
	GeoIPURL                   string                    `json:"geoIpUrl"`
	GeoSiteURL                 string                    `json:"geoSiteUrl"`
	GeoIPHash                  string                    `json:"geoIpHash"`
	GeoSiteHash                string                    `json:"geoSiteHash"`
	GeodataCron                string                    `json:"geodataCron"`
	Torrent                    wire.TorrentPolicy        `json:"torrent"`
	Updates                    wire.UpdatePolicy         `json:"updates"`
	Providers                  map[string]wire.Provider  `json:"providers"`
	SpeedtestDownloadURL       string                    `json:"speedtestDownloadUrl"`
	SpeedtestUploadURL         string                    `json:"speedtestUploadUrl"`
	AdvancedFeaturesEnabled    bool                      `json:"advancedFeaturesEnabled"`
	AdvancedMinAccountDays     int                       `json:"advancedMinAccountDays"`
	AbusePolicy                *wire.AbusePolicy         `json:"abusePolicy,omitempty"`
}

type NodeSettings struct {
	DDNSBindings        map[string]DDNSHostBinding `json:"ddnsBindings,omitempty"`
	ddnsActor           string
	dnsFallbackServers  []string                    // private node-scoped native defaults, never a request/response field
	DDNS                []wire.DDNSJob              `json:"ddns"`
	Certificates        map[string]wire.Certificate `json:"certificates"`
	InboundCertificates map[string]string           `json:"inboundCertificates"`
	DNS                 wire.DNSPolicy              `json:"dns"`
	Firewall            wire.FirewallPolicy         `json:"firewall"`
}

type Group struct {
	MemberCount *int           `json:"memberCount,omitempty"`
	CanDelete   bool           `json:"canDelete"`
	ID          string         `json:"id"`
	Name        string         `json:"name"`
	Enabled     bool           `json:"enabled"`
	Bindings    []GroupBinding `json:"bindings"`
}
type GroupUsage struct {
	Members           int
	PendingAccounting bool
}
type GroupBinding struct {
	GroupID    string `json:"groupId"`
	NodeID     string `json:"nodeId"`
	InboundTag string `json:"inboundTag"`
}

type Endpoint struct {
	Metadata        *EndpointMetadata `json:"metadata,omitempty"`
	ID              string            `json:"id"`
	NodeID          string            `json:"nodeId"`
	InboundTag      string            `json:"inboundTag"`
	Name            string            `json:"name"`
	Address         string            `json:"address"`
	Port            int               `json:"port"`
	Enabled         bool              `json:"enabled"`
	Hidden          bool              `json:"hidden"`
	OverridesCipher string            `json:"-"`
	Overrides       json.RawMessage   `json:"overrides,omitempty"`
}
