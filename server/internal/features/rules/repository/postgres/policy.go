package postgres

import (
	"context"

	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *RulesRepository) ReadPolicyScope(ctx context.Context, workspaceID, id int64, forDevice bool) (domain.PolicyScope, error) {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	groupID, err := r.queries(ctx).ReadPolicyScope(ctx, sqlc.ReadPolicyScopeParams{
		WorkspaceID: workspaceID,
		OwnerID:     id,
		ForDevice:   forDevice,
	})
	if err != nil {
		return domain.PolicyScope{}, r.mapError(err)
	}
	scope := domain.PolicyScope{WorkspaceID: workspaceID, DeviceGroupID: groupID}
	if forDevice {
		scope.DeviceID = id
	}
	return scope, nil
}

func (r *RulesRepository) LockPolicyScope(ctx context.Context, workspaceID, id int64, device bool) (domain.PolicyScope, error) {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	scope := domain.PolicyScope{WorkspaceID: workspaceID}
	q := r.queries(ctx)
	var err error
	if device {
		scope.DeviceID = id
		scope.DeviceGroupID, err = q.PolicyDevice(ctx, sqlc.PolicyDeviceParams{WorkspaceID: workspaceID, ID: id})
	} else {
		scope.DeviceGroupID, err = q.PolicyDeviceGroup(ctx, sqlc.PolicyDeviceGroupParams{
			WorkspaceID: workspaceID,
			ID:          id,
		})
	}
	if err != nil {
		return scope, r.mapError(err)
	}
	return scope, nil
}

func (r *RulesRepository) ListBindings(ctx context.Context, scope domain.PolicyScope) (domain.Bindings, error) {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	q := r.queries(ctx)
	b := domain.Bindings{
		Groups:     map[int64]domain.Binding{},
		GroupRules: map[int64]domain.Binding{},
		Devices:    map[int64]domain.Binding{},
		Rules:      map[int64]domain.Binding{},
	}

	groups, err := q.ListGroupBindings(ctx, scope.DeviceGroupID)
	if err != nil {
		return b, r.mapError(err)
	}
	for _, row := range groups {
		b.Groups[row.RuleGroupID] = domain.Binding{
			Override:      domain.Override(row.Override),
			ScheduleID:    row.ScheduleID,
			ClearSchedule: row.ClearSchedule,
		}
	}

	groupRules, err := q.ListGroupRuleBindings(ctx, scope.DeviceGroupID)
	if err != nil {
		return b, r.mapError(err)
	}
	for _, row := range groupRules {
		b.GroupRules[row.RuleID] = domain.Binding{
			Override:      domain.Override(row.Override),
			ScheduleID:    row.ScheduleID,
			ClearSchedule: row.ClearSchedule,
		}
	}

	if scope.DeviceID == 0 {
		return b, nil
	}

	devices, err := q.ListDeviceBindings(ctx, scope.DeviceID)
	if err != nil {
		return b, r.mapError(err)
	}
	for _, row := range devices {
		b.Devices[row.RuleGroupID] = domain.Binding{
			Override:      domain.Override(row.Override),
			ScheduleID:    row.ScheduleID,
			ClearSchedule: row.ClearSchedule,
		}
	}

	rules, err := q.ListRuleBindings(ctx, scope.DeviceID)
	if err != nil {
		return b, r.mapError(err)
	}
	for _, row := range rules {
		b.Rules[row.RuleID] = domain.Binding{
			Override:      domain.Override(row.Override),
			ScheduleID:    row.ScheduleID,
			ClearSchedule: row.ClearSchedule,
		}
	}

	return b, nil
}

func (r *RulesRepository) SetGroupPolicy(ctx context.Context, workspaceID, id int64, b domain.Binding) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	_, err := r.queries(ctx).SetGroupPolicy(ctx, sqlc.SetGroupPolicyParams{
		WorkspaceID:   workspaceID,
		ID:            id,
		IsActive:      b.Override == domain.OverrideOn,
		ScheduleID:    b.ScheduleID,
		ClearSchedule: b.ClearSchedule,
	})
	if err != nil {
		return r.mapError(err)
	}
	return nil
}

