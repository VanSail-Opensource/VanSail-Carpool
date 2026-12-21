package xnode_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/xnode"
)

func TestMemberRoutingTemplatesCRUDAndStrictValidation(t *testing.T) {
	f := controlFixture(t, true)
	ctx := context.Background()
	if _, err := f.store.EnableAdvancedFeatures(ctx, f.user.ID, xnode.WarningAckVersion, time.Now().UTC()); err != nil {
		t.Fatal(err)
	}
	if _, err := f.service.SaveRoutingTemplates(ctx, f.user.ID, xnode.RoutingTemplateConfig{
		Templates: []xnode.RoutingTemplate{{ID: "global-web", Name: "Global Web", Match: routingmatch.Match{Port: "443"}}},
	}); err != nil {
		t.Fatal(err)
	}

	view, err := f.service.OwnedRoutingTemplates(ctx, f.user.ID)
	if err != nil || view.Revision != 0 || len(view.Templates) != 0 || len(view.GlobalTemplates) != 1 || view.GlobalTemplates[0].Scope != "global" {
		t.Fatalf("unexpected initial templates view: %+v err=%v", view, err)
	}

	// Reject collision with global template ID.
	if _, err = f.service.CreateOwnedRoutingTemplate(ctx, f.user.ID, xnode.MemberRoutingTemplateInput{
		Revision: 0, ID: "global-web", Name: "Collision", Match: routingmatch.Match{Domains: []string{"domain:example.org"}},
	}); !errors.Is(err, xnode.ErrConflict) {
		t.Fatalf("expected global ID collision conflict, got %v", err)
	}

	// Reject empty matchers, control chars, private/loopback/ULA/overlapping CIDRs, forbidden protocols.
	invalidCases := []xnode.MemberRoutingTemplateInput{
		{Revision: 0, Name: "Empty", Match: routingmatch.Match{}},
		{Revision: 0, Name: "Bad\nName", Match: routingmatch.Match{Port: "443"}},
		{Revision: 0, Name: "Loopback", Match: routingmatch.Match{IPs: []string{"127.0.0.1"}}},
		{Revision: 0, Name: "OverlapLoopback", Match: routingmatch.Match{IPs: []string{"126.0.0.0/7"}}},
		{Revision: 0, Name: "PrivateRFC1918", Match: routingmatch.Match{IPs: []string{"10.0.0.0/8"}}},
		{Revision: 0, Name: "DedicatedULA", Match: routingmatch.Match{IPs: []string{"fd00:e730::1"}}},
		{Revision: 0, Name: "MappedV6", Match: routingmatch.Match{IPs: []string{"::ffff:1.1.1.1"}}},
		{Revision: 0, Name: "BadProto", Match: routingmatch.Match{Protocols: []string{"ftp"}}},
		{Revision: 0, Name: "GeoIPForbidden", Match: routingmatch.Match{Domains: []string{"geoip:cn"}}},
		{Revision: 0, Name: "ExtForbidden", Match: routingmatch.Match{Domains: []string{"ext:custom.dat:foo"}}},
		{Revision: 0, Name: "BadPort", Match: routingmatch.Match{Port: "443-80"}},
	}
	for _, tc := range invalidCases {
		if _, err = f.service.CreateOwnedRoutingTemplate(ctx, f.user.ID, tc); !errors.Is(err, xnode.ErrInvalid) {
			t.Fatalf("expected ErrInvalid for %q, got %v", tc.Name, err)
		}
	}

	// Create valid custom template (including 0.0.0.0/0 and public IP/domain/protocol).
	created, err := f.service.CreateOwnedRoutingTemplate(ctx, f.user.ID, xnode.MemberRoutingTemplateInput{
		Revision: 0,
		ID:       "my-stream",
		Name:     "Streaming",
		Match: routingmatch.Match{
			Domains:   []string{"domain:example.org", "geosite:netflix"},
			IPs:       []string{"1.1.1.0/24", "0.0.0.0/0"},
			Port:      "80,443,8000-8080",
			Networks:  []string{"tcp"},
			Protocols: []string{"tls", "http"},
		},
	})
	if err != nil || created.Revision != 1 || created.Template == nil || created.Template.ID != "my-stream" || created.Template.Scope != "member" {
		t.Fatalf("create failed: %+v err=%v", created, err)
	}

	// Stale revision rejected.
	if _, err = f.service.UpdateOwnedRoutingTemplate(ctx, f.user.ID, "my-stream", xnode.MemberRoutingTemplateInput{
		Revision: 0, Name: "Stale", Match: routingmatch.Match{Port: "443"},
	}); !errors.Is(err, xnode.ErrConflict) {
		t.Fatalf("expected revision conflict, got %v", err)
	}

	// Cannot edit or delete global template.
	if _, err = f.service.UpdateOwnedRoutingTemplate(ctx, f.user.ID, "global-web", xnode.MemberRoutingTemplateInput{
		Revision: 1, Name: "Hijack", Match: routingmatch.Match{Port: "443"},
	}); !errors.Is(err, xnode.ErrNotFound) {
		t.Fatalf("expected ErrNotFound editing global template, got %v", err)
	}
	if _, err = f.service.DeleteOwnedRoutingTemplate(ctx, f.user.ID, "global-web", 1); !errors.Is(err, xnode.ErrNotFound) {
		t.Fatalf("expected ErrNotFound deleting global template, got %v", err)
	}

	// Update custom template succeeds and bumps revision.
	updated, err := f.service.UpdateOwnedRoutingTemplate(ctx, f.user.ID, "my-stream", xnode.MemberRoutingTemplateInput{
		Revision: 1, Name: "Streaming V2", Match: routingmatch.Match{Domains: []string{"full:video.example.org"}, Port: "443"},
	})
	if err != nil || updated.Revision != 2 || updated.Template == nil || updated.Template.Name != "Streaming V2" {
		t.Fatalf("update failed: %+v err=%v", updated, err)
	}

	// OwnedRoutingPlan merges both global and member templates with scope.
	planView, err := f.service.OwnedRoutingPlan(ctx, f.user.ID)
	if err != nil || planView.TemplateRevision != 2 || len(planView.Templates) != 2 {
		t.Fatalf("merged routing view unexpected: %+v err=%v", planView, err)
	}

	// Auto-generated ID creation works.
	autoCreated, err := f.service.CreateOwnedRoutingTemplate(ctx, f.user.ID, xnode.MemberRoutingTemplateInput{
		Revision: 2, Name: "Auto ID", Match: routingmatch.Match{Networks: []string{"udp"}, Port: "443"},
	})
	if err != nil || autoCreated.Revision != 3 || autoCreated.Template == nil || !strings.HasPrefix(autoCreated.Template.ID, "utpl-") {
		t.Fatalf("auto-ID create failed: %+v err=%v", autoCreated, err)
	}

	// Delete custom template succeeds.
	deleted, err := f.service.DeleteOwnedRoutingTemplate(ctx, f.user.ID, "my-stream", 3)
	if err != nil || deleted.Revision != 4 || len(deleted.Templates) != 1 {
		t.Fatalf("delete failed: %+v err=%v", deleted, err)
	}
}
