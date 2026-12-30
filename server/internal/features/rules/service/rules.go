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

func (s *RulesService) CreateRule(ctx context.Context, workspaceID, userID int64, rule domain.Rule, input ScheduleInput) (*domain.Rule, error) {
	return s.saveRule(ctx, 0, workspaceID, userID, rule, input)
}

func (s *RulesService) UpdateRule(ctx context.Context, id, workspaceID, userID int64, rule domain.Rule, input ScheduleInput) (*domain.Rule, error) {
	if id <= 0 {
		return nil, apperr.ErrInvalidArgument
	}
	return s.saveRule(ctx, id, workspaceID, userID, rule, input)
}

func (s *RulesService) saveRule(ctx context.Context, id, workspaceID, userID int64, rule domain.Rule, input ScheduleInput) (*domain.Rule, error) {
	if err := input.validate(); err != nil {
		return nil, err
	}
	parsed, err := compiler.ParseRule(rule)
	if err != nil {
		return nil, err
	}
	rule = parsed.Rule
	rule.GroupIDs, err = normalizeGroupIDs(rule.GroupIDs)
	if err != nil {
		return nil, err
	}

	var saved *domain.Rule
	err = s.repo.WithinTransaction(ctx, func(ctx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}
		if len(rule.GroupIDs) > 0 {
			count, err := s.repo.CountRuleGroups(ctx, workspaceID, rule.GroupIDs)
			if err != nil {
				return err
			}
			if count != int64(len(rule.GroupIDs)) {
				return domain.ErrRuleGroupMissing
			}
		}
		varIDs, values, err := s.lockRuleVariables(ctx, workspaceID, parsed.VariableNames)
		if err != nil {
			return err
		}
		if err := parsed.CheckExpansion(values); err != nil {
			return err
		}
		rule.Schedule, err = s.createOrLockSchedule(ctx, workspaceID, input)
		if err != nil {
			return err
		}
		if id == 0 {
			saved, err = s.repo.CreateRule(ctx, workspaceID, userID, rule)
		} else {
			saved, err = s.repo.UpdateRule(ctx, id, workspaceID, userID, rule, input.isSet())
		}
		if err != nil {
			return err
		}
		if err := s.repo.SyncRuleGroups(ctx, saved.ID, rule.GroupIDs); err != nil {
			return err
		}
		return s.repo.SyncRuleVariableRefs(ctx, saved.ID, varIDs)
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (s *RulesService) lockRuleVariables(ctx context.Context, workspaceID int64, names []string) ([]int64, map[string][]string, error) {
	if len(names) == 0 {
		return nil, nil, nil
	}
	if err := s.repo.LockWorkspaceVariables(ctx, workspaceID); err != nil {
		return nil, nil, err
	}
	locked, err := s.repo.LockVariablesByNames(ctx, workspaceID, names)
	if err != nil {
		return nil, nil, err
	}
	ids := make([]int64, 0, len(locked))
	values := make(map[string][]string, len(locked))
	for _, variable := range locked {
		ids = append(ids, variable.ID)
		values[variable.Name] = variable.Values
	}
	return ids, values, nil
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

	if strings.TrimSpace(rule.Name) == "" {
		rule.Name = "Preview"
	}
	parsed, err := compiler.ParseRule(rule)
	if err != nil {
		return nil, err
	}
	var values map[string][]string
	if len(parsed.VariableNames) > 0 {
		values, err = s.repo.GetVariablesMap(ctx, workspaceID)
		if err != nil {
			return nil, err
		}
	}
	return parsed.Compile(values)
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

func (s *RulesService) SetRuleActive(ctx context.Context, workspaceID, userID, id int64, active bool) error {
	return s.repo.SetRuleActive(ctx, workspaceID, userID, id, active)
}
