package http

import (
	"context"

	"server/internal/core/domain"
	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"
	"server/internal/features/rules/service"
)

type SchedulePayloadDTO struct {
	Name     string                  `json:"name" minLength:"1" maxLength:"128"`
	Timezone string                  `json:"timezone" minLength:"1" maxLength:"64"`
	Windows  []domain.ScheduleWindow `json:"windows" minItems:"1"`
}

type ScheduleInputDTO struct {
	ScheduleID    *int64              `json:"schedule_id,omitempty" minimum:"1"`
	ClearSchedule *bool               `json:"clear_schedule,omitempty" doc:"True for 24/7, false without an ID to inherit. Omit all schedule fields to keep the current setting."`
	Schedule      *SchedulePayloadDTO `json:"schedule,omitempty"`
}

func (d ScheduleInputDTO) input() service.ScheduleInput {
	input := service.ScheduleInput{ID: d.ScheduleID, Clear: d.ClearSchedule}
	if d.Schedule != nil {
		input.New = &domain.Schedule{Name: d.Schedule.Name, Timezone: d.Schedule.Timezone, Windows: d.Schedule.Windows}
	}
	return input
}

type ScheduleDTO struct {
	ID int64 `json:"id"`
	SchedulePayloadDTO
}

func scheduleDTO(s domain.Schedule) ScheduleDTO {
	return ScheduleDTO{ID: s.ID, SchedulePayloadDTO: SchedulePayloadDTO{Name: s.Name, Timezone: s.Timezone, Windows: s.Windows}}
}

type ListSchedulesRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
}

type ListSchedulesResponse struct{ Body []ScheduleDTO }

func (h *RulesHTTPHandler) ListSchedules(ctx context.Context, req *ListSchedulesRequest) (*ListSchedulesResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}
	schedules, err := h.service.ListSchedules(ctx, req.WorkspaceID, session.UserID)
	if err != nil {
		return nil, policyError(ctx, err)
	}
	result := make([]ScheduleDTO, 0, len(schedules))
	for _, s := range schedules {
		result = append(result, scheduleDTO(s))
	}
	return &ListSchedulesResponse{Body: result}, nil
}

type CreateScheduleRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	Body        SchedulePayloadDTO
}

type UpdateScheduleRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	ID          int64 `path:"id" minimum:"1"`
	Body        SchedulePayloadDTO
}

type ScheduleResponse struct{ Body ScheduleDTO }

func (h *RulesHTTPHandler) CreateSchedule(ctx context.Context, req *CreateScheduleRequest) (*ScheduleResponse, error) {
	return h.saveSchedule(ctx, req.WorkspaceID, 0, req.Body)
}

func (h *RulesHTTPHandler) UpdateSchedule(ctx context.Context, req *UpdateScheduleRequest) (*ScheduleResponse, error) {
	return h.saveSchedule(ctx, req.WorkspaceID, req.ID, req.Body)
}

func (h *RulesHTTPHandler) saveSchedule(ctx context.Context, workspaceID, id int64, b SchedulePayloadDTO) (*ScheduleResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}
	s, err := h.service.SaveSchedule(ctx, workspaceID, session.UserID, domain.Schedule{
		ID:       id,
		Name:     b.Name,
		Timezone: b.Timezone,
		Windows:  b.Windows,
	})
	if err != nil {
		return nil, policyError(ctx, err)
	}
	return &ScheduleResponse{Body: scheduleDTO(s)}, nil
}

type DeleteScheduleRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1"`
	ID          int64 `path:"id" minimum:"1"`
}

func (h *RulesHTTPHandler) DeleteSchedule(ctx context.Context, req *DeleteScheduleRequest) (*struct{}, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}
	if err := h.service.DeleteSchedule(ctx, req.WorkspaceID, session.UserID, req.ID); err != nil {
		return nil, policyError(ctx, err)
	}
	return nil, nil
}
