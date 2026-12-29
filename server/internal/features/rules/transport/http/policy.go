package http

import (
	"context"
	"errors"
	"time"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"
	"server/internal/features/rules/compiler"
)

type BindingDTO struct {
	Override   domain.Override `json:"override" enum:"inherit,on,off"`
	ScheduleID *int64          `json:"schedule_id,omitempty" minimum:"1"`
}

type PolicyStateDTO struct {
	Active      bool                `json:"active"`
	InheritedOn bool                `json:"inherited_on"`
	Reason      domain.PolicyReason `json:"reason" enum:"Active,Not attached,Off: rule group,Off: device group,Off: device,Off: rule,Off: schedule"`
	ScheduleID  *int64              `json:"schedule_id,omitempty"`
	Binding     BindingDTO          `json:"binding"`
}

func policyStateDTO(s domain.PolicyState) PolicyStateDTO {
	return PolicyStateDTO{
		Active:      s.Active,
		InheritedOn: s.InheritedOn,
		Reason:      s.Reason,
		ScheduleID:  s.ScheduleID,
		Binding: BindingDTO{
			Override:   s.Binding.Override,
			ScheduleID: s.Binding.ScheduleID,
		},
	}
}

type GroupStateDTO struct {
	Group RuleGroupDTO   `json:"group"`
	State PolicyStateDTO `json:"state"`
}

type RuleStateDTO struct {
	GroupID int64          `json:"group_id"`
	Rule    RuleDTO        `json:"rule"`
	State   PolicyStateDTO `json:"state"`
}

type PolicyRequest struct {
	WorkspaceID int64  `path:"workspace_id" minimum:"1"`
	Scope       string `path:"scope" enum:"device-group,device"`
	ID          int64  `path:"id" minimum:"1"`
}

type PolicyResponse struct {
	Body struct {
		Groups           []GroupStateDTO `json:"groups"`
		Rules            []RuleStateDTO  `json:"rules"`
		CompiledCount    int             `json:"compiled_count"`
		CompilationError string          `json:"compilation_error,omitempty"`
	}
}

func (h *RulesHTTPHandler) GetPolicy(ctx context.Context, req *PolicyRequest) (*PolicyResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}
	policy, err := h.service.ResolvePolicy(ctx, req.WorkspaceID, session.UserID, req.Scope, req.ID, time.Now())
	var result PolicyResponse
	// Keep bindings editable even when the compiled policy exceeds the device cap.
	if problem, ok := errors.AsType[*compiler.TemplateError](err); ok {
		result.Body.CompilationError = problem.Message
	} else if err != nil {
		return nil, policyError(ctx, err)
	}
	result.Body.CompiledCount = len(policy.Compiled)
	result.Body.Groups = make([]GroupStateDTO, 0, len(policy.Groups))
	result.Body.Rules = make([]RuleStateDTO, 0, len(policy.Rules))
	for _, g := range policy.Groups {
		result.Body.Groups = append(result.Body.Groups, GroupStateDTO{
			Group: ruleGroupDTOFromDomain(g.Group),
			State: policyStateDTO(g.State),
		})
	}
	for _, r := range policy.Rules {
		result.Body.Rules = append(result.Body.Rules, RuleStateDTO{
			GroupID: r.GroupID,
			Rule:    ruleDTOFromDomain(r.Rule),
			State:   policyStateDTO(r.State),
		})
	}
	return &result, nil
}

type SetPolicyRequest struct {
	WorkspaceID int64  `path:"workspace_id" minimum:"1"`
	Scope       string `path:"scope" enum:"device-group,device,rule-group"`
	ID          int64  `path:"id" minimum:"1"`
	Body        struct {
		Target   string     `json:"target" enum:"group,rule"`
		TargetID int64      `json:"target_id" minimum:"1"`
		Binding  BindingDTO `json:"binding"`
	}
}

func (h *RulesHTTPHandler) SetPolicy(ctx context.Context, req *SetPolicyRequest) (*struct{}, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}
	b := req.Body.Binding
	err = h.service.SetPolicy(ctx, req.WorkspaceID, session.UserID, req.Scope, req.ID, req.Body.Target, req.Body.TargetID, domain.Binding{
		Override:   b.Override,
		ScheduleID: b.ScheduleID,
	})
	if err != nil {
		return nil, policyError(ctx, err)
	}
	return nil, nil
}

func policyError(ctx context.Context, err error) error {
	switch {
	case errors.Is(err, apperr.ErrInvalidArgument):
		return response.Error(ctx, err, err.Error())
	case errors.Is(err, apperr.ErrConflict):
		return response.Error(ctx, err, "A schedule with this name already exists.")
	case errors.Is(err, apperr.ErrNotFound):
		return response.Error(ctx, err, "Policy target or schedule not found.")
	default:
		return response.Error(ctx, err, "Failed to access policy.")
	}
}
