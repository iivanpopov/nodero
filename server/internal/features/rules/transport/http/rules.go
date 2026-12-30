package http

import (
	"context"
	"errors"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"
	"server/internal/features/rules/compiler"
)

type ListRulesRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
}

type ListRulesResponse struct {
	Body []RuleDTO
}

func (h *RulesHTTPHandler) ListRules(ctx context.Context, req *ListRulesRequest) (*ListRulesResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	rules, err := h.service.ListRules(ctx, req.WorkspaceID, session.UserID)
	if err != nil {
		return nil, response.Error(ctx, err, "failed to list rules")
	}

	out := make([]RuleDTO, 0, len(rules))
	for _, r := range rules {
		out = append(out, ruleDTOFromDomain(r))
	}
	return &ListRulesResponse{Body: out}, nil
}

type RulePayloadDTO struct {
	ScheduleInputDTO
	Name           string                   `json:"name" minLength:"1" maxLength:"128"`
	Icon           *IconDTO                 `json:"icon,omitempty"`
	IsActive       *bool                    `json:"is_active,omitempty"`
	Collection     domain.RuleCollection    `json:"collection" enum:"exe,script,msi,appx"`
	Action         domain.RuleAction        `json:"action" enum:"allow,deny"`
	ConditionType  domain.RuleConditionType `json:"condition_type" enum:"path,publisher,hash"`
	Condition      RuleConditionDTO         `json:"condition"`
	UserOrGroupSID string                   `json:"user_or_group_sid,omitempty" maxLength:"64"`
	GroupIDs       []int64                  `json:"group_ids,omitempty"`
}

func payloadToDomain(p RulePayloadDTO) domain.Rule {
	is_active := true
	if p.IsActive != nil {
		is_active = *p.IsActive
	}
	return domain.Rule{
		Name:           p.Name,
		Icon:           iconToDomain(p.Icon),
		IsActive:       is_active,
		Collection:     p.Collection,
		Action:         p.Action,
		ConditionType:  p.ConditionType,
		Condition:      conditionToDomain(p.Condition),
		UserOrGroupSID: p.UserOrGroupSID,
		GroupIDs:       p.GroupIDs,
	}
}

type CreateRuleRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	Body        RulePayloadDTO
}

type RuleResponse struct {
	Body RuleDTO
}

func (h *RulesHTTPHandler) CreateRule(ctx context.Context, req *CreateRuleRequest) (*RuleResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	created, err := h.service.CreateRule(ctx, req.WorkspaceID, session.UserID, payloadToDomain(req.Body), req.Body.input())
	if err != nil {
		return nil, ruleHTTPError(ctx, err, "workspace not found", "failed to create rule")
	}

	return &RuleResponse{Body: ruleDTOFromDomain(*created)}, nil
}

type UpdateRuleRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	ID          int64 `path:"id" minimum:"1"`
	Body        RulePayloadDTO
}

func (h *RulesHTTPHandler) UpdateRule(ctx context.Context, req *UpdateRuleRequest) (*RuleResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	updated, err := h.service.UpdateRule(ctx, req.ID, req.WorkspaceID, session.UserID, payloadToDomain(req.Body), req.Body.input())
	if err != nil {
		return nil, ruleHTTPError(ctx, err, "rule not found", "failed to update rule")
	}

	return &RuleResponse{Body: ruleDTOFromDomain(*updated)}, nil
}

type DeleteRuleRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	ID          int64 `path:"id" minimum:"1"`
}

func (h *RulesHTTPHandler) DeleteRule(ctx context.Context, req *DeleteRuleRequest) (*struct{}, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	if err := h.service.DeleteRule(ctx, req.ID, req.WorkspaceID, session.UserID); err != nil {
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "rule not found")
		default:
			return nil, response.Error(ctx, err, "failed to delete rule")
		}
	}

	return nil, nil
}

type PreviewRulePayloadDTO struct {
	Name           string                   `json:"name,omitempty" maxLength:"128"`
	Icon           *IconDTO                 `json:"icon,omitempty"`
	IsActive       *bool                    `json:"is_active,omitempty"`
	Collection     domain.RuleCollection    `json:"collection" enum:"exe,script,msi,appx"`
	Action         domain.RuleAction        `json:"action" enum:"allow,deny"`
	ConditionType  domain.RuleConditionType `json:"condition_type" enum:"path,publisher,hash"`
	Condition      RuleConditionDTO         `json:"condition"`
	UserOrGroupSID string                   `json:"user_or_group_sid,omitempty" maxLength:"64"`
	GroupIDs       []int64                  `json:"group_ids,omitempty"`
}

func previewPayloadToDomain(p PreviewRulePayloadDTO) domain.Rule {
	is_active := true
	if p.IsActive != nil {
		is_active = *p.IsActive
	}
	return domain.Rule{
		Name:           p.Name,
		Icon:           iconToDomain(p.Icon),
		IsActive:       is_active,
		Collection:     p.Collection,
		Action:         p.Action,
		ConditionType:  p.ConditionType,
		Condition:      conditionToDomain(p.Condition),
		UserOrGroupSID: p.UserOrGroupSID,
		GroupIDs:       p.GroupIDs,
	}
}

type PreviewRuleRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	Body        PreviewRulePayloadDTO
}

type PreviewRuleResponse struct {
	Body struct {
		Count    int               `json:"count"`
		MaxCount int               `json:"max_count"`
		Rules    []CompiledRuleDTO `json:"rules"`
	}
}

func (h *RulesHTTPHandler) PreviewRule(ctx context.Context, req *PreviewRuleRequest) (*PreviewRuleResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	compiled, err := h.service.PreviewRule(ctx, req.WorkspaceID, session.UserID, previewPayloadToDomain(req.Body))
	if err != nil {
		return nil, ruleHTTPError(ctx, err, "workspace not found", "failed to preview rule")
	}

	items := make([]CompiledRuleDTO, 0, len(compiled))
	for _, cr := range compiled {
		items = append(items, compiledRuleDTOFromDomain(cr))
	}

	var resp PreviewRuleResponse
	resp.Body.Count = len(items)
	resp.Body.MaxCount = domain.MaxTemplateFanOut
	resp.Body.Rules = items
	return &resp, nil
}

func ruleHTTPError(ctx context.Context, err error, notFoundMsg, fallbackMsg string) error {
	if tmplErr, ok := errors.AsType[*compiler.TemplateError](err); ok {
		return response.Error(ctx, err, tmplErr.Message)
	}
	if unknownVar, ok := errors.AsType[*domain.UnknownVariableError](err); ok {
		return response.Error(ctx, err, unknownVar.Error())
	}
	switch {
	case errors.Is(err, apperr.ErrConflict):
		return policyError(ctx, err)
	case errors.Is(err, domain.ErrInvalidIcon):
		return response.Error(ctx, err, "invalid icon")
	case errors.Is(err, domain.ErrRuleGroupMissing):
		return response.Error(ctx, err, "one or more rule groups do not exist in this workspace")
	case errors.Is(err, domain.ErrInvalidGroupID):
		return response.Error(ctx, err, "group_ids must contain only positive integers")
	case errors.Is(err, apperr.ErrInvalidArgument):
		return response.Error(ctx, err, "invalid rule input")
	case errors.Is(err, apperr.ErrNotFound):
		return response.Error(ctx, err, notFoundMsg)
	default:
		return response.Error(ctx, err, fallbackMsg)
	}
}
