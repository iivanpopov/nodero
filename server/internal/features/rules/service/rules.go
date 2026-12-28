package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/features/rules/compiler"
)

func (s *RulesService) ListRules(ctx context.Context, workspaceID, userID int64) ([]domain.Rule, error) {
	ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
	}
	return s.repo.ListRules(ctx, workspaceID, userID)
}

func (s *RulesService) CreateRule(ctx context.Context, workspaceID, userID int64, rule domain.Rule) (*domain.Rule, error) {
	var created *domain.Rule
	err := s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(txCtx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}

		groupIDs, varIDs, err := s.validateAndLockRule(txCtx, workspaceID, &rule)
		if err != nil {
			return err
		}

		created, err = s.repo.CreateRule(txCtx, workspaceID, userID, rule)
		if err != nil {
			return err
		}
		if err := s.repo.SyncRuleGroups(txCtx, created.ID, groupIDs); err != nil {
			return err
		}
		if err := s.repo.SyncRuleVariableRefs(txCtx, created.ID, varIDs); err != nil {
			return err
		}
		created.GroupIDs = groupIDs
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}

func (s *RulesService) UpdateRule(ctx context.Context, id, workspaceID, userID int64, rule domain.Rule) (*domain.Rule, error) {
	var updated *domain.Rule
	err := s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(txCtx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}

		groupIDs, varIDs, err := s.validateAndLockRule(txCtx, workspaceID, &rule)
		if err != nil {
			return err
		}

		updated, err = s.repo.UpdateRule(txCtx, id, workspaceID, userID, rule)
		if err != nil {
			return err
		}
		if err := s.repo.SyncRuleGroups(txCtx, updated.ID, groupIDs); err != nil {
			return err
		}
		if err := s.repo.SyncRuleVariableRefs(txCtx, updated.ID, varIDs); err != nil {
			return err
		}
		updated.GroupIDs = groupIDs
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (s *RulesService) DeleteRule(ctx context.Context, id, workspaceID, userID int64) error {
	return s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		return s.repo.DeleteRule(txCtx, id, workspaceID, userID)
	})
}

func (s *RulesService) PreviewRule(ctx context.Context, workspaceID, userID int64, rule domain.Rule) ([]domain.CompiledRule, error) {
	ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
	}

	rule.Name = strings.TrimSpace(rule.Name)
	if rule.Name == "" {
		rule.Name = "Preview"
	}
	rule.Icon = normalizeOptionalIcon(rule.Icon)
	if strings.TrimSpace(rule.UserOrGroupSID) == "" {
		rule.UserOrGroupSID = domain.DefaultRuleSID
	}

	if _, err := compiler.ValidateRuleInput(rule); err != nil {
		return nil, err
	}

	varsMap, err := s.repo.GetVariablesMap(ctx, workspaceID)
	if err != nil {
		return nil, err
	}

	compiled, err := compiler.CompileRule(rule, varsMap)
	if err != nil {
		return nil, err
	}
	return compiled, nil
}

func (s *RulesService) validateAndLockRule(ctx context.Context, workspaceID int64, rule *domain.Rule) ([]int64, []int64, error) {
	rule.Name = strings.TrimSpace(rule.Name)
	rule.Icon = normalizeOptionalIcon(rule.Icon)
	if strings.TrimSpace(rule.UserOrGroupSID) == "" {
		rule.UserOrGroupSID = domain.DefaultRuleSID
	} else {
		rule.UserOrGroupSID = strings.TrimSpace(rule.UserOrGroupSID)
	}

	userVarNames, err := compiler.ValidateRuleInput(*rule)
	if err != nil {
		return nil, nil, err
	}
	if rule.ConditionType == domain.RuleConditionPath && rule.Condition.Path != nil {
		rule.Condition.Path.Pattern = compiler.NormalizeWindowsPath(rule.Condition.Path.Pattern)
	}

	groupIDs, err := normalizeGroupIDs(rule.GroupIDs)
	if err != nil {
		return nil, nil, err
	}
	if len(groupIDs) > 0 {
		count, err := s.repo.CountActiveRuleGroups(ctx, workspaceID, groupIDs)
		if err != nil {
			return nil, nil, err
		}
		if count != int64(len(groupIDs)) {
			return nil, nil, domain.ErrRuleGroupMissing
		}
	}
	rule.GroupIDs = groupIDs

	var varIDs []int64
	varsMap := make(map[string][]string, len(userVarNames))
	if len(userVarNames) > 0 {
		if err := s.repo.LockWorkspaceVariables(ctx, workspaceID); err != nil {
			return nil, nil, err
		}
		locked, err := s.repo.LockVariablesByNames(ctx, workspaceID, userVarNames)
		if err != nil {
			return nil, nil, err
		}
		for _, variable := range locked {
			varsMap[variable.Name] = variable.Values
			varIDs = append(varIDs, variable.ID)
		}
		for _, name := range userVarNames {
			if _, ok := varsMap[name]; !ok {
				return nil, nil, &domain.UnknownVariableError{Name: name}
			}
		}
	}

	if _, err := compiler.CompileRule(*rule, varsMap); err != nil {
		return nil, nil, err
	}

	return groupIDs, varIDs, nil
}

func normalizeGroupIDs(ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return []int64{}, nil
	}
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, domain.ErrInvalidGroupID
		}
		if _, dup := seen[id]; dup {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	slices.Sort(out)
	return out, nil
}
