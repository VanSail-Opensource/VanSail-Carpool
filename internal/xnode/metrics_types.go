package xnode

import (
	"encoding/json"
	"time"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

type NodeMetrics struct {
	CertificateProgress    *CertificateCommandProgress         `json:"certificateProgress,omitempty"`
	Enabled                bool                                `json:"-"`
	ReceivedAt             time.Time                           `json:"-"`
	Available              bool                                `json:"available"`
	TelemetryAvailable     bool                                `json:"telemetryAvailable"`
	Firewall               *wire.FirewallState                 `json:"firewall,omitempty"`
	Pressure               *wire.NodePressure                  `json:"pressure,omitempty"`
	Abuse                  *wire.AbuseSummary                  `json:"abuse,omitempty"`
	FeatureStates          map[string]wire.FeatureRuntimeState `json:"featureStates,omitempty"`
	TelemetryL1Seconds     int                                 `json:"telemetryL1Seconds,omitempty"`
	NodeID                 string                              `json:"nodeId"`
	Connected              bool                                `json:"connected"`
	Ready                  bool                                `json:"ready"`
	Synchronized           bool                                `json:"synchronized"`
	Stale                  bool                                `json:"stale"`
	Version                string                              `json:"version"`
	XrayVersion            string                              `json:"xrayVersion"`
	Capabilities           []string                            `json:"capabilities"`
	ReportedAt             *time.Time                          `json:"reportedAt"`
	Machine                json.RawMessage                     `json:"machine"`
	Certificates           json.RawMessage                     `json:"certificates"`
	ActiveConnections      int64                               `json:"activeConnections"`
	TotalConnections       *string                             `json:"totalConnections"`
	UsersOnline            int64                               `json:"usersOnline"`
	UsersOnlineAvailable   bool                                `json:"usersOnlineAvailable"`
	UploadBytesPerSecond   float64                             `json:"uploadBytesPerSecond"`
	DownloadBytesPerSecond float64                             `json:"downloadBytesPerSecond"`
	Logs                   []json.RawMessage                   `json:"logs"`
}

type LimitCountdown struct {
	Kind             string `json:"kind"`
	RemainingSeconds int    `json:"remainingSeconds"`
	TotalSeconds     int    `json:"totalSeconds"`
}

type UserMetrics struct {
	ActivityStatus         string          `json:"activityStatus"`
	ActivityExpiresAt      *time.Time      `json:"activityExpiresAt"`
	UploadBytesPerSecond   float64         `json:"uploadBytesPerSecond"`
	DownloadBytesPerSecond float64         `json:"downloadBytesPerSecond"`
	MaxAbuseScore          *float64        `json:"maxAbuseScore"`
	MaxAbuseTier           uint8           `json:"maxAbuseTier"`
	MaxAbuseNodeName       string          `json:"maxAbuseNodeName,omitempty"`
	AbuseScoreAvailable    bool            `json:"abuseScoreAvailable"`
	Incomplete             bool            `json:"incomplete"`
	Limited                bool            `json:"limited"`
	Reasons                []UserLimit     `json:"reasons"`
	ExceededReasons        []string        `json:"exceededReasons"`
	BlockPendingSeconds    *int            `json:"blockPendingSeconds"`
	LimitCountdown         *LimitCountdown `json:"limitCountdown,omitempty"`
	FetchedAt              time.Time       `json:"fetchedAt"`
}

type UserLimit struct {
	NodeID string `json:"nodeId"`
	Reason string `json:"reason"`
	Scope  string `json:"scope"`
}
type MetricsSummary struct {
	Nodes                  []NodeMetrics `json:"nodes"`
	OnlineNodes            int           `json:"onlineNodes"`
	TotalNodes             int           `json:"totalNodes"`
	ActiveConnections      int64         `json:"activeConnections"`
	TotalConnections       *string       `json:"totalConnections"`
	UploadBytesPerSecond   float64       `json:"uploadBytesPerSecond"`
	DownloadBytesPerSecond float64       `json:"downloadBytesPerSecond"`
	FetchedAt              time.Time     `json:"fetchedAt"`
}
type liveSnapshot struct {
	ddnsWarningAt            time.Time
	ddnsWarning              json.RawMessage
	certificateProgress      *CertificateCommandProgress
	activityReports          bool
	activitySampleReceivedAt time.Time
	firewall                 *wire.FirewallState
	hello                    wire.AgentHello
	report                   wire.TelemetryReport // immutable banks; replace the whole report after decoding
	receivedAt               time.Time
	logs                     []json.RawMessage
	logsDropped              uint64
	firewallPending          string
}
