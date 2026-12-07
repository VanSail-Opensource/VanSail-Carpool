package xnode

import (
	"context"
	"crypto/mlkem"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"net/netip"

	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

// reverseBridgeUserID reserves a deterministic synthetic principal above the
// Telegram-ID and xnode_service_proxy_id_seq (< 1<<53) ranges for bridge
// accounts. The panel never creates a member or service identity for these
// accounts and their empty accounting period keeps tunnel traffic out of member
// settlement.
func isReverseBridgeUserID(id int) bool {
	return id >= int(1<<53)
}

func (s *Service) reverseBridgeUserID(terminalNodeID string, memberProxyID int64) (int, error) {
	raw, err := s.vault.Derive(fmt.Sprintf("xnode.reverse.bridge-user.%s.%d", terminalNodeID, memberProxyID), 8)
	if err != nil {
		return 0, err
	}
	id := int64(1<<53) | int64(binary.BigEndian.Uint64(raw)&((1<<53)-1))
	return int(id), nil
}

// reversePortalKeypair derives the portal's server/client VLESS encryption pair
// from the process vault. Both sides are reproducible, so the terminal never
// needs an administrator-supplied key.
func (s *Service) reversePortalKeypair(entryNodeID string) (server, client string, err error) {
	seed, err := s.vault.Derive("xnode.reverse.portal."+entryNodeID, 64)
	if err != nil {
		return "", "", err
	}
	key, err := mlkem.NewDecapsulationKey768(seed)
	if err != nil {
		return "", "", ErrInvalid
	}
	encapsulation := key.EncapsulationKey().Bytes()
	server = "mlkem768x25519plus.native.600s." + base64.RawURLEncoding.EncodeToString(seed)
	client = "mlkem768x25519plus.native.0rtt." + base64.RawURLEncoding.EncodeToString(encapsulation)
	return server, client, nil
}

// reverseBridge derives a private, stable bridge identity for one terminal and
// member. The same UUID is used by the entry portal user and the terminal
// reverse outbound; the tag is the bridge handler name.
func (s *Service) reverseBridge(terminalNodeID string, memberProxyID int64) (uuid, tag string, err error) {
	raw, err := s.vault.Derive(fmt.Sprintf("xnode.reverse.bridge.%s.%d", terminalNodeID, memberProxyID), 16)
	if err != nil {
		return "", "", err
	}
	raw[6] = raw[6]&0x0f | 0x40
	raw[8] = raw[8]&0x3f | 0x80
	uuid = fmt.Sprintf("%s-%s-%s-%s-%s", hex.EncodeToString(raw[0:4]), hex.EncodeToString(raw[4:6]),
		hex.EncodeToString(raw[6:8]), hex.EncodeToString(raw[8:10]), hex.EncodeToString(raw[10:16]))
	tag = "rp-" + hex.EncodeToString(raw)
	return uuid, tag, nil
}

func (s *Service) reverseTerminals(ctx context.Context, entryNodeID string) ([]Node, error) {
	nodes, err := s.repo.XNodeNodes(ctx)
	if err != nil {
		return nil, err
	}
	terminals := []Node{}
	for _, node := range nodes {
		if node.Mode == NodeModeReverseProxy && node.EntryNodeID == entryNodeID && node.Enabled && node.RetiredAt == nil && node.RemovingAt == nil {
			terminals = append(terminals, node)
		}
	}
	return terminals, nil
}

// compileEntry compiles an entry node from a fresh base repository. The
// terminal compile must not reuse the terminal's per-node read projection.
func (s *Service) compileEntry(ctx context.Context, entryNodeID string) (wire.Config, error) {
	base := s.repo
	if reads, ok := s.repo.(*compileReads); ok {
		base = reads.Repository
	}
	next := NewService(base, s.settings, s.vault, s.publicURL, s.validationQueue)
	next.master, next.now = s.master, s.now
	next.policyAssets, next.routingAssets = s.policyAssets, s.routingAssets
	next.routingOverrides, next.routingRuntime = s.routingOverrides, s.routingRuntime
	next.compilation, next.topology = s.compilation, s.topology
	return next.compile(ctx, entryNodeID, nil, nil, nil, nil)
}

// entryAddress selects a stable public address from the entry node's enabled
// endpoints. IPv4 is preferred because it is reachable from more terminal hosts.
func (s *Service) entryAddress(ctx context.Context, entryNodeID string) (string, error) {
	endpoints, err := s.repo.XNodeEndpoints(ctx)
	if err != nil {
		return "", err
	}
	candidate := ""
	for _, endpoint := range endpoints {
		if endpoint.NodeID != entryNodeID || !endpoint.Enabled {
			continue
		}
		host := entryHost(endpoint.Address)
		if host == "" {
			continue
		}
		if ip, parseErr := netip.ParseAddr(host); parseErr == nil && ip.Is4() && ip.IsGlobalUnicast() && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.IsUnspecified() && !ip.IsMulticast() {
			return host, nil
		}
		if candidate == "" {
			candidate = host
		}
	}
	if candidate == "" {
		return "", ErrInvalid
	}
	return candidate, nil
}
