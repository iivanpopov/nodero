package postgres

import (
	"context"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *RulesRepository) ListRules(ctx context.Context, workspaceID, userID int64) ([]domain.Rule, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).ListRulesByWorkspaceID(opCtx, sqlc.ListRulesByWorkspaceIDParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("list rules: %w", r.mapError(err))
	}

	out := make([]domain.Rule, 0, len(rows))
	for _, row := range rows {
		rule, err := ruleFromListRow(row)
		if err != nil {
			return nil, err
		}
		out = append(out, rule)
	}
	return out, nil
}

func (r *RulesRepository) CountRuleGroups(ctx context.Context, workspaceID int64, groupIDs []int64) (int64, error) {
	if len(groupIDs) == 0 {
		return 0, nil
	}
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	count, err := r.queries(opCtx).CountRuleGroupsByIDs(opCtx, sqlc.CountRuleGroupsByIDsParams{
		WorkspaceID: workspaceID,
		Ids:         groupIDs,
	})
	if err != nil {
		return 0, fmt.Errorf("count rule groups: %w", r.mapError(err))
	}
	return count, nil
}

func (r *RulesRepository) CreateRule(ctx context.Context, workspaceID, userID int64, rule domain.Rule) (*domain.Rule, error) {
	rawCond, err := marshalCondition(rule.Condition)
	if err != nil {
		return nil, err
	}
	rawIcon, err := marshalIcon(rule.Icon)
	if err != nil {
		return nil, err
	}
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).CreateRule(opCtx, sqlc.CreateRuleParams{
		ScheduleID:     rule.Schedule.ScheduleID(),
		ClearSchedule:  rule.Schedule.AlwaysOn(),
		ID:             workspaceID,
		Name:           rule.Name,
		Icon:           rawIcon,
		IsActive:       rule.IsActive,
		Collection:     string(rule.Collection),
		Action:         string(rule.Action),
		ConditionType:  string(rule.ConditionType),
		Condition:      rawCond,
		UserOrGroupSid: rule.UserOrGroupSID,
		UserID:         userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create rule: %w", r.mapError(err))
	}
	created, err := ruleFromCreateRow(row, rule.GroupIDs)
	if err != nil {
		return nil, err
	}
	return &created, nil
}

func (r *RulesRepository) UpdateRule(ctx context.Context, id, workspaceID, userID int64, rule domain.Rule, setSchedule bool) (*domain.Rule, error) {
	rawCond, err := marshalCondition(rule.Condition)
	if err != nil {
		return nil, err
	}
	rawIcon, err := marshalIcon(rule.Icon)
	if err != nil {
		return nil, err
	}
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).UpdateRule(opCtx, sqlc.UpdateRuleParams{
		ScheduleID:     rule.Schedule.ScheduleID(),
		ClearSchedule:  rule.Schedule.AlwaysOn(),
		SetSchedule:    setSchedule,
		Name:           rule.Name,
		Icon:           rawIcon,
		IsActive:       rule.IsActive,
		Collection:     string(rule.Collection),
		Action:         string(rule.Action),
		ConditionType:  string(rule.ConditionType),
		Condition:      rawCond,
		UserOrGroupSid: rule.UserOrGroupSID,
		ID:             id,
		WorkspaceID:    workspaceID,
		UserID:         userID,
	})
	if err != nil {
		return nil, fmt.Errorf("update rule: %w", r.mapError(err))
	}
	updated, err := ruleFromUpdateRow(row, rule.GroupIDs)
	if err != nil {
		return nil, err
	}
	return &updated, nil
}

func (r *RulesRepository) SyncRuleGroups(ctx context.Context, ruleID int64, groupIDs []int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	q := r.queries(opCtx)
	if len(groupIDs) == 0 {
		if _, err := q.DeleteRuleGroupLinksByRuleID(opCtx, ruleID); err != nil {
			return fmt.Errorf("clear rule group links: %w", r.mapError(err))
		}
		return nil
	}

	if err := q.DeleteRuleGroupLinksNotIn(opCtx, sqlc.DeleteRuleGroupLinksNotInParams{
		RuleID:   ruleID,
		GroupIds: groupIDs,
	}); err != nil {
		return fmt.Errorf("prune rule group links: %w", r.mapError(err))
	}

	for _, gid := range groupIDs {
		if err := q.InsertRuleGroupRuleLink(opCtx, sqlc.InsertRuleGroupRuleLinkParams{
			RuleGroupID: gid,
			RuleID:      ruleID,
		}); err != nil {
			return fmt.Errorf("insert rule group link: %w", r.mapError(err))
		}
	}
	return nil
}

func (r *RulesRepository) SyncRuleVariableRefs(ctx context.Context, ruleID int64, variableIDs []int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	q := r.queries(opCtx)
	if err := q.DeleteRuleVariableRefs(opCtx, ruleID); err != nil {
		return fmt.Errorf("clear rule variable refs: %w", r.mapError(err))
	}
	for _, vid := range variableIDs {
		if err := q.InsertRuleVariableRef(opCtx, sqlc.InsertRuleVariableRefParams{
			RuleID:     ruleID,
			VariableID: vid,
		}); err != nil {
			return fmt.Errorf("insert rule variable ref: %w", r.mapError(err))
		}
	}
	return nil
}

func (r *RulesRepository) DeleteRule(ctx context.Context, id, workspaceID, userID int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	q := r.queries(opCtx)
	rows, err := q.DeleteRule(opCtx, sqlc.DeleteRuleParams{
		ID:          id,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return fmt.Errorf("delete rule: %w", r.mapError(err))
	}
	if rows == 0 {
		return fmt.Errorf("delete rule: %w", apperr.ErrNotFound)
	}
	if err := q.DeleteBindingsForRule(opCtx, id); err != nil {
		return fmt.Errorf("delete rule bindings: %w", r.mapError(err))
	}
	if _, err := q.DeleteRuleGroupLinksByRuleID(opCtx, id); err != nil {
		return fmt.Errorf("delete rule links: %w", r.mapError(err))
	}
	return nil
}

func (r *RulesRepository) SetRuleActive(ctx context.Context, workspaceID, userID, id int64, active bool) error {
	ctx, cancel := r.withOpTimeout(ctx)
	defer cancel()
	_, err := r.queries(ctx).SetRuleActive(ctx, sqlc.SetRuleActiveParams{
		WorkspaceID: workspaceID, UserID: userID, ID: id, IsActive: active,
	})
	if err != nil {
		return r.mapError(err)
	}
	return nil
}
