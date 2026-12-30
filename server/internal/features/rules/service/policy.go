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

func validateBinding(b domain.Binding) error {
	if b.ClearSchedule && b.ScheduleID != nil {
		return fmt.Errorf("%w: schedule_id and clear_schedule cannot both be set", apperr.ErrInvalidArgument)
	}

	switch b.Override {
	case domain.OverrideOn:
		return nil
	case domain.OverrideOff, domain.OverrideInherit:
		if b.ScheduleID != nil || b.ClearSchedule {
			return fmt.Errorf("%w: schedule_id and clear_schedule are not allowed when override is %s", apperr.ErrInvalidArgument, b.Override)
		}
		return nil
	default:
		return fmt.Errorf("%w: invalid override %q", apperr.ErrInvalidArgument, b.Override)
	}
}

func (s *RulesService) SetRuleGroupPolicy(ctx context.Context, workspaceID, userID, id int64, isActive bool, scheduleID *int64, clearSchedule bool) error {
	if clearSchedule && scheduleID != nil {
		return fmt.Errorf("%w: schedule_id and clear_schedule cannot both be set", apperr.ErrInvalidArgument)
	}
	if !isActive && (scheduleID != nil || clearSchedule) {
		return fmt.Errorf("%w: schedule_id and clear_schedule are not allowed on an inactive rule group", apperr.ErrInvalidArgument)
	}

	binding := domain.Binding{
		Override:      domain.OverrideOff,
		ScheduleID:    scheduleID,
		ClearSchedule: clearSchedule,
	}
	if isActive {
		binding.Override = domain.OverrideOn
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
		if scheduleID != nil {
			if err := s.repo.LockSchedule(ctx, workspaceID, *scheduleID); err != nil {
				return err
			}
		}

		return s.repo.SetGroupPolicy(ctx, workspaceID, id, binding)
	})
}

func (s *RulesService) SetDeviceGroupRuleGroupBinding(ctx context.Context, workspaceID, userID, deviceGroupID, ruleGroupID int64, b domain.Binding) error {
	if err := validateBinding(b); err != nil {
		return err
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

		owner, err := s.repo.LockPolicyScope(ctx, workspaceID, deviceGroupID, false)
		if err != nil {
			return err
		}

		return s.repo.SetDeviceGroupRuleGroupBinding(ctx, owner, ruleGroupID, b)
	})
}

func (s *RulesService) SetDeviceGroupRuleBinding(ctx context.Context, workspaceID, userID, deviceGroupID, ruleID int64, b domain.Binding) error {
	if err := validateBinding(b); err != nil {
		return err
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

		owner, err := s.repo.LockPolicyScope(ctx, workspaceID, deviceGroupID, false)
		if err != nil {
			return err
		}

		return s.repo.SetDeviceGroupRuleBinding(ctx, owner, ruleID, b)
	})
}

func (s *RulesService) SetDeviceRuleGroupBinding(ctx context.Context, workspaceID, userID, deviceID, ruleGroupID int64, b domain.Binding) error {
	if err := validateBinding(b); err != nil {
		return err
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

		owner, err := s.repo.LockPolicyScope(ctx, workspaceID, deviceID, true)
		if err != nil {
			return err
		}

		return s.repo.SetDeviceRuleGroupBinding(ctx, owner, ruleGroupID, b)
	})
}

func (s *RulesService) SetDeviceRuleBinding(ctx context.Context, workspaceID, userID, deviceID, ruleID int64, b domain.Binding) error {
	if err := validateBinding(b); err != nil {
		return err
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

		owner, err := s.repo.LockPolicyScope(ctx, workspaceID, deviceID, true)
		if err != nil {
			return err
		}

		return s.repo.SetDeviceRuleBinding(ctx, owner, ruleID, b)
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
