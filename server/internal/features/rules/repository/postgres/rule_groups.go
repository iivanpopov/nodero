package postgres

import (
	"context"
	"fmt"

	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *RulesRepository) ListRuleGroups(ctx context.Context, workspaceID, userID int64) ([]domain.RuleGroup, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).ListRuleGroupsByWorkspaceID(opCtx, sqlc.ListRuleGroupsByWorkspaceIDParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("list rule groups: %w", r.mapError(err))
	}
	out := make([]domain.RuleGroup, 0, len(rows))
	for _, row := range rows {
		group, err := ruleGroupFromListRow(row)
		if err != nil {
			return nil, err
		}
		out = append(out, group)
	}
	return out, nil
}

func (r *RulesRepository) LockRuleGroupTree(ctx context.Context, workspaceID int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	if err := r.queries(opCtx).LockWorkspaceRuleGroupsTree(opCtx, workspaceID); err != nil {
		return fmt.Errorf("lock rule group tree: %w", r.mapError(err))
	}
	return nil
}

func (r *RulesRepository) GetRuleGroupTree(ctx context.Context, workspaceID int64) ([]domain.RuleGroupNode, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).GetRuleGroupTree(opCtx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("get rule group tree: %w", r.mapError(err))
	}
	out := make([]domain.RuleGroupNode, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.RuleGroupNode{ID: row.ID, ParentID: row.ParentID})
	}
	return out, nil
}

func (r *RulesRepository) CreateRuleGroup(ctx context.Context, workspaceID, userID int64, parentID *int64, name string, icon *domain.Icon, is_active bool) (*domain.RuleGroup, error) {
	rawIcon, err := marshalIcon(icon)
	if err != nil {
		return nil, err
	}
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).CreateRuleGroup(opCtx, sqlc.CreateRuleGroupParams{
		ID:       workspaceID,
		ParentID: parentID,
		Name:     name,
		Icon:     rawIcon,
		IsActive: is_active,
		UserID:   userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create rule group: %w", r.mapError(err))
	}
	group, err := ruleGroupFromCreateRow(row)
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *RulesRepository) UpdateRuleGroup(ctx context.Context, id, workspaceID, userID int64, parentID *int64, name string, icon *domain.Icon, is_active bool) (*domain.RuleGroup, error) {
	rawIcon, err := marshalIcon(icon)
	if err != nil {
		return nil, err
	}
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).UpdateRuleGroup(opCtx, sqlc.UpdateRuleGroupParams{
		ParentID:    parentID,
		Name:        name,
		Icon:        rawIcon,
		IsActive:    is_active,
		ID:          id,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("update rule group: %w", r.mapError(err))
	}
	group, err := ruleGroupFromUpdateRow(row)
	if err != nil {
		return nil, err
	}
	return &group, nil
}

func (r *RulesRepository) DeleteRuleGroups(ctx context.Context, workspaceID int64, ids []int64) (int64, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	q := r.queries(opCtx)
	if _, err := q.DeleteRuleGroupLinksByGroupIDs(opCtx, ids); err != nil {
		return 0, fmt.Errorf("delete rule group links: %w", r.mapError(err))
	}
	rows, err := q.DeleteRuleGroupsByIDs(opCtx, sqlc.DeleteRuleGroupsByIDsParams{
		WorkspaceID: workspaceID,
		Ids:         ids,
	})
	if err != nil {
		return 0, fmt.Errorf("delete rule groups: %w", r.mapError(err))
	}
	if err := q.DeleteBindingsForRuleGroups(opCtx, ids); err != nil {
		return 0, fmt.Errorf("delete group bindings: %w", r.mapError(err))
	}
	return rows, nil
}
