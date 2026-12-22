package xnode

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
)

func (s *Service) loadRoutingEndpoints(ctx context.Context, identity Identity, in *routingInput, choices []RoutingChoice) error {
	in.byEndpoint, in.sources, in.targets = map[string]Endpoint{}, map[string]Endpoint{}, map[string]Endpoint{}
	in.endpointInbounds, in.vertices = map[string]map[string]any{}, map[string]string{}
	in.available = []RoutingEndpoint{}
	in.principals = map[string]Identity{}
	projection := newInventoryProjection(s)
	projection.selection = selectRoutingInventory(choices)
	projection.routingPrincipals = make(map[int64]Identity)
	proxies, _, err := s.memberInventoryWithProjection(ctx, identity.UserID, projection)
	if err != nil {
		return fmt.Errorf("routing endpoint inventory: %w", err)
	}
	published, err := projection.readEndpoints(ctx)
	if err != nil {
		return err
	}
	byID := make(map[string]Endpoint, len(published))
	for _, endpoint := range published {
		byID[endpoint.ID] = endpoint
	}

	for _, proxy := range proxies {
		publishedID := proxy.ID
		principal := identity
		if proxy.PrincipalID != 0 {
			publishedID = proxy.PublishedEndpointID
			principal = projection.routingPrincipals[proxy.PrincipalID]
		}
		endpoint, ok := byID[publishedID]
		if !ok || !endpoint.Enabled {
			continue
		}
		node, err := projection.readNode(ctx, endpoint.NodeID)
		if isMissing(err) {
			continue
		}
		if err != nil {
			return err
		}
		if node.RetiredAt != nil {
			continue
		}
		endpoint.ID = proxy.ID
		in.principals[endpoint.ID] = principal
		in.byEndpoint[endpoint.ID] = endpoint
		in.vertices[routingVertex(endpoint)] = endpoint.NodeID
		if old := in.endpoints[endpoint.NodeID].ID; old == "" || endpoint.ID < old {
			in.endpoints[endpoint.NodeID] = endpoint
		}
		if projection.selection == nil {
			in.available = append(in.available, routingEndpointView(endpoint, true))
		}
	}
	if projection.selection != nil {
		return nil
	}
	sort.Slice(in.available, func(i, j int) bool { return in.available[i].ID < in.available[j].ID })
	global, _ := s.Global(ctx)
	for id := range in.endpoints {
		node, err := projection.readNode(ctx, id)
		if err != nil {
			return err
		}
		warpCapable := s.master != nil && nodeWarpCapable(global, s.master.Capabilities(id))
		in.nodes = append(in.nodes, RoutingNode{ID: id, Name: node.Name, WarpCapable: warpCapable})
	}
	sort.Slice(in.nodes, func(i, j int) bool { return in.nodes[i].Name < in.nodes[j].Name })
	return nil
}

func routingEndpointView(endpoint Endpoint, available bool) RoutingEndpoint {
	mode := "combo"
	if strings.HasPrefix(endpoint.ID, "payg-") {
		mode = "payg"
	} else if strings.HasPrefix(endpoint.ID, "hourly-") {
		mode = "hourly"
	}
	return RoutingEndpoint{Available: available, BillingMode: mode, ID: endpoint.ID, NodeID: endpoint.NodeID, Name: endpoint.Name, Address: endpoint.Address, Port: endpoint.Port}
}

