package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/features/rules/compiler"
)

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

func (s *RulesService) SetPolicy(ctx context.Context, workspaceID, userID int64, scope string, id int64, target string, targetID int64, b domain.Binding) error {
	if scope != "device" && scope != "device-group" && scope != "rule-group" {
		return apperr.ErrInvalidArgument
	}
	if target != "group" && target != "rule" || target == "rule" && scope != "device" {
		return apperr.ErrInvalidArgument
	}
	switch b.Override {
	case domain.OverrideInherit:
		if scope == "rule-group" || b.ScheduleID != nil {
			return apperr.ErrInvalidArgument
		}
	case domain.OverrideOn, domain.OverrideOff:
	default:
		return apperr.ErrInvalidArgument
	}
	return s.repo.WithinTransaction(ctx, func(ctx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}
		// Hold the schedule until commit so a concurrent delete cannot leave a stale link.
		if b.ScheduleID != nil {
			if err := s.repo.LockSchedule(ctx, workspaceID, *b.ScheduleID); err != nil {
				return err
			}
		}
		if scope == "rule-group" {
			if targetID != id {
				return apperr.ErrInvalidArgument
			}
			return s.repo.SetGroupPolicy(ctx, workspaceID, id, b)
		}
		owner, err := s.repo.LockPolicyScope(ctx, workspaceID, id, scope == "device")
		if err != nil {
			return err
		}
		return s.repo.SetBinding(ctx, owner, targetID, target == "rule", b)
	})
}

type policySnapshot struct {
	bindings  domain.Bindings
	groups    []domain.RuleGroup
	rules     []domain.Rule
	schedules []domain.Schedule
	variables map[string][]string
}

func (s *RulesService) readPolicySnapshot(ctx context.Context, workspaceID, userID, id int64, forDevice bool) (policySnapshot, error) {
	var snapshot policySnapshot
	err := s.repo.WithinReadSnapshot(ctx, func(ctx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}
		owner, err := s.repo.ReadPolicyScope(ctx, workspaceID, id, forDevice)
		if err != nil {
			return err
		}
		snapshot.bindings, err = s.repo.ListBindings(ctx, owner)
		if err != nil {
			return err
		}
		snapshot.groups, err = s.repo.ListRuleGroups(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		snapshot.rules, err = s.repo.ListRules(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		snapshot.schedules, err = s.repo.ListSchedules(ctx, workspaceID)
		if err != nil {
			return err
		}
		snapshot.variables, err = s.repo.GetVariablesMap(ctx, workspaceID)
		return err
	})
	return snapshot, err
}

func (s *RulesService) ResolvePolicy(ctx context.Context, workspaceID, userID int64, scope string, id int64, at time.Time) (domain.Policy, error) {
	if scope != "device" && scope != "device-group" {
		return domain.Policy{}, apperr.ErrInvalidArgument
	}
	forDevice := scope == "device"
	snapshot, err := s.readPolicySnapshot(ctx, workspaceID, userID, id, forDevice)
	if err != nil {
		return domain.Policy{}, err
	}

	resolver := policyResolver{
		bindings:        snapshot.bindings,
		forDevice:       forDevice,
		activeSchedules: make(map[int64]bool),
	}
	for _, schedule := range snapshot.schedules {
		if schedule.ActiveAt(at) {
			resolver.activeSchedules[schedule.ID] = true
		}
	}
	policy, selected := resolver.resolve(snapshot.groups, snapshot.rules)
	policy.Compiled, err = compiler.CompilePolicy(selected, snapshot.variables)
	return policy, err
}
