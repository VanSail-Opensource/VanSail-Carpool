package xnode

import (
	"context"
	"encoding/json"
	"net/netip"
	"strings"
	"testing"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/platform/secret"
	wire "github.com/VanSail-Opensource/X-Node/pkg/protocol"
)

type egressRepository struct {
	Repository
	identities map[int64]Identity
	users      map[string]model.User
}

func (r *egressRepository) XNodeIdentity(_ context.Context, id int64) (Identity, error) {
	if item, ok := r.identities[id]; ok {
		return item, nil
	}
	return Identity{}, ErrNotFound
}

func (r *egressRepository) UserByID(_ context.Context, id string) (model.User, error) {
	if item, ok := r.users[id]; ok {
		return item, nil
	}
	return model.User{}, ErrNotFound
}

func (r *egressRepository) XNodeIdentities(context.Context) ([]Identity, error) {
	items := make([]Identity, 0, len(r.identities))
	for _, item := range r.identities {
		items = append(items, item)
	}
	return items, nil
}

func testVault(t *testing.T) *secret.Vault {
	t.Helper()
	vault, err := secret.NewVault([]byte(strings.Repeat("k", 32)))
	if err != nil {
		t.Fatal(err)
	}
	return vault
}

func TestPrivateULAEncodesTelegramIDAsBCD(t *testing.T) {
	for _, test := range []struct {
		id   int64
		want string
	}{
		{1, "fd00:e730::1"},
		{1234567890, "fd00:e730::12:3456:7890"},
		{987654321, "fd00:e730::9:8765:4321"},
	} {
		address, err := privateULA(test.id)
		if err != nil || address.String() != test.want {
			t.Fatalf("privateULA(%d) = (%s, %v), want %s", test.id, address, err, test.want)
		}
	}
	for _, invalid := range []int64{0, -1, 10_000_000_000_000_000} {
		if _, err := privateULA(invalid); err == nil {
			t.Fatalf("privateULA(%d) accepted", invalid)
		}
	}
	if prefix := dedicatedPrefix(); !prefix.Addr().IsPrivate() || prefix.Bits() != 64 {
		t.Fatalf("dedicated prefix = %s", prefix)
	}
}

func TestReverseBridgeIsStableAndSeparated(t *testing.T) {
	service := NewService(&egressRepository{}, nil, testVault(t), nil, nil)
	first, firstTag, err := service.reverseBridge("terminal-a", 42)
	if err != nil || first == "" || !strings.HasPrefix(firstTag, "rp-") || len(firstTag) != 35 {
		t.Fatalf("reverseBridge = (%s, %s, %v)", first, firstTag, err)
	}
	again, againTag, _ := service.reverseBridge("terminal-a", 42)
	other, otherTag, _ := service.reverseBridge("terminal-b", 42)
	if first != again || firstTag != againTag || first == other || firstTag == otherTag {
		t.Fatal("bridge derivation is not stable and isolated")
	}
	if _, err := netip.ParseAddr("fd00:e730::" + firstTag[3:7]); err != nil {
		t.Fatalf("unexpected bridge tag: %s", firstTag)
	}
}

func TestReversePortalPairDerivesClientEncryption(t *testing.T) {
	service := NewService(&egressRepository{}, nil, testVault(t), nil, nil)
	server, client, err := service.reversePortalKeypair("entry-a")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(server, "mlkem768x25519plus.native.600s.") || !strings.HasPrefix(client, "mlkem768x25519plus.native.0rtt.") {
		t.Fatalf("pair = (%s, %s)", server, client)
	}
	againServer, againClient, _ := service.reversePortalKeypair("entry-a")
	if server != againServer || client != againClient {
		t.Fatal("portal pair is not deterministic")
	}
	if _, otherClient, _ := service.reversePortalKeypair("entry-b"); client == otherClient {
		t.Fatal("portal pair is shared across entries")
	}
}

