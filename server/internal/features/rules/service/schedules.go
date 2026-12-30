package service

import (
	"context"
	"fmt"
	"strings"

	"server/internal/core/apperr"
	"server/internal/core/domain"
)

type ScheduleInput struct {
	ID    *int64
	Clear *bool
	New   *domain.Schedule
}

func (input ScheduleInput) isSet() bool {
	return input.ID != nil || input.Clear != nil || input.New != nil
}

func (input ScheduleInput) isClear() bool {
	return input.Clear != nil && *input.Clear
}

func (input ScheduleInput) validate() error {
	hasSchedule := input.ID != nil || input.New != nil
	if (input.ID != nil && input.New != nil) || (hasSchedule && input.isClear()) {
		return fmt.Errorf("%w: choose one schedule option", apperr.ErrInvalidArgument)
	}
	return nil
}

// Called inside the owner's transaction so a failed save cannot leave an unused schedule.
func (s *RulesService) createOrLockSchedule(ctx context.Context, workspaceID int64, input ScheduleInput) (*domain.ScheduleRef, error) {
	if input.New != nil {
		schedule := *input.New
		schedule.ID = 0
		schedule.Name = strings.TrimSpace(schedule.Name)
		if err := schedule.Validate(); err != nil {
			return nil, err
		}
		created, err := s.repo.SaveSchedule(ctx, workspaceID, schedule)
		if err != nil {
			return nil, err
		}
		return &domain.ScheduleRef{ID: &created.ID}, nil
	}
	if input.ID != nil {
		if err := s.repo.LockSchedule(ctx, workspaceID, *input.ID); err != nil {
			return nil, err
		}
		return &domain.ScheduleRef{ID: input.ID}, nil
	}
	if input.isClear() {
		return &domain.ScheduleRef{}, nil
	}
	return nil, nil
}

func (s *RulesService) ListSchedules(ctx context.Context, workspaceID, userID int64) ([]domain.Schedule, error) {
	ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
	}
	return s.repo.ListSchedules(ctx, workspaceID)
}

func (s *RulesService) SaveSchedule(ctx context.Context, workspaceID, userID int64, schedule domain.Schedule) (domain.Schedule, error) {
	schedule.Name = strings.TrimSpace(schedule.Name)
	if err := schedule.Validate(); err != nil {
		return domain.Schedule{}, err
	}
	ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
	if err != nil {
		return domain.Schedule{}, err
	}
	if !ok {
		return domain.Schedule{}, fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
	}
	return s.repo.SaveSchedule(ctx, workspaceID, schedule)
}

func (s *RulesService) DeleteSchedule(ctx context.Context, workspaceID, userID, id int64) error {
	return s.repo.WithinTransaction(ctx, func(ctx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}
		return s.repo.DeleteSchedule(ctx, workspaceID, id)
	})
}
