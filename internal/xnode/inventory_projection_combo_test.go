package xnode

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/subscription"
)

func TestInventoryProjectionPreservesComboAccessAndPAYGPrecedence(t *testing.T) {
	s, r := inventoryProjectionFixture(t)
	ctx := context.Background()
	r.purchase = &model.Purchase{ID: "purchase", UserID: "member", Status: "active", SquadUUIDs: []string{"payg-a"}, ValidFrom: time.Now().Add(-time.Hour), ValidUntil: time.Now().Add(time.Hour)}
	r.period = Period{ID: "period", PurchaseID: "purchase", Status: "open", LimitBytes: 100}
	identity := r.identities[1]
	identity.CurrentPeriodID = "period"
	var err error
	identity.CredentialsCipher, err = sealCredentials(s.vault, identity, Credentials{UUID: "00000000-0000-4000-8000-000000000001"})
	if err != nil {
		t.Fatal(err)
	}
	r.identities[1] = identity
	for _, step := range []struct {
		name   string
		change func()
		combo  int
	}{
		{"paid", func() {}, 8},
		{"quota exhausted", func() { r.period.UsedBytes = 100 }, 0},
		{"quota restored", func() { r.period.UsedBytes = 0 }, 8},
		{"disabled squad", func() { r.disabled = []string{"payg-a"} }, 0},
		{"restored squad", func() { r.disabled = nil }, 8},
		{"unprepared successor", func() { r.period.PurchaseID = "previous" }, 0},
	} {
		t.Run(step.name, func(t *testing.T) {
			step.change()
			before := r.groupReads
			proxies, err := s.MemberProxies(ctx, "member")
			if err != nil || len(proxies) != 16+step.combo {
				t.Fatal("combo eligibility changed other principals", len(proxies), err)
			}
			combo := 0
			for _, proxy := range proxies {
				if proxy.PrincipalID == 2 {
					t.Fatal("covered PAYG principal returned beside paid combo")
				}
				if proxy.PrincipalID == 0 {
					combo++
				}
			}
			if combo != step.combo || r.groupReads != before+1 {
				t.Fatalf("combo=%d groups read=%d", combo, r.groupReads-before)
			}
		})
	}
}

type pricingProjectionRepository struct {
	*inventoryProjectionRepository
	groups []string
	err    error
}

func (r *pricingProjectionRepository) HostPAYGRate(_ context.Context, _ string, group string, _ time.Time) (int64, error) {
	r.groups = append(r.groups, group)
	return 125, r.err
}

func TestHostLabelsOnlyReadVisiblePAYGGroups(t *testing.T) {
	service, fixture := inventoryProjectionFixture(t)
	reader := &pricingProjectionRepository{inventoryProjectionRepository: fixture}
	service.repo = reader
	proxies := []subscription.Proxy{
		{ID: "combo", GroupIDs: []string{"active"}},
		{ID: "hourly", BillingMode: "hourly", PrincipalID: 3, GroupIDs: []string{"converted"}},
		{ID: "payg-one", BillingMode: "payg", PrincipalID: 2, GroupIDs: []string{"active"}},
		{ID: "split:one", BillingMode: "payg", PrincipalID: 2, GroupIDs: []string{"active"}},
	}
	labels, err := service.hostPriceLabels(context.Background(), "member", proxies)
	if err != nil || len(labels) != 2 || labels["payg-one"] != "1.25 TXB/GB" || labels["split:one"] != labels["payg-one"] || fixture.accountReads != 0 || !slices.Equal(reader.groups, []string{"active"}) {
		t.Fatalf("labels=%v account reads=%d rate groups=%v err=%v", labels, fixture.accountReads, reader.groups, err)
	}
	reader.err = errors.New("rate lookup failed")
	if _, err = service.hostPriceLabels(context.Background(), "member", proxies); !errors.Is(err, reader.err) {
		t.Fatalf("rate storage error was lost: %v", err)
	}
}