func TestDedicatedIPv6AddsPerMemberULAOutboundAndRule(t *testing.T) {
	paygID := int64(1<<52) + 5
	service := NewService(&egressRepository{
		identities: map[int64]Identity{
			7:      {ProxyUserID: 7, UserID: "member-7"},
			paygID: {ProxyUserID: paygID, PAYGOwnerID: "member-7"},
		},
		users: map[string]model.User{"member-7": {ID: "member-7", TelegramID: 1234567890}},
	}, nil, nil, nil, nil)
	outs := []any{map[string]any{"tag": "direct", "protocol": "freedom"}}
	rules := []any{}
	native := map[string]any{"inbounds": []any{}}
	// Normal nodes without DedicatedIPv6 enabled stay unchanged even for members with Telegram IDs.
	plainOuts, plainRules, err := service.applyDedicatedEgress(context.Background(), Node{ID: "node", Mode: NodeModeNormal, DedicatedIPv6: false}, []wire.User{{ID: 7}, {ID: int(paygID)}}, native, outs, rules, false)
	if err != nil || len(plainOuts) != 1 || len(plainRules) != 0 {
		t.Fatalf("disabled egress = %d outbounds %d rules, %v", len(plainOuts), len(plainRules), err)
	}
	outs, rules, err = service.applyDedicatedEgress(context.Background(), Node{ID: "node", Mode: NodeModeNormal, DedicatedIPv6: true}, []wire.User{{ID: 7}, {ID: int(paygID)}}, native, outs, rules, false)
	if err != nil || len(outs) != 3 || len(rules) != 2 {
		t.Fatalf("egress = %d outbounds %d rules, %v", len(outs), len(rules), err)
	}
	outbound := outs[1].(map[string]any)
	if outbound["sendThrough"] != "fd00:e730::12:3456:7890" {
		t.Fatalf("sendThrough = %v", outbound["sendThrough"])
	}
	paygOutbound := outs[2].(map[string]any)
	if paygOutbound["tag"] != "xnode-ula-4503599627370501" || paygOutbound["sendThrough"] != "fd00:e730::12:3456:7890" {
		t.Fatalf("payg outbound = %v", paygOutbound)
	}
	if routing, _ := native["routing"].(map[string]any); routing["domainStrategy"] != "IPIfNonMatch" {
		t.Fatalf("domainStrategy = %v", routing["domainStrategy"])
	}
	data, _ := json.Marshal(rules[0])
	if string(data) != `{"ip":["::/0"],"outboundTag":"xnode-ula-7","type":"field","user":["regexp:^user@7:[0-9a-f]{32}@[0-9a-f]{24}$"]}` {
		t.Fatalf("rule = %s", data)
	}
}

func TestEnsureIPv4DefaultRequiresUseIPv4AndPlacesFirst(t *testing.T) {
	outs := []any{map[string]any{"tag": "direct", "protocol": "freedom"}}
	resolved, tag := ensureIPv4Default(outs)
	if tag != "direct-v4" || len(resolved) != 2 || resolved[0].(map[string]any)["tag"] != "direct-v4" {
		t.Fatalf("ensureIPv4Default = (%s, %v)", tag, resolved)
	}
	outsWithIPv4 := []any{
		map[string]any{"tag": "warp", "protocol": "socks"},
		map[string]any{"tag": "direct-v4", "protocol": "freedom", "streamSettings": map[string]any{"sockopt": map[string]any{"domainStrategy": "UseIPv4"}}},
	}
	reordered, tag2 := ensureIPv4Default(outsWithIPv4)
	if tag2 != "direct-v4" || len(reordered) != 2 || reordered[0].(map[string]any)["tag"] != "direct-v4" {
		t.Fatalf("ensureIPv4Default reorder = (%s, %v)", tag2, reordered)
	}
}

func TestUserMetricsOmitsActiveLeasesUnlessEnabled(t *testing.T) {
	disabledJSON, err := json.Marshal(UserMetrics{ActiveIPs: 2, ActiveLeases: 0})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(disabledJSON), "activeLeases") {
		t.Fatalf("disabled whitelist leaked activeLeases: %s", disabledJSON)
	}
	enabledJSON, err := json.Marshal(UserMetrics{ActiveIPs: 2, ActiveLeases: 1, includeActiveLeases: true})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(enabledJSON), `"activeLeases":1`) {
		t.Fatalf("enabled whitelist missing activeLeases: %s", enabledJSON)
	}
}

func TestValidateConfigurationDocumentAllowsAndGuardsAutoReverseTarget(t *testing.T) {
	valid := json.RawMessage(`{"inbounds":[{"tag":"nb-in","port":1145,"protocol":"shadowsocks","settings":{"method":"chacha20-ietf-poly1305"}},{"tag":"nb-wl","port":1146,"protocol":"shadowsocks","settings":{"method":"chacha20-ietf-poly1305"}}],"outbounds":[{"tag":"direct","protocol":"freedom"}],"routing":{"rules":[{"inboundTag":["nb-in"],"outboundTag":"xnode-rp"},{"inboundTag":["nb-wl"],"domain":["domain:openai.com"],"outboundTag":"xnode-rp"},{"inboundTag":["nb-wl"],"outboundTag":"direct"}]}}`)
	if result := ValidateConfigurationDocument(valid); !result.Valid {
		t.Fatalf("valid xnode-rp target document rejected: %+v", result)
	}
	for _, invalid := range []json.RawMessage{
		json.RawMessage(`{"inbounds":[],"outbounds":[{"tag":"xnode-rp","protocol":"freedom"}],"routing":{"rules":[]}}`),
		json.RawMessage(`{"inbounds":[{"tag":"nb-in","port":1145,"protocol":"shadowsocks","settings":{"method":"chacha20-ietf-poly1305"}}],"outbounds":[{"tag":"direct","protocol":"freedom"}],"routing":{"rules":[{"inboundTag":["nb-in"],"user":["user@1"],"outboundTag":"xnode-rp"}]}}`),
	} {
		if result := ValidateConfigurationDocument(invalid); result.Valid {
			t.Fatalf("invalid xnode-rp document accepted: %s", invalid)
		}
	}
}

