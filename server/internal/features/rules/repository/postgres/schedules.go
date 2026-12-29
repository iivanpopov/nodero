package postgres

import (
	"context"
	"encoding/json"

	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func scheduleFromRow(row sqlc.Schedule) (domain.Schedule, error) {
	s := domain.Schedule{ID: row.ID, Name: row.Name, Timezone: row.Timezone}
	err := json.Unmarshal(row.Windows, &s.Windows)
	return s, err
}

func (r *RulesRepository) ListSchedules(ctx context.Context, workspaceID int64) ([]domain.Schedule, error) {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	rows, err := r.queries(ctx).ListSchedules(ctx, workspaceID)
	if err != nil {
		return nil, r.mapError(err)
	}
	result := make([]domain.Schedule, 0, len(rows))
	for _, row := range rows {
		s, err := scheduleFromRow(row)
		if err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, nil
}

func (r *RulesRepository) SaveSchedule(ctx context.Context, workspaceID int64, s domain.Schedule) (domain.Schedule, error) {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	raw, err := json.Marshal(s.Windows)
	if err != nil {
		return domain.Schedule{}, err
	}
	q := r.queries(ctx)
	var row sqlc.Schedule
	if s.ID == 0 {
		row, err = q.CreateSchedule(ctx, sqlc.CreateScheduleParams{
			WorkspaceID: workspaceID,
			Name:        s.Name,
			Timezone:    s.Timezone,
			Windows:     raw,
		})
	} else {
		row, err = q.UpdateSchedule(ctx, sqlc.UpdateScheduleParams{
			WorkspaceID: workspaceID,
			ID:          s.ID,
			Name:        s.Name,
			Timezone:    s.Timezone,
			Windows:     raw,
		})
	}
	if err != nil {
		return domain.Schedule{}, r.mapError(err)
	}
	return scheduleFromRow(row)
}

func (r *RulesRepository) DeleteSchedule(ctx context.Context, workspaceID, id int64) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	q := r.queries(ctx)
	if _, err := q.DeleteSchedule(ctx, sqlc.DeleteScheduleParams{WorkspaceID: workspaceID, ID: id}); err != nil {
		return r.mapError(err)
	}
	if err := q.UnlinkSchedule(ctx, &id); err != nil {
		return r.mapError(err)
	}
	return nil
}

func (r *RulesRepository) LockSchedule(ctx context.Context, workspaceID, id int64) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	_, err := r.queries(ctx).LockSchedule(ctx, sqlc.LockScheduleParams{WorkspaceID: workspaceID, ID: id})
	if err != nil {
		return r.mapError(err)
	}
	return nil
}
