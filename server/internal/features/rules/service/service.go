package service

import (
	"context"

	"server/internal/core/domain"
)

type RulesRepository interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
	IsWorkspaceMember(ctx context.Context, workspaceID, userID int64) (bool, error)

	ListRuleGroups(ctx context.Context, workspaceID, userID int64) ([]domain.RuleGroup, error)
	LockRuleGroupTree(ctx context.Context, workspaceID int64) error
	GetRuleGroupTree(ctx context.Context, workspaceID int64) ([]domain.RuleGroupNode, error)
	CreateRuleGroup(ctx context.Context, workspaceID, userID int64, parentID *int64, name string, icon *domain.Icon, enabled bool) (*domain.RuleGroup, error)
	UpdateRuleGroup(ctx context.Context, id, workspaceID, userID int64, parentID *int64, name string, icon *domain.Icon, enabled bool) (*domain.RuleGroup, error)
	DeleteRuleGroups(ctx context.Context, workspaceID int64, ids []int64) (int64, error)

	ListRules(ctx context.Context, workspaceID, userID int64) ([]domain.Rule, error)
	CountActiveRuleGroups(ctx context.Context, workspaceID int64, groupIDs []int64) (int64, error)
	CreateRule(ctx context.Context, workspaceID, userID int64, rule domain.Rule) (*domain.Rule, error)
	UpdateRule(ctx context.Context, id, workspaceID, userID int64, rule domain.Rule) (*domain.Rule, error)
	SyncRuleGroups(ctx context.Context, ruleID int64, groupIDs []int64) error
	SyncRuleVariableRefs(ctx context.Context, ruleID int64, variableIDs []int64) error
	DeleteRule(ctx context.Context, id, workspaceID, userID int64) error

	ListVariables(ctx context.Context, workspaceID, userID int64) ([]domain.Variable, error)
	GetVariablesMap(ctx context.Context, workspaceID int64) (map[string][]string, error)
	GetVariableByIDForUpdate(ctx context.Context, id, workspaceID, userID int64) (*domain.Variable, error)
	LockWorkspaceVariables(ctx context.Context, workspaceID int64) error
	LockVariablesByNames(ctx context.Context, workspaceID int64, names []string) ([]domain.Variable, error)
	CreateVariable(ctx context.Context, workspaceID, userID int64, name string, values []string) (*domain.Variable, error)
	UpdateVariableValues(ctx context.Context, id, workspaceID int64, values []string) (*domain.Variable, error)
	DeleteVariable(ctx context.Context, id, workspaceID int64) error
	ListActiveRulesReferencingVariable(ctx context.Context, variableID int64) ([]domain.Rule, []domain.VariableRefBlocker, error)
}

type RulesService struct {
	repo RulesRepository
}

func NewRulesService(repo RulesRepository) *RulesService {
	return &RulesService{repo: repo}
}

func normalizeOptionalIcon(icon *domain.Icon) *domain.Icon {
	if icon == nil {
		return nil
	}
	copyIcon := *icon
	copyIcon.Normalize()
	return &copyIcon
}