func TestExpandReverseTargetRulesPreservesPrecedenceAndStripsWithoutTerminal(t *testing.T) {
	rules := []any{
		map[string]any{"domain": []string{"domain:media.example"}, "outboundTag": "direct"},
		map[string]any{"inboundTag": []string{"NB-JP-IN"}, "outboundTag": AutoReverseTargetTag},
		map[string]any{"inboundTag": []string{"NB-JP-WL-IN"}, "domain": []string{"domain:openai.com"}, "outboundTag": AutoReverseTargetTag},
		map[string]any{"inboundTag": []string{"NB-JP-WL-IN"}, "outboundTag": "direct"},
		map[string]any{"ip": []string{"0.0.0.0/0"}, "outboundTag": "WARP"},
	}
	bridges := []reverseBridgeRule{
		{proxyID: 101, tag: "rp-main", inbounds: map[string]bool{"NB-JP-IN": true}},
		{proxyID: 202, tag: "rp-wl", inbounds: map[string]bool{"NB-JP-WL-IN": true}},
	}
	expanded, err := expandReverseTargetRules(rules, bridges)
	if err != nil {
		t.Fatal(err)
	}
	if len(expanded) != 5 {
		t.Fatalf("expanded length = %d, want 5", len(expanded))
	}
	r0 := expanded[0].(map[string]any)
	r1 := expanded[1].(map[string]any)
	r2 := expanded[2].(map[string]any)
	r3 := expanded[3].(map[string]any)
	r4 := expanded[4].(map[string]any)
	if r0["outboundTag"] != "direct" || r1["outboundTag"] != "rp-main" || r2["outboundTag"] != "rp-wl" || r3["outboundTag"] != "direct" || r4["outboundTag"] != "WARP" {
		t.Fatalf("unexpected rule precedence order: %v", expanded)
	}
	if stripped := stripRulesByOutboundTag(rules, AutoReverseTargetTag); len(stripped) != 3 {
		t.Fatalf("stripped length = %d, want 3", len(stripped))
	}
}

func TestReverseTerminalIPv4FallbackScopesToIPv4WhenULAInjected(t *testing.T) {
	used := map[string]bool{"direct-v4": true}
	outs, rules, injected, err := appendReverseMemberEgress(
		[]any{map[string]any{"tag": "direct-v4", "protocol": "freedom"}},
		nil, used, "rp-bridge-101", "direct-v4", 101, 1234567890, true,
	)
	if err != nil || !injected || len(outs) != 2 || len(rules) != 2 {
		t.Fatalf("with ULA = (outs=%d rules=%d injected=%v err=%v)", len(outs), len(rules), injected, err)
	}
	v6Rule, v4Rule := rules[0].(map[string]any), rules[1].(map[string]any)
	if v6Rule["inboundTag"].([]string)[0] != "rp-bridge-101" || v6Rule["ip"].([]string)[0] != "::/0" {
		t.Fatalf("unexpected v6 rule: %v", v6Rule)
	}
	if ips, ok := v4Rule["ip"].([]string); !ok || len(ips) != 1 || ips[0] != "0.0.0.0/0" {
		t.Fatalf("fallback rule must constrain ip to 0.0.0.0/0 for IPIfNonMatch: %v", v4Rule)
	}
	plainOuts, plainRules, plainInjected, err := appendReverseMemberEgress(
		[]any{map[string]any{"tag": "direct-v4", "protocol": "freedom"}},
		nil, map[string]bool{"direct-v4": true}, "rp-bridge-202", "direct-v4", 202, 1234567890, false,
	)
	if err != nil || plainInjected || len(plainOuts) != 1 || len(plainRules) != 1 {
		t.Fatalf("without ULA = (outs=%d rules=%d injected=%v err=%v)", len(plainOuts), len(plainRules), plainInjected, err)
	}
	if _, exists := plainRules[0].(map[string]any)["ip"]; exists {
		t.Fatalf("non-ULA fallback unexpectedly constrained ip: %v", plainRules[0])
	}
}
