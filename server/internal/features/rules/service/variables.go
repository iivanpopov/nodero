package service

import (
	"context"
	"fmt"
	"strings"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/features/rules/compiler"
)

func (s *RulesService) ListVariables(ctx context.Context, workspaceID, userID int64) ([]domain.Variable, error) {
	ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
	}

	return s.repo.ListVariables(ctx, workspaceID, userID)
}

func (s *RulesService) CreateVariable(ctx context.Context, workspaceID, userID int64, name string, values []string) (*domain.Variable, error) {
	name = strings.TrimSpace(name)
	if err := compiler.ValidateVariableName(name); err != nil {
		return nil, err
	}
	if err := compiler.ValidateVariableValues(values); err != nil {
		return nil, err
	}

	ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
	}

	return s.repo.CreateVariable(ctx, workspaceID, userID, name, compiler.NormalizeVariableValues(values))
}

func (s *RulesService) UpdateVariable(ctx context.Context, id, workspaceID, userID int64, values []string) (*domain.Variable, error) {
	if err := compiler.ValidateVariableValues(values); err != nil {
		return nil, err
	}
	cleaned := compiler.NormalizeVariableValues(values)

	var updated *domain.Variable
	err := s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(txCtx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}

		if err := s.repo.LockWorkspaceVariables(txCtx, workspaceID); err != nil {
			return err
		}

		variable, err := s.repo.GetVariableByIDForUpdate(txCtx, id, workspaceID, userID)
		if err != nil {
			return err
		}

		// Check every referencing rule so this update cannot exceed the fan-out cap.
		rules, _, err := s.repo.ListRulesReferencingVariable(txCtx, variable.ID)
		if err != nil {
			return err
		}
		if err := s.checkReferencingRules(txCtx, workspaceID, variable.Name, cleaned, rules); err != nil {
			return err
		}

		updated, err = s.repo.UpdateVariableValues(txCtx, variable.ID, workspaceID, cleaned)
		if err != nil {
			return err
		}
		updated.RefCount = int64(len(rules))

		return nil
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *RulesService) DeleteVariable(ctx context.Context, id, workspaceID, userID int64) error {
	return s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(txCtx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}

		if err := s.repo.LockWorkspaceVariables(txCtx, workspaceID); err != nil {
			return err
		}

		variable, err := s.repo.GetVariableByIDForUpdate(txCtx, id, workspaceID, userID)
		if err != nil {
			return err
		}

		_, blockers, err := s.repo.ListRulesReferencingVariable(txCtx, variable.ID)
		if err != nil {
			return err
		}
		if len(blockers) > 0 {
			return &domain.VariableInUseError{Name: variable.Name, Blockers: blockers}
		}

		return s.repo.DeleteVariable(txCtx, variable.ID, workspaceID)
	})
}

func (s *RulesService) checkReferencingRules(ctx context.Context, workspaceID int64, varName string, values []string, rules []domain.Rule) error {
	if len(rules) == 0 {
		return nil
	}

	varsMap, err := s.repo.GetVariablesMap(ctx, workspaceID)
	if err != nil {
		return err
	}
	varsMap[varName] = values

	for _, rule := range rules {
		parsed, err := compiler.ParseRule(rule)
		if err == nil {
			err = parsed.CheckExpansion(varsMap)
		}
		if err != nil {
			return compiler.NewTemplateError(fmt.Sprintf("rule %q: %s", rule.Name, err.Error()))
		}
	}

	return nil
}
