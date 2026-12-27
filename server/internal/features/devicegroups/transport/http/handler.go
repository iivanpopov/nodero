package http

import (
	"net/http"
	"server/internal/core/transport/http/middleware"
	devicegroupsservice "server/internal/features/devicegroups/service"

	"github.com/danielgtaylor/huma/v2"
)

type DeviceGroupsHTTPHandler struct {
	service *devicegroupsservice.DeviceGroupsService
}

func NewDeviceGroupsHTTPHandler(service *devicegroupsservice.DeviceGroupsService) *DeviceGroupsHTTPHandler {
	return &DeviceGroupsHTTPHandler{service: service}
}

func (h *DeviceGroupsHTTPHandler) Register(api huma.API, authMiddleware *middleware.AuthMiddleware) {
	sec := []map[string][]string{{middleware.BearerAuthScheme: {}}}
	mw := huma.Middlewares{authMiddleware.Handle}

	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Tags:          []string{"DeviceGroup"},
		Path:          "/workspaces/{workspace_id}/device-groups",
		Summary:       "List workspace device groups",
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Middlewares:   mw,
	}, h.GetDeviceGroups)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		Tags:          []string{"DeviceGroup"},
		Path:          "/workspaces/{workspace_id}/device-groups",
		Summary:       "Create device group",
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Middlewares:   mw,
	}, h.CreateDeviceGroup)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPatch,
		Tags:          []string{"DeviceGroup"},
		Path:          "/workspaces/{workspace_id}/device-groups/{id}",
		Summary:       "Update device group",
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Middlewares:   mw,
	}, h.UpdateDeviceGroup)

	huma.Register(api, huma.Operation{
		Method:        http.MethodDelete,
		Tags:          []string{"DeviceGroup"},
		Path:          "/workspaces/{workspace_id}/device-groups/{id}",
		Summary:       "Delete device group",
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Middlewares:   mw,
	}, h.DeleteDeviceGroup)

	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Tags:          []string{"APIKey"},
		Path:          "/workspaces/{workspace_id}/device-groups/{group_id}/api-keys",
		Summary:       "List device group API keys",
		DefaultStatus: http.StatusOK,
		Security:      sec,
		Middlewares:   mw,
	}, h.GetAPIKeys)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		Tags:          []string{"APIKey"},
		Path:          "/workspaces/{workspace_id}/device-groups/{group_id}/api-keys",
		Summary:       "Create device group API key",
		DefaultStatus: http.StatusCreated,
		Security:      sec,
		Middlewares:   mw,
	}, h.CreateAPIKey)

	huma.Register(api, huma.Operation{
		Method:        http.MethodDelete,
		Tags:          []string{"APIKey"},
		Path:          "/workspaces/{workspace_id}/device-groups/{group_id}/api-keys/{key_id}",
		Summary:       "Delete device group API key",
		DefaultStatus: http.StatusNoContent,
		Security:      sec,
		Middlewares:   mw,
	}, h.DeleteAPIKey)
}
