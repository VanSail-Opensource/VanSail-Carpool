package xnode

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
)

func (s *Service) UpdateOwnedRoutingTemplate(ctx context.Context, userID, templateID string, input MemberRoutingTemplateInput) (MemberRoutingTemplateResult, error) {
	if err := s.requireAdvancedEnabled(ctx, userID); err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	templateID = strings.TrimSpace(templateID)
	if userID == "" || templateID == "" || input.Revision < 0 {
		return MemberRoutingTemplateResult{}, ErrInvalid
	}
	writer, ok := s.repo.(memberRoutingTemplateWriter)
	if !ok {
		return MemberRoutingTemplateResult{}, ErrUnavailable
	}
	template, err := s.validateMemberRoutingTemplate(ctx, templateID, input.Name, input.Match)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	doc, settings, err := s.readDIYSettings(ctx, userID)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	if doc.Revision != input.Revision {
		return MemberRoutingTemplateResult{}, ErrConflict
	}
	index := slices.IndexFunc(settings.RoutingTemplates, func(item RoutingTemplate) bool { return item.ID == templateID })
	if index < 0 {
		return MemberRoutingTemplateResult{}, ErrNotFound
	}
	stored := template
	stored.Scope = ""
	nextList := slices.Clone(settings.RoutingTemplates)
	nextList[index] = stored
	if err = checkMemberTemplatesBudget(nextList); err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	refs, plan, identity, hasPlan, err := s.memberPlanReferencingRules(ctx, userID, templateID)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	if hasPlan && len(refs) > 0 {
		merged, mergeErr := s.mergeWithGlobalTemplates(ctx, nextList)
		if mergeErr != nil {
			return MemberRoutingTemplateResult{}, mergeErr
		}
		if _, graphErr := s.routingInputWithTemplates(ctx, identity, plan.Choices, merged); graphErr != nil {
			return MemberRoutingTemplateResult{}, graphErr
		}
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
	if hasPlan && len(refs) > 0 {
		s.localCompileRevision.Add(1)
		if s.master != nil {
			s.master.wakeState()
		}
	}
	return MemberRoutingTemplateResult{Revision: nextRev, Template: &template, Templates: scopedMemberTemplates(nextList)}, nil
}

func (s *Service) DeleteOwnedRoutingTemplate(ctx context.Context, userID, templateID string, revision int64) (MemberRoutingTemplateResult, error) {
	if err := s.requireAdvancedEnabled(ctx, userID); err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	templateID = strings.TrimSpace(templateID)
	if userID == "" || templateID == "" || revision < 0 {
		return MemberRoutingTemplateResult{}, ErrInvalid
	}
	writer, ok := s.repo.(memberRoutingTemplateWriter)
	if !ok {
		return MemberRoutingTemplateResult{}, ErrUnavailable
	}
	doc, settings, err := s.readDIYSettings(ctx, userID)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	if doc.Revision != revision {
		return MemberRoutingTemplateResult{}, ErrConflict
	}
	index := slices.IndexFunc(settings.RoutingTemplates, func(item RoutingTemplate) bool { return item.ID == templateID })
	if index < 0 {
		return MemberRoutingTemplateResult{}, ErrNotFound
	}
	refs, _, _, hasPlan, err := s.memberPlanReferencingRules(ctx, userID, templateID)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	if hasPlan && len(refs) > 0 {
		return MemberRoutingTemplateResult{}, &RoutingTemplateInUseError{TemplateID: templateID, Rules: refs}
	}
	nextList := append(slices.Clone(settings.RoutingTemplates[:index]), settings.RoutingTemplates[index+1:]...)
	settings.RoutingTemplates = nextList
	cipher, err := s.seal("xnode.diy."+userID, settings)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	nextRev, err := writer.SaveXNodeMemberRoutingTemplates(ctx, userID, revision, cipher)
	if err != nil {
		return MemberRoutingTemplateResult{}, err
	}
	return MemberRoutingTemplateResult{Revision: nextRev, Templates: scopedMemberTemplates(nextList)}, nil
}

func (s *Service) memberPlanReferencingRules(ctx context.Context, userID, templateID string) ([]string, RoutingPlan, Identity, bool, error) {
	identity, err := s.repo.XNodeIdentityByUser(ctx, userID)
	if isMissing(err) {
		return nil, RoutingPlan{}, Identity{}, false, nil
	}
	if err != nil {
		return nil, RoutingPlan{}, Identity{}, false, err
	}
	repo, ok := s.routingRepository()
	if !ok {
		return nil, RoutingPlan{}, identity, false, nil
	}
	plan, err := repo.XNodeRoutingPlan(ctx, identity.ProxyUserID)
	if errors.Is(err, ErrNotFound) {
		return nil, RoutingPlan{}, identity, false, nil
	}
	if err != nil {
		return nil, RoutingPlan{}, identity, false, err
	}
	doc, err := s.routingDocument(plan)
	if err != nil {
		return nil, RoutingPlan{}, identity, false, err
	}
	plan.Choices = doc.Choices
	var refs []string
	for _, choice := range plan.Choices {
		if choice.TemplateID == templateID {
			refs = append(refs, choice.ID)
		}
	}
	return refs, plan, identity, true, nil
}

func (s *Service) mergeWithGlobalTemplates(ctx context.Context, memberTemplates []RoutingTemplate) ([]RoutingTemplate, error) {
	catalog, err := s.RoutingTemplateConfig(ctx)
	if err != nil {
		return nil, err
	}
	globalIDs := make(map[string]bool, len(catalog.Templates))
	out := make([]RoutingTemplate, 0, len(catalog.Templates)+len(memberTemplates))
	for _, item := range catalog.Templates {
		item.Scope = RoutingTemplateScopeGlobal
		globalIDs[item.ID] = true
		out = append(out, item)
	}
	for _, item := range memberTemplates {
		if globalIDs[item.ID] {
			continue
		}
		item.Scope = RoutingTemplateScopeMember
		out = append(out, item)
	}
	return out, nil
}

func checkMemberTemplatesBudget(items []RoutingTemplate) error {
	raw, err := json.Marshal(items)
	if err != nil || len(raw) > maxMemberTemplatesTotalBytes {
		return ErrInvalid
	}
	return nil
}

func scopedMemberTemplates(items []RoutingTemplate) []RoutingTemplate {
	out := make([]RoutingTemplate, 0, len(items))
	for _, item := range items {
		item.Scope = RoutingTemplateScopeMember
		out = append(out, item)
	}
	return out
}
