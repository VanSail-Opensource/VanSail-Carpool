package xnode

import "testing"

func TestBuiltinOutboundAccessAndStability(t *testing.T) {
	in := routingInput{
		byEndpoint: map[string]Endpoint{
			"ep-1": {ID: "ep-1", NodeID: "node-a"},
		},
		endpoints: map[string]Endpoint{
			"node-a": {ID: "ep-1", NodeID: "node-a"},
		},
	}
	choices := []RoutingChoice{
		{ID: "blk", InboundNodeID: "node-a", InboundEndpointID: "ep-1", OutboundKind: OutboundKindBlock, OutboundNodeID: OutboundNodeBlock, TemplateID: "t1"},
		{ID: "wrp", InboundNodeID: "node-a", InboundEndpointID: "ep-1", OutboundKind: OutboundKindWarp, OutboundNodeID: OutboundNodeWarp, TemplateID: "t2"},
		{ID: "lost", InboundNodeID: "node-b", InboundEndpointID: "ep-b", OutboundKind: OutboundKindBlock, OutboundNodeID: OutboundNodeBlock, TemplateID: "t1"},
	}
	kept := accessibleRoutingChoices(choices, in, false)
	if len(kept) != 2 || kept[0].ID != "blk" || kept[1].ID != "wrp" {
		t.Fatalf("expected blk and wrp to stay accessible, got %+v", kept)
	}
	if !stableRoutingChoices(kept) {
		t.Fatal("builtin outbound choices with inboundEndpointId must be considered stable")
	}
	if stableRoutingChoices([]RoutingChoice{{ID: "legacy", InboundNodeID: "node-a", OutboundKind: OutboundKindBlock, OutboundNodeID: OutboundNodeBlock}}) {
		t.Fatal("builtin choice without inboundEndpointId must remain unstable")
	}
}
