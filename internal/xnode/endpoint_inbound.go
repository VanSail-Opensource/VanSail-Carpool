package xnode

import (
	"context"
	"errors"
)

// EndpointMetadata describes the resolved inbound, never an account or secret.
type EndpointMetadata struct {
	Protocol  string `json:"protocol"`
	Transport string `json:"transport"`
	Security  string `json:"security"`
}

func (s *Service) endpointInbound(ctx context.Context, nodeID, tag string) (Node, NodeSettings, map[string]any, error) {
	node, settings, inbounds, err := s.endpointInbounds(ctx, nodeID)
	if err != nil {
		return node, settings, nil, err
	}
	for _, inbound := range inbounds {
		if inbound["tag"] == tag {
			return node, settings, inbound, nil
		}
	}
	return node, settings, nil, ErrInvalid
}

func (s *Service) endpointInbounds(ctx context.Context, nodeID string) (Node, NodeSettings, []map[string]any, error) {
	doc, err := s.routingNodeDocument(ctx, nodeID, false)
	if err != nil {
		return doc.node, doc.settings, nil, err
	}
	return doc.node, doc.settings, doc.clientInbounds, nil
}

func inboundMetadata(inbound map[string]any, settings NodeSettings, tag string) EndpointMetadata {
	stream, _ := inbound["streamSettings"].(map[string]any)
	result := EndpointMetadata{Protocol: stringField(inbound, "protocol"), Transport: stringField(stream, "network"), Security: stringField(stream, "security")}
	if result.Transport == "" || result.Transport == "raw" {
		result.Transport = "tcp"
	}
	if result.Security == "" {
		result.Security = "none"
	}
	if settings.InboundCertificates[tag] != "" {
		result.Security = "tls"
	}
	return result
}

// AdminEndpoints derives display metadata on demand. Member inventories retain
// their existing narrow read path without a second per-endpoint projection.
func (s *Service) AdminEndpoints(ctx context.Context) ([]Endpoint, error) {
	s = s.withCompileReads()
	items, err := s.Endpoints(ctx)
	if err != nil {
		return nil, err
	}
	for i := range items {
		_, settings, inbound, err := s.endpointInbound(ctx, items[i].NodeID, items[i].InboundTag)
		if err != nil && !isMissing(err) && !errors.Is(err, ErrInvalid) {
			return nil, err
		}
		metadata := EndpointMetadata{}
		if err == nil {
			metadata = inboundMetadata(inbound, settings, items[i].InboundTag)
		}
		items[i].Metadata = &metadata
	}
	return items, nil
}
