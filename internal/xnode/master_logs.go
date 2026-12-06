package xnode

import (
	"context"
	"encoding/json"
	"io"
	"strconv"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/nodelogs"
)

// NodeLogs projects the bounded, memory-only logs.report buffer. Reads never
// issue agent commands or store source addresses/log text in the database.
type NodeLogs struct {
	NodeID    string            `json:"nodeId"`
	Connected bool              `json:"connected"`
	Stale     bool              `json:"stale"`
	Entries   []json.RawMessage `json:"entries"`
	Dropped   string            `json:"dropped"`
	FetchedAt time.Time         `json:"fetchedAt"`
}

func (m *Master) Logs(ctx context.Context, nodeID string) (NodeLogs, error) {
	if _, err := m.service.repo.XNodeNode(ctx, nodeID); err != nil {
		return NodeLogs{}, err
	}
	global, err := m.service.Global(ctx)
	if err != nil {
		return NodeLogs{}, err
	}
	now := m.service.now()
	m.mu.RLock()
	defer m.mu.RUnlock()
	snapshot := m.live[nodeID]
	_, connected := m.peers[nodeID]
	return NodeLogs{NodeID: nodeID, Connected: connected, Stale: !connected || !freshSnapshot(snapshot, now, global.Telemetry.ReportSeconds), Entries: append([]json.RawMessage{}, snapshot.logs...), Dropped: strconv.FormatUint(snapshot.logsDropped, 10), FetchedAt: now}, nil
}

// ConfigureLogArchive attaches the durable data directory before Start.
func (m *Master) ConfigureLogArchive(directory string) error {
	archive, err := nodelogs.Open(directory)
	if err != nil {
		return err
	}
	m.logArchive = archive
	return nil
}

// LogArchive returns the selected node's rolling archive at a fixed receipt cutoff.
// The callback streams compressed records only after the caller has verified the node.
func (m *Master) LogArchive(ctx context.Context, nodeID string) (func(io.Writer) error, error) {
	if _, err := m.service.repo.XNodeNode(ctx, nodeID); err != nil {
		return nil, err
	}
	if m.logArchive == nil {
		return nil, ErrUnavailable
	}
	now := m.service.now()
	return func(dst io.Writer) error { return m.logArchive.Download(ctx, dst, nodeID, now) }, nil
}

func (m *Master) pruneLogArchive(ctx context.Context) {
	defer m.wg.Done()
	tick := time.NewTicker(15 * time.Minute)
	defer tick.Stop()
	for {
		if err := m.logArchive.Prune(m.service.now()); err != nil {
			m.logger.Warn("prune X-Node log archive", "error_code", "XNODE_LOG_ARCHIVE_PRUNE")
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}
