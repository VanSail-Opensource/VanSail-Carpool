package xnode

import (
	"encoding/binary"
	"net/netip"
	"strconv"
	"strings"
)

// DedicatedIPv6Prefix is the fixed private ULA /64 used by ipv6-local-slaac.
// The panel derives one /128 per Telegram ID; operators never configure it.
const DedicatedIPv6Prefix = "fd00:e730::/64"

// AutoReversePortalPort is the terminal-facing reverse portal port the panel
// opens on an entry node. It is intentionally outside the usual application
// ranges and is added to the entry node's compiled firewall allowlist.
const AutoReversePortalPort = 20443

// AutoReversePortalTag names the panel-generated portal inbound and outbound
// handlers. It is not an administrator-editable field.
const AutoReversePortalTag = "xnode-rp-portal"

// AutoReverseTargetTag names the reserved template outboundTag administrators can
// place in entry routing rules to bind matching traffic to the active reverse
// bridge at that exact rule precedence.
const AutoReverseTargetTag = "xnode-rp"

func normalizedNodeMode(mode string) (string, bool) {
	switch strings.TrimSpace(mode) {
	case "", NodeModeNormal:
		return NodeModeNormal, true
	case NodeModeReverseProxy:
		return NodeModeReverseProxy, true
	default:
		return "", false
	}
}

func dedicatedPrefix() netip.Prefix {
	return netip.MustParsePrefix(DedicatedIPv6Prefix)
}

// privateULA encodes a positive decimal Telegram ID as BCD hextets in the fixed
// ULA host bits, matching ipv6-local-slaac (fd00:e730::12:3456:7890).
func privateULA(telegramID int64) (netip.Addr, error) {
	prefix := dedicatedPrefix()
	if telegramID <= 0 {
		return netip.Addr{}, ErrInvalid
	}
	decimal := strconv.FormatInt(telegramID, 10)
	if len(decimal) > 16 {
		return netip.Addr{}, ErrInvalid
	}
	iid, err := strconv.ParseUint(decimal, 16, 64)
	if err != nil || iid == 0 {
		return netip.Addr{}, ErrInvalid
	}
	raw := prefix.Addr().As16()
	binary.BigEndian.PutUint64(raw[8:], iid)
	return netip.AddrFrom16(raw), nil
}

// normalizeNodePolicy validates the terminal/entry link. IPv6 and reverse-portal
// details are never stored as manual node settings; they are derived at compile
// time from the selected entry profile.
func normalizeNodePolicy(node *Node) error {
	mode, ok := normalizedNodeMode(node.Mode)
	if !ok {
		return ErrInvalid
	}
	node.Mode = mode
	node.EntryNodeID = strings.TrimSpace(node.EntryNodeID)
	switch mode {
	case NodeModeNormal:
		if node.EntryNodeID != "" {
			return ErrInvalid
		}
	case NodeModeReverseProxy:
		if node.EntryNodeID == "" {
			return ErrInvalid
		}
	}
	return nil
}
