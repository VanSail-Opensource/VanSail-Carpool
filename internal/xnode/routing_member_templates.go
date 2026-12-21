package xnode

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"slices"
	"strings"

	"github.com/VanSail-Opensource/VanSail-Carpool/internal/routingmatch"
)

type RoutingTemplateInUseError struct {
	TemplateID string
	Rules      []string
}

func (e *RoutingTemplateInUseError) Error() string {
	return "routing template is referenced by active routing choices"
}

type MemberRoutingTemplatesView struct {
	Revision        int64             `json:"revision"`
	Templates       []RoutingTemplate `json:"templates"`
	GlobalTemplates []RoutingTemplate `json:"globalTemplates"`
}

type MemberRoutingTemplateInput struct {
	Revision int64              `json:"revision"`
	ID       string             `json:"id,omitempty"`
	Name     string             `json:"name"`
	Match    routingmatch.Match `json:"match"`
}

type MemberRoutingTemplateResult struct {
	Revision  int64             `json:"revision"`
	Template  *RoutingTemplate  `json:"template,omitempty"`
	Templates []RoutingTemplate `json:"templates"`
}

type memberRoutingTemplateWriter interface {
	SaveXNodeMemberRoutingTemplates(context.Context, string, int64, string) (int64, error)
}

func (s *Service) effectiveRoutingTemplates(ctx context.Context, userID string) ([]RoutingTemplate, int64, error) {
	catalog, err := s.RoutingTemplateConfig(ctx)
	if err != nil {
		return nil, 0, err
	}
	globalIDs := make(map[string]bool, len(catalog.Templates))
	out := make([]RoutingTemplate, 0, len(catalog.Templates))
	for _, item := range catalog.Templates {
		item.Scope = RoutingTemplateScopeGlobal
		globalIDs[item.ID] = true
		out = append(out, item)
	}
	if userID == "" {
		return out, 0, nil
	}
	doc, settings, err := s.readDIYSettings(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	for _, item := range settings.RoutingTemplates {
		if globalIDs[item.ID] {
			continue
		}
		item.Scope = RoutingTemplateScopeMember
		out = append(out, item)
	}
	return out, doc.Revision, nil
}

func (s *Service) OwnedRoutingTemplates(ctx context.Context, userID string) (MemberRoutingTemplatesView, error) {
	if userID == "" {
		return MemberRoutingTemplatesView{}, ErrInvalid
	}
	catalog, err := s.RoutingTemplateConfig(ctx)
	if err != nil {
		return MemberRoutingTemplatesView{}, err
	}
	doc, settings, err := s.readDIYSettings(ctx, userID)
	if err != nil {
		return MemberRoutingTemplatesView{}, err
	}
	globals := make([]RoutingTemplate, 0, len(catalog.Templates))
	for _, item := range catalog.Templates {
		item.Scope = RoutingTemplateScopeGlobal
		globals = append(globals, item)
	}
	members := make([]RoutingTemplate, 0, len(settings.RoutingTemplates))
	for _, item := range settings.RoutingTemplates {
		item.Scope = RoutingTemplateScopeMember
		members = append(members, item)
	}
	return MemberRoutingTemplatesView{Revision: doc.Revision, Templates: members, GlobalTemplates: globals}, nil
}

func (s *Service) CreateOwnedRoutingTemplate(ctx context.Context, userID string, input MemberRoutingTemplateInput) (MemberRoutingTemplateResult, error) {
	if err := s.requireAdvancedEnabled(ctx, userID); err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	if userID == "" || input.Revision < 0 {
		return MemberRoutingTemplateResult{}, ErrInvalid
	}
	writer, ok := s.repo.(memberRoutingTemplateWriter)
	if !ok {
		return MemberRoutingTemplateResult{}, ErrUnavailable
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		buf := make([]byte, 8)
		if _, err := rand.Read(buf); err != nil {
			return MemberRoutingTemplateResult{}, err
		}
		id = "utpl-" + hex.EncodeToString(buf)
	}
	template, err := s.validateMemberRoutingTemplate(ctx, id, input.Name, input.Match)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	catalog, err := s.RoutingTemplateConfig(ctx)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	for _, existing := range catalog.Templates {
		if existing.ID == template.ID {
			return MemberRoutingTemplateResult{}, ErrConflict
		}
	}
	doc, settings, err := s.readDIYSettings(ctx, userID)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	if doc.Revision != input.Revision {
		return MemberRoutingTemplateResult{}, ErrConflict
	}
	if len(settings.RoutingTemplates) >= maxMemberRoutingTemplates {
		return MemberRoutingTemplateResult{}, ErrInvalid
	}
	for _, existing := range settings.RoutingTemplates {
		if existing.ID == template.ID {
			return MemberRoutingTemplateResult{}, ErrConflict
		}
	}
	stored := template
	stored.Scope = ""
	nextList := append(slices.Clone(settings.RoutingTemplates), stored)
	if err = checkMemberTemplatesBudget(nextList); err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	settings.RoutingTemplates = nextList
	cipher, err := s.seal("xnode.diy."+userID, settings)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	nextRev, err := writer.SaveXNodeMemberRoutingTemplates(ctx, userID, input.Revision, cipher)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	return MemberRoutingTemplateResult{Revision: nextRev, Template: &template, Templates: scopedMemberTemplates(nextList)}, nil
}
