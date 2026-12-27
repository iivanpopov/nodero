package http

import (
	"net/http"
	"server/internal/core/transport/http/middleware"
	devicesservice "server/internal/features/devices/service"

	"github.com/danielgtaylor/huma/v2"
)

type DevicesHTTPHandler struct {
	service *devicesservice.DevicesService
}

func NewDevicesHTTPHandler(service *devicesservice.DevicesService) *DevicesHTTPHandler {
	return &DevicesHTTPHandler{service: service}
}

func (h *DevicesHTTPHandler) Register(
	api huma.API,
	authMiddleware *middleware.AuthMiddleware,
	apiKeyAuthMiddleware *middleware.APIKeyAuthMiddleware,
) {
	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Tags:          []string{"Device"},
		Path:          "/workspaces/{workspace_id}/device-groups/{group_id}/devices",
		Summary:       "List device group devices",
		DefaultStatus: http.StatusOK,
		Security: []map[string][]string{
			{middleware.BearerAuthScheme: {}},
		},
		Middlewares: huma.Middlewares{authMiddleware.Handle},
	}, h.GetDevices)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPatch,
		Tags:          []string{"Device"},
		Path:          "/workspaces/{workspace_id}/device-groups/{group_id}/devices/{id}",
		Summary:       "Update device note",
		DefaultStatus: http.StatusOK,
		Security: []map[string][]string{
			{middleware.BearerAuthScheme: {}},
		},
		Middlewares: huma.Middlewares{authMiddleware.Handle},
	}, h.UpdateDevice)

	huma.Register(api, huma.Operation{
		Method:        http.MethodDelete,
		Tags:          []string{"Device"},
		Path:          "/workspaces/{workspace_id}/device-groups/{group_id}/devices/{id}",
		Summary:       "Delete device",
		DefaultStatus: http.StatusNoContent,
		Security: []map[string][]string{
			{middleware.BearerAuthScheme: {}},
		},
		Middlewares: huma.Middlewares{authMiddleware.Handle},
	}, h.DeleteDevice)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPatch,
		Tags:          []string{"Device"},
		Path:          "/devices/statuses",
		Summary:       "Sync device statuses",
		DefaultStatus: http.StatusNoContent,
		Security: []map[string][]string{
			{middleware.APIKeyAuthScheme: {}},
		},
		Middlewares: huma.Middlewares{apiKeyAuthMiddleware.Handle},
	}, h.UpdateDeviceStatuses)
}
