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
	service := NewService(&egressRepository{}, nil, nil, nil, nil)
	outs := []any{map[string]any{"tag": "direct", "protocol": "freedom"}}
	rules := []any{}
	dedicated := map[int64]int64{7: 1234567890}
	outs, rules, err := service.applyDedicatedEgress(context.Background(), Node{ID: "node", Mode: NodeModeNormal}, []wire.User{{ID: 7}}, dedicated, map[string]any{"inbounds": []any{}}, outs, rules, false)
	if err != nil || len(outs) != 2 || len(rules) != 1 {
		t.Fatalf("egress = %d outbounds %d rules, %v", len(outs), len(rules), err)
	}
	outbound := outs[1].(map[string]any)
	if outbound["sendThrough"] != "fd00:e730::12:3456:7890" {
		t.Fatalf("sendThrough = %v", outbound["sendThrough"])
	}
	data, _ := json.Marshal(rules[0])
	if string(data) != `{"ip":["::/0"],"outboundTag":"xnode-ula-7","type":"field","user":["regexp:^user@7:[0-9a-f]{32}@[0-9a-f]{24}$"]}` {
		t.Fatalf("rule = %s", data)
	}
}
