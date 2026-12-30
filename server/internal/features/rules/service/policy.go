package service

import (
	"context"
	"fmt"
	"time"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/features/rules/compiler"
)

func validateBinding(b domain.Binding) error {
	switch b.Override {
	case domain.OverrideOn:
		return nil
	case domain.OverrideOff, domain.OverrideInherit:
		if b.Schedule != nil {
			return fmt.Errorf("%w: schedule_id and clear_schedule are not allowed when override is %s", apperr.ErrInvalidArgument, b.Override)
		}
		return nil
	default:
		return fmt.Errorf("%w: invalid override %q", apperr.ErrInvalidArgument, b.Override)
	}
}

func (s *RulesService) SetRuleGroupPolicy(ctx context.Context, workspaceID, userID, id int64, input ScheduleInput) error {
	if !input.isSet() {
		return fmt.Errorf("%w: choose one schedule option", apperr.ErrInvalidArgument)
	}
	if err := input.validate(); err != nil {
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

		schedule, err := s.createOrLockSchedule(ctx, workspaceID, input)
		if err != nil {
			return err
		}
		return s.repo.SetGroupPolicy(ctx, workspaceID, id, schedule)
	})
}

func (s *RulesService) ResetDescendantBindings(ctx context.Context, workspaceID, userID int64, scope string, ownerID, rootID int64) error {
	if scope != "device" && scope != "device-group" {
		return apperr.ErrInvalidArgument
	}
	return s.repo.WithinTransaction(ctx, func(ctx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return apperr.ErrNotFound
		}
		if err := s.repo.LockRuleGroupTree(ctx, workspaceID); err != nil {
			return err
		}
		owner, err := s.repo.LockPolicyScope(ctx, workspaceID, ownerID, scope == "device")
		if err != nil {
			return err
		}
		return s.repo.ResetDescendantBindings(ctx, owner, rootID)
	})
}

func (s *RulesService) SetBinding(ctx context.Context, workspaceID, userID, ownerID int64, forDevice bool, targetID int64, forRule bool, b domain.Binding) error {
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
		if id := b.Schedule.ScheduleID(); id != nil {
			if err := s.repo.LockSchedule(ctx, workspaceID, *id); err != nil {
				return err
			}
		}
		owner, err := s.repo.LockPolicyScope(ctx, workspaceID, ownerID, forDevice)
		if err != nil {
			return err
		}
		return s.repo.SetBinding(ctx, owner, targetID, forRule, b)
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
		owner, err := s.repo.ReadPolicyScope(ctx, workspaceID, userID, id, forDevice)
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