func (in *routingInput) resolveChoices(choices []RoutingChoice) error {
	in.legacy = true
	for _, choice := range choices {
		if !memberTagPattern.MatchString(choice.ID) {
			return ErrInvalid
		}
		kind := choice.OutboundKind
		if kind == "" {
			switch choice.OutboundNodeID {
			case OutboundNodeBlock:
				kind = OutboundKindBlock
			case OutboundNodeWarp:
				kind = OutboundKindWarp
			default:
				kind = OutboundKindNode
			}
		}
		in.legacy = in.legacy && choice.InboundEndpointID == "" && choice.OutboundEndpointID == ""
		source := in.byEndpoint[choice.InboundEndpointID]
		if choice.InboundEndpointID == "" {
			source = in.endpoints[choice.InboundNodeID]
		}
		if source.ID == "" || source.NodeID != choice.InboundNodeID {
			return fmt.Errorf("%w: %w", ErrInvalid, &routingmatch.Diagnostic{Code: "routing_endpoint_unavailable", Rules: []string{choice.ID}})
		}
		choice.InboundEndpointID = source.ID
		choice.OutboundKind = kind
		if kind == OutboundKindBlock || kind == OutboundKindWarp {
			if kind == OutboundKindBlock {
				choice.OutboundNodeID = OutboundNodeBlock
			} else {
				choice.OutboundNodeID = OutboundNodeWarp
			}
			choice.OutboundEndpointID = ""
			in.choices = append(in.choices, choice)
			in.sources[choice.ID] = source
			continue
		}
		if kind != OutboundKindNode || choice.InboundNodeID == choice.OutboundNodeID {
			return ErrInvalid
		}
		target := in.byEndpoint[choice.OutboundEndpointID]
		if choice.OutboundEndpointID == "" {
			target = in.endpoints[choice.OutboundNodeID]
		}
		if target.ID == "" || target.NodeID != choice.OutboundNodeID {
			return fmt.Errorf("%w: %w", ErrInvalid, &routingmatch.Diagnostic{Code: "routing_endpoint_unavailable", Rules: []string{choice.ID}})
		}
		choice.OutboundEndpointID = target.ID
		in.choices = append(in.choices, choice)
		in.sources[choice.ID], in.targets[choice.ID] = source, target
	}
	return nil
}

func routingVertex(endpoint Endpoint) string { return endpoint.NodeID + "\x1f" + endpoint.InboundTag }

func (in routingInput) publicPaths(paths []routingmatch.Path) []routingmatch.Path {
	paths = routingPublicPaths(paths)
	for index := range paths {
		for hop, vertex := range paths[index].Nodes {
			if node := in.vertices[vertex]; node != "" {
				paths[index].Nodes[hop] = node
			}
		}
	}
	return paths
}

func stableRoutingChoices(choices []RoutingChoice) bool {
	for _, choice := range choices {
		if choice.InboundEndpointID == "" {
			return false
		}
		if !isBuiltinOutbound(choice) && choice.OutboundEndpointID == "" {
			return false
		}
	}
	return true
}

// A saved graph needs its own logical endpoints only. An empty endpoint ID
// marks a legacy node-only choice; every eligible endpoint on that node must
// compete for the same deterministic default as the full inventory.
type routingInventorySelection map[string]map[string]bool

func selectRoutingInventory(choices []RoutingChoice) routingInventorySelection {
	if len(choices) == 0 {
		return nil
	} // the member's routing picker needs the full inventory
	nodes := make(routingInventorySelection)
	add := func(node, endpoint string) {
		if nodes[node] == nil {
			nodes[node] = make(map[string]bool)
		}
		nodes[node][endpoint] = true
	}
	for _, choice := range choices {
		add(choice.InboundNodeID, choice.InboundEndpointID)
		if choice.OutboundNodeID != "" && choice.OutboundNodeID != OutboundNodeBlock && choice.OutboundNodeID != OutboundNodeWarp && choice.OutboundKind != OutboundKindBlock && choice.OutboundKind != OutboundKindWarp {
			add(choice.OutboundNodeID, choice.OutboundEndpointID)
		}
	}
	return nodes
}

func (selected routingInventorySelection) includes(node, endpoint string) bool {
	if selected == nil {
		return true
	}
	ids := selected[node]
	return ids[""] || ids[endpoint]
}

// PAYG and hourly logical IDs are generated with these prefixes. A graph
// containing only published combo IDs needs neither paid inventory query.
func (selected routingInventorySelection) hasMode(prefix string) bool {
	if selected == nil {
		return true
	}
	for _, ids := range selected {
		for id := range ids {
			if id == "" || strings.HasPrefix(id, prefix) {
				return true
			}
		}
	}
	return false
}
