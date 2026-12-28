package http

import (
	"net/http"

	"server/internal/core/transport/http/middleware"
	rulesservice "server/internal/features/rules/service"

	"github.com/danielgtaylor/huma/v2"
)

type RulesHTTPHandler struct {
	service *rulesservice.RulesService
}

func NewRulesHTTPHandler(service *rulesservice.RulesService) *RulesHTTPHandler {
	return &RulesHTTPHandler{service: service}
}

func (h *RulesHTTPHandler) Register(api huma.API, authMiddleware *middleware.AuthMiddleware) {
	sec := []map[string][]string{{middleware.BearerAuthScheme: {}}}
	mw := huma.Middlewares{authMiddleware.Handle}

	// Variables
	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Tags:          []string{"Variable"},
		Path:          "/workspaces/{workspace_id}/variables",
		Summary:       "List workspace and built-in variables",
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Middlewares:   mw,
	}, h.ListVariables)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		Tags:          []string{"Variable"},
		Path:          "/workspaces/{workspace_id}/variables",
		Summary:       "Create variable",
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Middlewares:   mw,
	}, h.CreateVariable)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPatch,
		Tags:          []string{"Variable"},
		Path:          "/workspaces/{workspace_id}/variables/{id}",
		Summary:       "Update variable values",
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Middlewares:   mw,
	}, h.UpdateVariable)

	huma.Register(api, huma.Operation{
		Method:        http.MethodDelete,
		Tags:          []string{"Variable"},
		Path:          "/workspaces/{workspace_id}/variables/{id}",
		Summary:       "Delete variable",
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Middlewares:   mw,
	}, h.DeleteVariable)

	// Rule groups
	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Tags:          []string{"RuleGroup"},
		Path:          "/workspaces/{workspace_id}/rule-groups",
		Summary:       "List rule groups",
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Middlewares:   mw,
	}, h.ListRuleGroups)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		Tags:          []string{"RuleGroup"},
		Path:          "/workspaces/{workspace_id}/rule-groups",
		Summary:       "Create rule group",
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Middlewares:   mw,
	}, h.CreateRuleGroup)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPatch,
		Tags:          []string{"RuleGroup"},
		Path:          "/workspaces/{workspace_id}/rule-groups/{id}",
		Summary:       "Update rule group",
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Middlewares:   mw,
	}, h.UpdateRuleGroup)

	huma.Register(api, huma.Operation{
		Method:        http.MethodDelete,
		Tags:          []string{"RuleGroup"},
		Path:          "/workspaces/{workspace_id}/rule-groups/{id}",
		Summary:       "Delete rule group subtree",
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Middlewares:   mw,
	}, h.DeleteRuleGroup)

	// Rules
	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Tags:          []string{"Rule"},
		Path:          "/workspaces/{workspace_id}/rules",
		Summary:       "List rules",
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Middlewares:   mw,
	}, h.ListRules)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		Tags:          []string{"Rule"},
		Path:          "/workspaces/{workspace_id}/rules",
		Summary:       "Create rule",
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Middlewares:   mw,
	}, h.CreateRule)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPatch,
		Tags:          []string{"Rule"},
		Path:          "/workspaces/{workspace_id}/rules/{id}",
		Summary:       "Update rule",
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Middlewares:   mw,
	}, h.UpdateRule)

	huma.Register(api, huma.Operation{
		Method:        http.MethodDelete,
		Tags:          []string{"Rule"},
		Path:          "/workspaces/{workspace_id}/rules/{id}",
		Summary:       "Delete rule",
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Middlewares:   mw,
	}, h.DeleteRule)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		Tags:          []string{"Rule"},
		Path:          "/workspaces/{workspace_id}/rules/preview",
		Summary:       "Preview compiled rule expansion",
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Middlewares:   mw,
	}, h.PreviewRule)
}
