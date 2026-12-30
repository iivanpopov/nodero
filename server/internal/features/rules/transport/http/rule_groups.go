package http

import (
	"context"
	"errors"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"
)

type ListRuleGroupsRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
}

type ListRuleGroupsResponse struct {
	Body []RuleGroupDTO
}

func (h *RulesHTTPHandler) ListRuleGroups(ctx context.Context, req *ListRuleGroupsRequest) (*ListRuleGroupsResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	groups, err := h.service.ListRuleGroups(ctx, req.WorkspaceID, session.UserID)
	if err != nil {
		return nil, response.Error(ctx, err, "failed to list rule groups")
	}

	out := make([]RuleGroupDTO, 0, len(groups))
	for _, g := range groups {
		out = append(out, ruleGroupDTOFromDomain(g))
	}
	return &ListRuleGroupsResponse{Body: out}, nil
}

type CreateRuleGroupRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	Body        struct {
		ScheduleInputDTO
		ParentID *int64   `json:"parent_id,omitempty"`
		Name     string   `json:"name" minLength:"1" maxLength:"128"`
		Icon     *IconDTO `json:"icon,omitempty"`
		IsActive *bool    `json:"is_active,omitempty"`
	}
}

type RuleGroupResponse struct {
	Body RuleGroupDTO
}

func (h *RulesHTTPHandler) CreateRuleGroup(ctx context.Context, req *CreateRuleGroupRequest) (*RuleGroupResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	is_active := true
	if req.Body.IsActive != nil {
		is_active = *req.Body.IsActive
	}

	created, err := h.service.CreateRuleGroup(ctx, req.WorkspaceID, session.UserID, req.Body.ParentID, req.Body.Name, iconToDomain(req.Body.Icon), is_active, req.Body.input())
	if err != nil {
		return nil, ruleGroupHTTPError(ctx, err, "workspace or parent rule group not found", "failed to create rule group")
	}

	return &RuleGroupResponse{Body: ruleGroupDTOFromDomain(*created)}, nil
}

type UpdateRuleGroupRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	ID          int64 `path:"id" minimum:"1"`
	Body        struct {
		ScheduleInputDTO
		ParentID *int64   `json:"parent_id,omitempty"`
		Name     string   `json:"name" minLength:"1" maxLength:"128"`
		Icon     *IconDTO `json:"icon,omitempty"`
		IsActive *bool    `json:"is_active,omitempty"`
	}
}

func (h *RulesHTTPHandler) UpdateRuleGroup(ctx context.Context, req *UpdateRuleGroupRequest) (*RuleGroupResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	updated, err := h.service.UpdateRuleGroup(ctx, req.ID, req.WorkspaceID, session.UserID, req.Body.ParentID, req.Body.Name, iconToDomain(req.Body.Icon), req.Body.IsActive, req.Body.input())
	if err != nil {
		return nil, ruleGroupHTTPError(ctx, err, "rule group not found", "failed to update rule group")
	}

	return &RuleGroupResponse{Body: ruleGroupDTOFromDomain(*updated)}, nil
}

type DeleteRuleGroupRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	ID          int64 `path:"id" minimum:"1"`
}

func (h *RulesHTTPHandler) DeleteRuleGroup(ctx context.Context, req *DeleteRuleGroupRequest) (*struct{}, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	if err := h.service.DeleteRuleGroup(ctx, req.ID, req.WorkspaceID, session.UserID); err != nil {
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "rule group not found")
		default:
			return nil, response.Error(ctx, err, "failed to delete rule group")
		}
	}

	return nil, nil
}

func ruleGroupHTTPError(ctx context.Context, err error, notFoundMsg, fallbackMsg string) error {
	switch {
	case errors.Is(err, apperr.ErrConflict):
		return policyError(ctx, err)
	case errors.Is(err, domain.ErrInvalidIcon):
		return response.Error(ctx, err, "invalid icon")
	case errors.Is(err, domain.ErrInvalidRuleGroupName):
		return response.Error(ctx, err, fmt.Sprintf("rule group name must be 1..%d characters", domain.MaxRuleGroupNameLen))
	case errors.Is(err, domain.ErrRuleGroupMaxDepth):
		return response.Error(ctx, err, fmt.Sprintf("rule group nesting cannot exceed depth %d", domain.MaxRuleGroupDepth))
	case errors.Is(err, domain.ErrRuleGroupSelfParent):
		return response.Error(ctx, err, "rule group cannot be its own parent")
	case errors.Is(err, domain.ErrRuleGroupDescendantParent):
		return response.Error(ctx, err, "cannot move rule group inside its own descendant")
	case errors.Is(err, domain.ErrRuleGroupCycle):
		return response.Error(ctx, err, "cycle detected in rule groups")
	case errors.Is(err, apperr.ErrInvalidArgument):
		return response.Error(ctx, err, "invalid rule group input")
	case errors.Is(err, apperr.ErrNotFound):
		return response.Error(ctx, err, notFoundMsg)
	default:
		return response.Error(ctx, err, fallbackMsg)
	}
}