func (r *RulesRepository) SetDeviceGroupRuleGroupBinding(ctx context.Context, scope domain.PolicyScope, ruleGroupID int64, b domain.Binding) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	q := r.queries(ctx)

	if _, err := q.PolicyRuleGroup(ctx, sqlc.PolicyRuleGroupParams{WorkspaceID: scope.WorkspaceID, ID: ruleGroupID}); err != nil {
		return r.mapError(err)
	}

	var err error
	if b.Override == domain.OverrideInherit {
		err = q.RemoveGroupBinding(ctx, sqlc.RemoveGroupBindingParams{
			DeviceGroupID: scope.DeviceGroupID,
			RuleGroupID:   ruleGroupID,
		})
	} else {
		err = q.SetGroupBinding(ctx, sqlc.SetGroupBindingParams{
			DeviceGroupID: scope.DeviceGroupID,
			RuleGroupID:   ruleGroupID,
			Override:      string(b.Override),
			ScheduleID:    b.ScheduleID,
			ClearSchedule: b.ClearSchedule,
		})
	}
	if err != nil {
		return r.mapError(err)
	}
	return nil
}

func (r *RulesRepository) SetDeviceGroupRuleBinding(ctx context.Context, scope domain.PolicyScope, ruleID int64, b domain.Binding) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	q := r.queries(ctx)

	if _, err := q.PolicyRule(ctx, sqlc.PolicyRuleParams{WorkspaceID: scope.WorkspaceID, ID: ruleID}); err != nil {
		return r.mapError(err)
	}

	var err error
	if b.Override == domain.OverrideInherit {
		err = q.RemoveGroupRuleBinding(ctx, sqlc.RemoveGroupRuleBindingParams{
			DeviceGroupID: scope.DeviceGroupID,
			RuleID:        ruleID,
		})
	} else {
		err = q.SetGroupRuleBinding(ctx, sqlc.SetGroupRuleBindingParams{
			DeviceGroupID: scope.DeviceGroupID,
			RuleID:        ruleID,
			Override:      string(b.Override),
			ScheduleID:    b.ScheduleID,
			ClearSchedule: b.ClearSchedule,
		})
	}
	if err != nil {
		return r.mapError(err)
	}
	return nil
}

func (r *RulesRepository) SetDeviceRuleGroupBinding(ctx context.Context, scope domain.PolicyScope, ruleGroupID int64, b domain.Binding) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	q := r.queries(ctx)

	if _, err := q.PolicyRuleGroup(ctx, sqlc.PolicyRuleGroupParams{WorkspaceID: scope.WorkspaceID, ID: ruleGroupID}); err != nil {
		return r.mapError(err)
	}

	var err error
	if b.Override == domain.OverrideInherit {
		err = q.RemoveDeviceBinding(ctx, sqlc.RemoveDeviceBindingParams{
			DeviceID:    scope.DeviceID,
			RuleGroupID: ruleGroupID,
		})
	} else {
		err = q.SetDeviceBinding(ctx, sqlc.SetDeviceBindingParams{
			DeviceID:      scope.DeviceID,
			RuleGroupID:   ruleGroupID,
			Override:      string(b.Override),
			ScheduleID:    b.ScheduleID,
			ClearSchedule: b.ClearSchedule,
		})
	}
	if err != nil {
		return r.mapError(err)
	}
	return nil
}

func (r *RulesRepository) SetDeviceRuleBinding(ctx context.Context, scope domain.PolicyScope, ruleID int64, b domain.Binding) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	q := r.queries(ctx)

	if _, err := q.PolicyRule(ctx, sqlc.PolicyRuleParams{WorkspaceID: scope.WorkspaceID, ID: ruleID}); err != nil {
		return r.mapError(err)
	}

	var err error
	if b.Override == domain.OverrideInherit {
		err = q.RemoveRuleBinding(ctx, sqlc.RemoveRuleBindingParams{
			DeviceID: scope.DeviceID,
			RuleID:   ruleID,
		})
	} else {
		err = q.SetRuleBinding(ctx, sqlc.SetRuleBindingParams{
			DeviceID:      scope.DeviceID,
			RuleID:        ruleID,
			Override:      string(b.Override),
			ScheduleID:    b.ScheduleID,
			ClearSchedule: b.ClearSchedule,
		})
	}
	if err != nil {
		return r.mapError(err)
	}
	return nil
}
