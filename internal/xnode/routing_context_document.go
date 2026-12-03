package xnode

import (
	"context"
	"encoding/json"
)

// Routing proofs and dependency digests must observe the same shared snippets
// as native compilation. IDs alone do not capture edits to a saved snippet.
func (s *Service) routingContextDocument(ctx context.Context, config Configuration) (map[string]any, json.RawMessage, error) {
	native, err := s.expandedRoutingDocument(ctx, config)
	if err != nil {
		return nil, nil, err
	}
	raw, err := json.Marshal(native)
	return native, raw, err
}

func (s *Service) expandedRoutingDocument(ctx context.Context, config Configuration) (map[string]any, error) {
	var native map[string]any
	if json.Unmarshal(config.Document, &native) != nil || native == nil {
		return nil, ErrInvalid
	}
	for _, id := range config.SnippetIDs {
		snippet, err := s.repo.XNodeSnippet(ctx, id)
		if err != nil {
			return nil, err
		}
		var objects []any
		if err := s.open("xnode.snippet."+id, snippet.DocumentCipher, &objects); err != nil {
			return nil, err
		}
		if err := appendSharedSnippet(native, snippet.Kind, objects); err != nil {
			return nil, err
		}
	}
	return native, nil
}

// routingNodeDocument is read-only after loading, apart from lazily encoding
// its dependency proof. Account projection constructs separate client maps.
type routingNodeDocument struct {
	node           Node
	settings       NodeSettings
	native         map[string]any
	clientInbounds []map[string]any
	canonical      json.RawMessage
	snippetIDs     []string
}

func (s *Service) routingNodeDocument(ctx context.Context, nodeID string, proof bool) (*routingNodeDocument, error) {
	reads, _ := s.repo.(*compileReads)
	if reads != nil {
		if doc := reads.routingDocuments[nodeID]; doc != nil {
			if err := ctx.Err(); err != nil {
				return doc, err
			}
			if proof && doc.canonical == nil {
				var err error
				doc.canonical, err = json.Marshal(doc.native)
				if err != nil {
					return doc, err
				}
			}
			return doc, nil
		}
	}
	doc := &routingNodeDocument{}
	node, settings, err := s.Node(ctx, nodeID)
	doc.node, doc.settings = node, settings
	if err != nil {
		return doc, err
	}
	config, err := s.ResolveConfiguration(ctx, node.ConfigID)
	if err != nil {
		return doc, err
	}
	doc.snippetIDs = config.SnippetIDs
	if proof {
		doc.native, doc.canonical, err = s.routingContextDocument(ctx, config)
	} else {
		doc.native, err = s.expandedRoutingDocument(ctx, config)
	}
	if err != nil {
		return doc, err
	}
	doc.clientInbounds = []map[string]any{}
	inbounds, _ := doc.native["inbounds"].([]any)
	for _, raw := range inbounds {
		inbound, _ := raw.(map[string]any)
		switch stringField(inbound, "protocol") {
		case "vless", "vmess", "trojan", "shadowsocks", "hysteria", "socks", "http", "mixed":
			doc.clientInbounds = append(doc.clientInbounds, inbound)
		}
	}
	if reads != nil {
		if reads.routingDocuments == nil {
			reads.routingDocuments = make(map[string]*routingNodeDocument)
		}
		reads.routingDocuments[nodeID] = doc
	}
	return doc, nil
}
