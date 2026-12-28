package postgres

import (
	"context"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *RulesRepository) IsWorkspaceMember(ctx context.Context, workspaceID, userID int64) (bool, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	ok, err := r.queries(opCtx).IsWorkspaceMember(opCtx, sqlc.IsWorkspaceMemberParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return false, fmt.Errorf("check workspace member: %w", r.mapError(err))
	}
	return ok, nil
}

func (r *RulesRepository) ListVariables(ctx context.Context, workspaceID, userID int64) ([]domain.Variable, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).ListVariablesByWorkspaceID(opCtx, sqlc.ListVariablesByWorkspaceIDParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("list variables: %w", r.mapError(err))
	}

	out := make([]domain.Variable, 0, len(rows))
	for _, row := range rows {
		out = append(out, variableFromListRow(row))
	}
	return out, nil
}

func (r *RulesRepository) GetVariablesMap(ctx context.Context, workspaceID int64) (map[string][]string, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).GetVariablesMapByWorkspaceID(opCtx, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("get variables map: %w", r.mapError(err))
	}

	out := make(map[string][]string, len(rows))
	for _, row := range rows {
		out[row.Name] = row.Values
	}
	return out, nil
}

func (r *RulesRepository) GetVariableByIDForUpdate(ctx context.Context, id, workspaceID, userID int64) (*domain.Variable, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).GetVariableByIDForUpdate(opCtx, sqlc.GetVariableByIDForUpdateParams{
		ID:          id,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("lock variable: %w", r.mapError(err))
	}
	variable := variableFromLockRow(row)
	return &variable, nil
}

func (r *RulesRepository) LockWorkspaceVariables(ctx context.Context, workspaceID int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	if err := r.queries(opCtx).LockWorkspaceVariables(opCtx, workspaceID); err != nil {
		return fmt.Errorf("lock workspace variables: %w", r.mapError(err))
	}
	return nil
}

func (r *RulesRepository) LockVariablesByNames(ctx context.Context, workspaceID int64, names []string) ([]domain.Variable, error) {
	if len(names) == 0 {
		return nil, nil
	}
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).LockVariablesByNamesForUpdate(opCtx, sqlc.LockVariablesByNamesForUpdateParams{
		WorkspaceID: workspaceID,
		Names:       names,
	})
	if err != nil {
		return nil, fmt.Errorf("lock variables by names: %w", r.mapError(err))
	}

	out := make([]domain.Variable, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Variable{
			ID:     row.ID,
			Name:   row.Name,
			Values: row.Values,
		})
	}
	return out, nil
}

func (r *RulesRepository) CreateVariable(ctx context.Context, workspaceID, userID int64, name string, values []string) (*domain.Variable, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).CreateVariable(opCtx, sqlc.CreateVariableParams{
		ID:     workspaceID,
		Name:   name,
		Values: values,
		UserID: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create variable: %w", r.mapError(err))
	}
	variable := variableFromCreateRow(row)
	return &variable, nil
}

func (r *RulesRepository) UpdateVariableValues(ctx context.Context, id, workspaceID int64, values []string) (*domain.Variable, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).UpdateVariableValues(opCtx, sqlc.UpdateVariableValuesParams{
		Values:      values,
		ID:          id,
		WorkspaceID: workspaceID,
	})
	if err != nil {
		return nil, fmt.Errorf("update variable: %w", r.mapError(err))
	}
	variable := variableFromUpdateRow(row)
	return &variable, nil
}

func (r *RulesRepository) DeleteVariable(ctx context.Context, id, workspaceID int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).DeleteVariable(opCtx, sqlc.DeleteVariableParams{
		ID:          id,
		WorkspaceID: workspaceID,
	})
	if err != nil {
		return fmt.Errorf("delete variable: %w", r.mapError(err))
	}
	if rows == 0 {
		return fmt.Errorf("delete variable: %w", apperr.ErrNotFound)
	}
	return nil
}

func (r *RulesRepository) ListActiveRulesReferencingVariable(ctx context.Context, variableID int64) ([]domain.Rule, []domain.VariableRefBlocker, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).ListActiveRulesReferencingVariable(opCtx, variableID)
	if err != nil {
		return nil, nil, fmt.Errorf("list referencing rules: %w", r.mapError(err))
	}

	rules := make([]domain.Rule, 0, len(rows))
	blockers := make([]domain.VariableRefBlocker, 0, len(rows))
	for _, row := range rows {
		rule, blocker, err := ruleFromVariableRefRow(row)
		if err != nil {
			return nil, nil, err
		}
		rules = append(rules, rule)
		blockers = append(blockers, blocker)
	}
	return rules, blockers, nil
}
