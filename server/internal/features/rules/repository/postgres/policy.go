package postgres

import (
	"context"

	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *RulesRepository) ReadPolicyScope(ctx context.Context, workspaceID, userID, id int64, forDevice bool) (domain.PolicyScope, error) {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	groupID, err := r.queries(ctx).ReadPolicyScope(ctx, sqlc.ReadPolicyScopeParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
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
	params := sqlc.ListBindingsParams{DeviceGroupID: &scope.DeviceGroupID}
	if scope.DeviceID != 0 {
		params.DeviceID = &scope.DeviceID
	}
	rows, err := r.queries(ctx).ListBindings(ctx, params)
	if err != nil {
		return domain.Bindings{}, r.mapError(err)
	}
	b := domain.Bindings{
		DeviceGroupRuleGroups: map[int64]domain.Binding{},
		DeviceGroupRules:      map[int64]domain.Binding{},
		DeviceRuleGroups:      map[int64]domain.Binding{},
		DeviceRules:           map[int64]domain.Binding{},
	}
	for _, row := range rows {
		binding := domain.Binding{
			Override: domain.Override(row.Override),
			Schedule: scheduleRefFromRow(row.ScheduleID, row.ClearSchedule),
		}
		switch {
		case row.DeviceGroupID != nil && row.RuleGroupID != nil:
			b.DeviceGroupRuleGroups[*row.RuleGroupID] = binding
		case row.DeviceGroupID != nil && row.RuleID != nil:
			b.DeviceGroupRules[*row.RuleID] = binding
		case row.DeviceID != nil && row.RuleGroupID != nil:
			b.DeviceRuleGroups[*row.RuleGroupID] = binding
		case row.DeviceID != nil && row.RuleID != nil:
			b.DeviceRules[*row.RuleID] = binding
		}
	}
	return b, nil
}

func (r *RulesRepository) SetGroupPolicy(ctx context.Context, workspaceID, id int64, schedule *domain.ScheduleRef) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	_, err := r.queries(ctx).SetGroupPolicy(ctx, sqlc.SetGroupPolicyParams{
		WorkspaceID:   workspaceID,
		ID:            id,
		ScheduleID:    schedule.ScheduleID(),
		ClearSchedule: schedule.AlwaysOn(),
	})
	if err != nil {
		return r.mapError(err)
	}
	return nil
}

func (r *RulesRepository) SetBinding(ctx context.Context, scope domain.PolicyScope, targetID int64, forRule bool, b domain.Binding) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	q := r.queries(ctx)

	var err error
	if forRule {
		_, err = q.PolicyRule(ctx, sqlc.PolicyRuleParams{WorkspaceID: scope.WorkspaceID, ID: targetID})
	} else {
		_, err = q.PolicyRuleGroup(ctx, sqlc.PolicyRuleGroupParams{WorkspaceID: scope.WorkspaceID, ID: targetID})
	}
	if err != nil {
		return r.mapError(err)
	}

	var deviceGroupID, deviceID, ruleGroupID, ruleID *int64
	if scope.DeviceID != 0 {
		deviceID = &scope.DeviceID
	} else {
		deviceGroupID = &scope.DeviceGroupID
	}
	if forRule {
		ruleID = &targetID
	} else {
		ruleGroupID = &targetID
	}

	if b.Override == domain.OverrideInherit {
		err = q.RemoveBinding(ctx, sqlc.RemoveBindingParams{
			DeviceGroupID: deviceGroupID,
			DeviceID:      deviceID,
			RuleGroupID:   ruleGroupID,
			RuleID:        ruleID,
		})
	} else {
		err = q.SetBinding(ctx, sqlc.SetBindingParams{
			DeviceGroupID: deviceGroupID,
			DeviceID:      deviceID,
			RuleGroupID:   ruleGroupID,
			RuleID:        ruleID,
			Override:      string(b.Override),
			ScheduleID:    b.Schedule.ScheduleID(),
			ClearSchedule: b.Schedule.AlwaysOn(),
		})
	}
	if err != nil {
		return r.mapError(err)
	}
	return nil
}

func (r *RulesRepository) ResetDescendantBindings(ctx context.Context, scope domain.PolicyScope, rootID int64) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	params := sqlc.ResetDescendantBindingsParams{WorkspaceID: scope.WorkspaceID, RootID: rootID}
	if scope.DeviceID != 0 {
		params.DeviceID = &scope.DeviceID
	} else {
		params.DeviceGroupID = &scope.DeviceGroupID
	}
	_, err := r.queries(ctx).ResetDescendantBindings(ctx, params)
	if err != nil {
		return r.mapError(err)
	}
	return nil
}
