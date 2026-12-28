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

type ListVariablesRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
}

type ListVariablesResponse struct {
	Body struct {
		Builtins  []BuiltinVariableDTO `json:"builtins"`
		Variables []VariableDTO        `json:"variables"`
	}
}

func (h *RulesHTTPHandler) ListVariables(ctx context.Context, req *ListVariablesRequest) (*ListVariablesResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	vars, err := h.service.ListVariables(ctx, req.WorkspaceID, session.UserID)
	if err != nil {
		return nil, response.Error(ctx, err, "failed to list variables")
	}

	items := make([]VariableDTO, 0, len(vars))
	for _, variable := range vars {
		items = append(items, variableDTOFromDomain(variable))
	}

	var resp ListVariablesResponse
	resp.Body.Builtins = builtinVariablesDTO()
	resp.Body.Variables = items
	return &resp, nil
}

type CreateVariableRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	Body        struct {
		Name   string   `json:"name" minLength:"1" maxLength:"64"`
		Values []string `json:"values" minItems:"1" maxItems:"64" maxLength:"512"`
	}
}

type VariableResponse struct {
	Body VariableDTO
}

func (h *RulesHTTPHandler) CreateVariable(ctx context.Context, req *CreateVariableRequest) (*VariableResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	created, err := h.service.CreateVariable(ctx, req.WorkspaceID, session.UserID, req.Body.Name, req.Body.Values)
	if err != nil {
		return nil, variableHTTPError(ctx, err, "workspace not found", "failed to create variable")
	}

	return &VariableResponse{Body: variableDTOFromDomain(*created)}, nil
}

type UpdateVariableRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	ID          int64 `path:"id" minimum:"1"`
	Body        struct {
		Values []string `json:"values" minItems:"1" maxItems:"64" maxLength:"512"`
	}
}

func (h *RulesHTTPHandler) UpdateVariable(ctx context.Context, req *UpdateVariableRequest) (*VariableResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	updated, err := h.service.UpdateVariable(ctx, req.ID, req.WorkspaceID, session.UserID, req.Body.Values)
	if err != nil {
		return nil, variableHTTPError(ctx, err, "variable not found", "failed to update variable")
	}

	return &VariableResponse{Body: variableDTOFromDomain(*updated)}, nil
}

type DeleteVariableRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	ID          int64 `path:"id" minimum:"1"`
}

func (h *RulesHTTPHandler) DeleteVariable(ctx context.Context, req *DeleteVariableRequest) (*struct{}, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	if err := h.service.DeleteVariable(ctx, req.ID, req.WorkspaceID, session.UserID); err != nil {
		return nil, variableHTTPError(ctx, err, "variable not found", "failed to delete variable")
	}

	return nil, nil
}

func variableHTTPError(ctx context.Context, err error, notFoundMsg, fallbackMsg string) error {
	if tmplErr, ok := errors.AsType[*compiler.TemplateError](err); ok {
		return response.Error(ctx, err, tmplErr.Message)
	}
	if inUse, ok := errors.AsType[*domain.VariableInUseError](err); ok {
		return response.Error(ctx, err, inUse.Error())
	}
	switch {
	case errors.Is(err, apperr.ErrInvalidArgument):
		return response.Error(ctx, err, "invalid variable input")
	case errors.Is(err, apperr.ErrConflict):
		return response.Error(ctx, err, "variable with this name already exists")
	case errors.Is(err, apperr.ErrNotFound):
		return response.Error(ctx, err, notFoundMsg)
	default:
		return response.Error(ctx, err, fallbackMsg)
	}
}
