package xnode

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/upstreamqueue"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
	"github.com/gorilla/websocket"
)

type agentPeer struct {
	purgeActivitySession  uint64 // Master.mu; volatile connection identity, no retained peer pointer
	hourlySession         string // immutable: accepted format/session offer plus hello capability
	hourlySender          *hourlyGrantSender
	firstSync             *appliedMemberConfig // protected by mu; membership of the exact sent revision
	logger                *slog.Logger
	computePool           bool                       // immutable, negotiated protocol extension
	trafficRetry          trafficRetry               // mu; bounded retries for an unchanged rejected journal head
	paygRecoveryAt        time.Time                  // mu; bounded recovery requeue after interrupted attempts
	paygReady             bool                       // mu; true only after a committed journal barrier
	paygFailureVersion    uint64                     // mu; journal failures fence in-flight recovery
	paygPublishedUntil    time.Time                  // mu; earliest sent PAYG deadline, scheduling only
	paygPriorityAt        time.Time                  // mu; last urgent scheduling attempt
	paygRecoveryQueued    bool                       // mu; durable recovery is coalesced per boot
	paygOverlayKey        [32]byte                   // syncMu; disposable authorization projection
	paygPublished         map[int]publishedPAYGLease // syncMu; last sent full baseline on this socket
	paygHeld              bool                       // syncMu; unchanged-only projection during a report gap
	publicIP              string
	compactTelemetry      bool                // immutable, negotiated upgrade header plus hello capability
	reportDecoder         *wire.ReportDecoder // owned by the socket reader, nil for legacy peers
	trafficStreams        bool                // immutable, boot-scoped traffic negotiation
	openConnections       bool                // immutable, independently negotiated open client counts
	activityReports       bool                // immutable, independently negotiated sampled IP history
	automaticCursor       uint64              // mu; last acknowledged automatic lease generation
	automaticReset        uint64              // mu; enabling firewall fences older in-flight delivery
	automaticRunning      bool                // mu; one bounded lease sender per peer
	automaticRetryAt      time.Time           // mu
	automaticRetryDelay   time.Duration       // mu
	ddnsChanges           bool                // immutable, independently negotiated DDNS changes
	protectedMu           sync.Mutex
	protectedDigest       string
	protectedIPs          []string // mu; last acknowledged protected bank
	protectedAt           time.Time
	nodeID                string
	agentID               string
	bootID                string
	socket                *websocket.Conn
	queue                 *upstreamqueue.Queue
	ctx                   context.Context
	cancel                context.CancelFunc
	mu                    sync.Mutex
	syncMu                sync.Mutex
	revision              uint64
	digest                string
	pending               map[string]chan wire.Message
	certificateCommands   map[string]wire.CertificateRunArgs
	lastControls          map[int]bool
	compiled              *compiledState           // protected by syncMu
	compileFailure        *compileFailure          // protected by syncMu
	wireState             *preparedWire            // protected by syncMu
	refreshFunding        bool                     // mu; PAYG job requires fresh authorization, even across a report gap
	forceAdvance          bool                     // mu; internal requests require a new baseline
	forceSync             bool                     // protected by mu; coalesced by the existing reconciler
	failedDigest          string                   // protected by mu
	retryAt               time.Time                // protected by mu
	retryDelay            time.Duration            // protected by mu
	firewallPongs         map[string]chan struct{} // protected by mu
	firewallSyncMu        sync.Mutex
	firewallSourceMu      sync.Mutex
	firewallJoined        bool
	geoIPTransferMu       sync.Mutex
	geoIPStateMu          sync.Mutex
	geoIPGeneration       string    // protected by geoIPStateMu; staged country generation on this peer
	geoIPQueuedGeneration string    // protected by geoIPStateMu
	geoIPQueuedAt         time.Time // protected by geoIPStateMu; throttles duplicate outbox intents
}
