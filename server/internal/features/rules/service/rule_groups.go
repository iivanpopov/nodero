package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"server/internal/core/apperr"
	"server/internal/core/domain"
)

func (s *RulesService) ListRuleGroups(ctx context.Context, workspaceID, userID int64) ([]domain.RuleGroup, error) {
	ok, err := s.repo.IsWorkspaceMember(ctx, workspaceID, userID)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
	}

	return s.repo.ListRuleGroups(ctx, workspaceID, userID)
}

func (s *RulesService) CreateRuleGroup(
	ctx context.Context,
	workspaceID, userID int64,
	parentID *int64,
	name string,
	icon *domain.Icon,
	isActive bool,
	input ScheduleInput,
) (*domain.RuleGroup, error) {
	if err := input.validate(); err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > domain.MaxRuleGroupNameLen {
		return nil, domain.ErrInvalidRuleGroupName
	}

	icon = normalizeOptionalIcon(icon)
	if icon != nil {
		if err := icon.Validate(); err != nil {
			return nil, err
		}
	}

	var created *domain.RuleGroup
	err := s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(txCtx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}

		if err := s.repo.LockRuleGroupTree(txCtx, workspaceID); err != nil {
			return err
		}

		if parentID != nil {
			nodes, err := s.repo.GetRuleGroupTree(txCtx, workspaceID)
			if err != nil {
				return err
			}

			parentMap := make(map[int64]*int64, len(nodes))
			for _, node := range nodes {
				parentMap[node.ID] = node.ParentID
			}

			depth, err := nodeDepth(parentMap, *parentID)
			if err != nil {
				return err
			}
			if depth+1 > domain.MaxRuleGroupDepth {
				return domain.ErrRuleGroupMaxDepth
			}
		}

		schedule, err := s.createOrLockSchedule(txCtx, workspaceID, input)
		if err != nil {
			return err
		}
		group := domain.RuleGroup{
			ParentID: parentID, Name: name, Icon: icon, IsActive: isActive,
			Schedule: schedule,
		}
		created, err = s.repo.CreateRuleGroup(txCtx, workspaceID, userID, group)
		return err
	})
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *RulesService) UpdateRuleGroup(
	ctx context.Context,
	id, workspaceID, userID int64,
	parentID *int64,
	name string,
	icon *domain.Icon,
	isActive *bool,
	input ScheduleInput,
) (*domain.RuleGroup, error) {
	if err := input.validate(); err != nil {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > domain.MaxRuleGroupNameLen {
		return nil, domain.ErrInvalidRuleGroupName
	}

	icon = normalizeOptionalIcon(icon)
	if icon != nil {
		if err := icon.Validate(); err != nil {
			return nil, err
		}
	}

	if parentID != nil && *parentID == id {
		return nil, domain.ErrRuleGroupSelfParent
	}

	var updated *domain.RuleGroup
	err := s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(txCtx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}

		if err := s.repo.LockRuleGroupTree(txCtx, workspaceID); err != nil {
			return err
		}

		nodes, err := s.repo.GetRuleGroupTree(txCtx, workspaceID)
		if err != nil {
			return err
		}

		parentMap := make(map[int64]*int64, len(nodes))
		children := make(map[int64][]int64, len(nodes))
		for _, node := range nodes {
			parentMap[node.ID] = node.ParentID
			if node.ParentID != nil {
				children[*node.ParentID] = append(children[*node.ParentID], node.ID)
			}
		}

		if _, exists := parentMap[id]; !exists {
			return fmt.Errorf("rule group %d: %w", id, apperr.ErrNotFound)
		}

		if parentID != nil {
			if _, exists := parentMap[*parentID]; !exists {
				return fmt.Errorf("parent rule group %d: %w", *parentID, apperr.ErrNotFound)
			}

			cur := *parentID
			for {
				if cur == id {
					return domain.ErrRuleGroupDescendantParent
				}
				parent := parentMap[cur]
				if parent == nil {
					break
				}
				cur = *parent
			}

			parentDepth, err := nodeDepth(parentMap, *parentID)
			if err != nil {
				return err
			}
			if parentDepth+subtreeHeight(children, id) > domain.MaxRuleGroupDepth {
				return domain.ErrRuleGroupMaxDepth
			}
		}

		schedule, err := s.createOrLockSchedule(txCtx, workspaceID, input)
		if err != nil {
			return err
		}
		group := domain.RuleGroup{
			ParentID: parentID, Name: name, Icon: icon,
			Schedule: schedule,
		}
		updated, err = s.repo.UpdateRuleGroup(txCtx, id, workspaceID, userID, group, isActive, input.isSet())
		return err
	})
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *RulesService) DeleteRuleGroup(ctx context.Context, id, workspaceID, userID int64) error {
	return s.repo.WithinTransaction(ctx, func(txCtx context.Context) error {
		ok, err := s.repo.IsWorkspaceMember(txCtx, workspaceID, userID)
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
		}

		if err := s.repo.LockRuleGroupTree(txCtx, workspaceID); err != nil {
			return err
		}

		nodes, err := s.repo.GetRuleGroupTree(txCtx, workspaceID)
		if err != nil {
			return err
		}

		found := false
		for _, node := range nodes {
			if node.ID == id {
				found = true
				break
			}
		}
		if !found {
			return fmt.Errorf("rule group %d: %w", id, apperr.ErrNotFound)
		}

		ids := collectSubtreeIDs(nodes, id)
		rows, err := s.repo.DeleteRuleGroups(txCtx, workspaceID, ids)
		if err != nil {
			return err
		}
		if rows == 0 {
			return fmt.Errorf("rule group %d: %w", id, apperr.ErrNotFound)
		}

		return nil
	})
}

func nodeDepth(nodes map[int64]*int64, id int64) (int, error) {
	depth := 1
	cur := id
	visited := map[int64]bool{}

	for {
		if visited[cur] {
			return 0, domain.ErrRuleGroupCycle
		}
		visited[cur] = true

		parent, ok := nodes[cur]
		if !ok {
			return 0, fmt.Errorf("parent rule group %d: %w", cur, apperr.ErrNotFound)
		}
		if parent == nil {
			return depth, nil
		}

		depth++
		cur = *parent
	}
}

func subtreeHeight(children map[int64][]int64, rootID int64) int {
	maxChild := 0
	for _, cid := range children[rootID] {
		if height := subtreeHeight(children, cid); height > maxChild {
			maxChild = height
		}
	}

	return 1 + maxChild
}

func collectSubtreeIDs(nodes []domain.RuleGroupNode, rootID int64) []int64 {
	children := make(map[int64][]int64, len(nodes))
	for _, node := range nodes {
		if node.ParentID != nil {
			children[*node.ParentID] = append(children[*node.ParentID], node.ID)
		}
	}

	var ids []int64
	visited := make(map[int64]bool, len(nodes))

	var walk func(id int64)
	walk = func(id int64) {
		if visited[id] {
			return
		}
		visited[id] = true
		ids = append(ids, id)

		for _, cid := range children[id] {
			walk(cid)
		}
	}
	walk(rootID)

	return ids
}

func (s *RulesService) SetRuleGroupActive(ctx context.Context, workspaceID, userID, id int64, active bool) error {
	return s.repo.SetRuleGroupActive(ctx, workspaceID, userID, id, active)
}
