package xnode

import (
	"context"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/model"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/providerops"
	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
	"time"
)

const RoutingTemplatesKey = "xnode.routing_templates"
const RoutingOperationKind = "xnode_routing"

const (
	OutboundKindNode  = "node"
	OutboundKindBlock = "block"
	OutboundKindWarp  = "warp"
	OutboundNodeBlock = "__block__"
	OutboundNodeWarp  = "__warp__"
)

func isBuiltinOutbound(choice RoutingChoice) bool {
	return choice.OutboundKind == OutboundKindBlock || choice.OutboundKind == OutboundKindWarp ||
		choice.OutboundNodeID == OutboundNodeBlock || choice.OutboundNodeID == OutboundNodeWarp
}

type RoutingTemplate struct {
	ID    string             `json:"id"`
	Name  string             `json:"name"`
	Scope string             `json:"scope,omitempty"`
	Match routingmatch.Match `json:"match"`
}
type RoutingTemplateConfig struct {
	Revision  int64             `json:"revision"`
	Templates []RoutingTemplate `json:"templates"`
}
type RoutingChoice struct {
	ID                 string `json:"id"`
	InboundNodeID      string `json:"inboundNodeId"`
	TemplateID         string `json:"templateId"`
	OutboundKind       string `json:"outboundKind,omitempty"`
	OutboundNodeID     string `json:"outboundNodeId"`
	InboundEndpointID  string `json:"inboundEndpointId,omitempty"`
	OutboundEndpointID string `json:"outboundEndpointId,omitempty"`
}
type RoutingDocument struct {
	LegacyNodes  []string        `json:"legacyNodes,omitempty"`
	Choices      []RoutingChoice `json:"choices"`
	Seed         string          `json:"seed"`
	Dependencies string          `json:"dependencies"`
}
type RoutingPlan struct {
	ProxyUserID    int64           `json:"-"`
	Revision       int64           `json:"revision"`
	Phase          string          `json:"phase"`
	OperationID    string          `json:"operationId,omitempty"`
	Reason         string          `json:"reason,omitempty"`
	Choices        []RoutingChoice `json:"choices"`
	Cipher         string          `json:"-"`
	PreviousCipher string          `json:"-"`
	LegacyCipher   string          `json:"-"`
}
type RoutingView struct {
	Plan             RoutingPlan         `json:"plan"`
	Templates        []RoutingTemplate   `json:"templates"`
	TemplateRevision int64               `json:"templateRevision,omitempty"`
	Nodes            []RoutingNode       `json:"nodes"`
	Paths            []routingmatch.Path `json:"paths"`
	Endpoints        []RoutingEndpoint   `json:"endpoints"`
}
type RoutingNode struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	WarpCapable bool   `json:"warpCapable,omitempty"`
}

type RoutingEndpoint struct {
	BillingMode string `json:"billingMode,omitempty"`
	Available   bool   `json:"available"`
	ID          string `json:"id"`
	NodeID      string `json:"nodeId"`
	Name        string `json:"name"`
	Address     string `json:"address"`
	Port        int    `json:"port"`
}
type routingRepository interface {
	XNodeUnmanagedRoutes(context.Context, time.Time) ([]Customization, error)
	ReplayXNodeRouting(context.Context, string, string, string) (model.OperationReceipt, bool, error)
	XNodeRoutingPlan(context.Context, int64) (RoutingPlan, error)
	XNodeRoutingPlans(context.Context) ([]RoutingPlan, error)
	QueueXNodeRouting(context.Context, RoutingPlan, providerops.CreateInput, time.Time) (model.OperationReceipt, error)
	AdvanceXNodeRouting(context.Context, int64, string, string, string, time.Time) error
	WakeXNodeRouting(context.Context, time.Time) error
}

func (s *Service) routingRepository() (routingRepository, bool) {
	base := s.repo
	for {
		switch r := base.(type) {
		case *compileReads:
			base = r.Repository
		default:
			value, ok := base.(routingRepository)
			return value, ok
		}
	}
}
