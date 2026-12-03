package xnode

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
)

func TestRoutingEndpointResolutionPreservesDefaultsAndRejectsOwnershipMismatch(t *testing.T) {
	a := Endpoint{ID: "a-first", NodeID: "a", InboundTag: "primary"}
	a2 := Endpoint{ID: "a-second", NodeID: "a", InboundTag: "alternate"}
	b := Endpoint{ID: "b-first", NodeID: "b", InboundTag: "primary"}
	for _, test := range []struct {
		name, source, target string
		valid, legacy        bool
	}{
		{"legacy", "", "", true, true},
		{"specific source", a2.ID, b.ID, true, false},
		{"wrong node", b.ID, b.ID, false, false},
		{"not authorized", "private-host", b.ID, false, false},
		{"unavailable target", a.ID, "removed-host", false, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			in := routingInput{endpoints: map[string]Endpoint{"a": a, "b": b}, byEndpoint: map[string]Endpoint{a.ID: a, a2.ID: a2, b.ID: b}, sources: map[string]Endpoint{}, targets: map[string]Endpoint{}}
			choice := RoutingChoice{ID: "rule", InboundNodeID: "a", OutboundNodeID: "b", TemplateID: "google", InboundEndpointID: test.source, OutboundEndpointID: test.target}
			err := in.resolveChoices([]RoutingChoice{choice})
			if !test.valid {
				var diagnostic *routingmatch.Diagnostic
				if !errors.As(err, &diagnostic) || diagnostic.Code != "routing_endpoint_unavailable" {
					t.Fatal("endpoint escaped ownership/node correspondence", err)
				}
				return
			}
			if err != nil || in.legacy != test.legacy || len(in.choices) != 1 || in.choices[0].InboundEndpointID == "" || in.choices[0].OutboundEndpointID != b.ID {
				t.Fatal("deterministic endpoint resolution changed", in.choices, err)
			}
			if test.source != "" && in.sources["rule"].ID != test.source {
				t.Fatal("explicit host selection was replaced by a node default")
			}
		})
	}
}

func TestRoutingProofDoesNotInventAnEdgeBetweenDifferentInbounds(t *testing.T) {
	a := Endpoint{NodeID: "a", InboundTag: "primary"}
	b := Endpoint{NodeID: "b", InboundTag: "primary"}
	b2 := Endpoint{NodeID: "b", InboundTag: "alternate"}
	c := Endpoint{NodeID: "c", InboundTag: "primary"}
	graph, err := routingmatch.Build([]routingmatch.Rule{{ID: "ab", From: routingVertex(a), To: routingVertex(b)}, {ID: "bc", From: routingVertex(b2), To: routingVertex(c)}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	paths, err := graph.Paths()
	if err != nil {
		t.Fatal(err)
	}
	in := routingInput{vertices: map[string]string{routingVertex(a): "a", routingVertex(b): "b", routingVertex(b2): "b", routingVertex(c): "c"}}
	for _, path := range in.publicPaths(paths) {
		if slices.Equal(path.Nodes, []string{"a", "b", "c"}) {
			t.Fatal("different listeners were treated as a connected path")
		}
	}
}

func TestRoutingTraceRequiresConfiguredEntryHost(t *testing.T) {
	in := routingInput{choices: []RoutingChoice{{ID: "ab", InboundNodeID: "a", OutboundNodeID: "b"}}, sources: map[string]Endpoint{"ab": {ID: "a-primary", NodeID: "a"}}}
	for _, test := range []struct {
		node, endpoint string
		valid          bool
	}{
		{"a", "", true}, {"a", "a-primary", true}, {"a", "a-secondary", false},
		{"b", "", false}, {"b", "b-primary", false}, {"unused", "", false},
	} {
		t.Run(test.node+"/"+test.endpoint, func(t *testing.T) {
			endpoint, err := in.traceEntry(test.node, test.endpoint)
			if (err == nil) != test.valid || test.valid && endpoint.ID != "a-primary" {
				t.Fatalf("entry: %#v, %v", endpoint, err)
			}
		})
	}
}

func TestRoutingInventoryPreservesOwnerIDsAndLegacyDefaults(t *testing.T) {
	s, r := inventoryProjectionFixture(t)
	read := func(choices []RoutingChoice) routingInput {
		t.Helper()
		input := routingInput{endpoints: map[string]Endpoint{}}
		if err := s.loadRoutingEndpoints(context.Background(), r.identities[1], &input, choices); err != nil {
			t.Fatal(err)
		}
		return input
	}
	comboOnly := []RoutingChoice{{InboundNodeID: "node", InboundEndpointID: "endpoint-1", OutboundNodeID: "node", OutboundEndpointID: "endpoint-3"}}
	if input := read(comboOnly); len(input.byEndpoint) != 0 || r.accountReads != 0 {
		t.Fatal("combo-only route loaded irrelevant PAYG inventory or bypassed combo eligibility")
	}
	full := read(nil)
	if len(full.available) != 24 {
		t.Fatalf("picker lost visible mode-scoped endpoints: %d", len(full.available))
	}
	payg := paygProxyID("endpoint-1", "payg-b")
	hourly := hourlyProxyID("endpoint-3", "hourly-enrollment")
	explicit := []RoutingChoice{{InboundNodeID: "node", InboundEndpointID: payg, OutboundNodeID: "node", OutboundEndpointID: hourly}}
	narrow := read(explicit)
	if len(narrow.byEndpoint) != 2 || narrow.principals[payg].ProxyUserID != 3 || narrow.principals[hourly].ProxyUserID != 4 {
		t.Fatal("selected endpoint identity shifted")
	}
	for _, key := range []string{payg, hourly} {
		if narrow.byEndpoint[key].Name != full.byEndpoint[key].Name || narrow.principals[key].CredentialsCipher != full.principals[key].CredentialsCipher {
			t.Fatal("selection drift", key)
		}
	}
	legacy := read([]RoutingChoice{{InboundNodeID: "node", OutboundNodeID: "node", OutboundEndpointID: payg}})
	if len(legacy.byEndpoint) != len(full.byEndpoint) || legacy.endpoints["node"].ID != full.endpoints["node"].ID {
		t.Fatal("node-only selection changed its deterministic default")
	}
	disabled := r.identities[3]
	disabled.AccessDisabled = true
	r.identities[3] = disabled
	denied := read(explicit)
	if _, found := denied.byEndpoint[payg]; found || len(denied.byEndpoint) != 1 {
		t.Fatal("explicit ID bypassed owner eligibility")
	}
}
