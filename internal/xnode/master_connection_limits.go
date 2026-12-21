package xnode

import (
	"net/netip"
	"strings"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

func normalizeActiveIP(raw string) (string, bool) {
	addr, err := netip.ParseAddr(strings.TrimSpace(raw))
	if err != nil || !addr.IsValid() {
		return "", false
	}
	return addr.Unmap().String(), true
}

func peerL1Seconds(peer *agentPeer) int {
	if peer != nil && peer.telemetryL1Seconds > 0 {
		return peer.telemetryL1Seconds
	}
	return wire.DefaultTelemetryL1Seconds
}
