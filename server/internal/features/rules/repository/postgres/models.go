package postgres

import (
	"encoding/json"
	"fmt"

	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func scheduleRefFromRow(id *int64, clear bool) *domain.ScheduleRef {
	if id == nil && !clear {
		return nil
	}
	return &domain.ScheduleRef{ID: id}
}

func unmarshalCondition(raw []byte) (domain.RuleCondition, error) {
	var cond domain.RuleCondition
	if err := json.Unmarshal(raw, &cond); err != nil {
		return domain.RuleCondition{}, fmt.Errorf("unmarshal rule condition: %w", err)
	}
	return cond, nil
}

func marshalCondition(cond domain.RuleCondition) ([]byte, error) {
	raw, err := json.Marshal(cond)
	if err != nil {
		return nil, fmt.Errorf("marshal rule condition: %w", err)
	}
	return raw, nil
}

func unmarshalIcon(raw []byte) (*domain.Icon, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var icon domain.Icon
	if err := json.Unmarshal(raw, &icon); err != nil {
		return nil, fmt.Errorf("unmarshal icon: %w", err)
	}
	return &icon, nil
}

func marshalIcon(icon *domain.Icon) ([]byte, error) {
	if icon == nil {
		return nil, nil
	}
	raw, err := json.Marshal(icon)
	if err != nil {
		return nil, fmt.Errorf("marshal icon: %w", err)
	}
	return raw, nil
}

func variableFromListRow(row sqlc.ListVariablesByWorkspaceIDRow) domain.Variable {
	return domain.Variable{
		ID:          row.ID,
		WorkspaceID: row.WorkspaceID,
		Name:        row.Name,
		Values:      row.Values,
		RefCount:    row.RefCount,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func variableFromCreateRow(row sqlc.CreateVariableRow) domain.Variable {
	return domain.Variable{
		ID:          row.ID,
		WorkspaceID: row.WorkspaceID,
		Name:        row.Name,
		Values:      row.Values,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func variableFromUpdateRow(row sqlc.UpdateVariableValuesRow) domain.Variable {
	return domain.Variable{
		ID:          row.ID,
		WorkspaceID: row.WorkspaceID,
		Name:        row.Name,
		Values:      row.Values,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func variableFromLockRow(row sqlc.GetVariableByIDForUpdateRow) domain.Variable {
	return domain.Variable{
		ID:          row.ID,
		WorkspaceID: row.WorkspaceID,
		Name:        row.Name,
		Values:      row.Values,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}
}

func ruleGroupFromListRow(row sqlc.ListRuleGroupsByWorkspaceIDRow) (domain.RuleGroup, error) {
	icon, err := unmarshalIcon(row.Icon)
	if err != nil {
		return domain.RuleGroup{}, err
	}
	return domain.RuleGroup{
		ID:          row.ID,
		WorkspaceID: row.WorkspaceID,
		ParentID:    row.ParentID,
		Schedule:    scheduleRefFromRow(row.ScheduleID, row.ClearSchedule),
		Name:        row.Name,
		Icon:        icon,
		IsActive:    row.IsActive,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

func ruleGroupFromCreateRow(row sqlc.CreateRuleGroupRow) (domain.RuleGroup, error) {
	icon, err := unmarshalIcon(row.Icon)
	if err != nil {
		return domain.RuleGroup{}, err
	}
	return domain.RuleGroup{
		ID:          row.ID,
		WorkspaceID: row.WorkspaceID,
		ParentID:    row.ParentID,
		Schedule:    scheduleRefFromRow(row.ScheduleID, row.ClearSchedule),
		Name:        row.Name,
		Icon:        icon,
		IsActive:    row.IsActive,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

func ruleGroupFromUpdateRow(row sqlc.UpdateRuleGroupRow) (domain.RuleGroup, error) {
	icon, err := unmarshalIcon(row.Icon)
	if err != nil {
		return domain.RuleGroup{}, err
	}
	return domain.RuleGroup{
		ID:          row.ID,
		WorkspaceID: row.WorkspaceID,
		ParentID:    row.ParentID,
		Schedule:    scheduleRefFromRow(row.ScheduleID, row.ClearSchedule),
		Name:        row.Name,
		Icon:        icon,
		IsActive:    row.IsActive,
		CreatedAt:   row.CreatedAt,
		UpdatedAt:   row.UpdatedAt,
	}, nil
}

func ruleFromListRow(row sqlc.ListRulesByWorkspaceIDRow) (domain.Rule, error) {
	cond, err := unmarshalCondition(row.Condition)
	if err != nil {
		return domain.Rule{}, err
	}
	icon, err := unmarshalIcon(row.Icon)
	if err != nil {
		return domain.Rule{}, err
	}
	groupIDs := row.GroupIds
	if groupIDs == nil {
		groupIDs = []int64{}
	}
	return domain.Rule{
		ID:             row.ID,
		WorkspaceID:    row.WorkspaceID,
		Name:           row.Name,
		Icon:           icon,
		IsActive:       row.IsActive,
		Schedule:       scheduleRefFromRow(row.ScheduleID, row.ClearSchedule),
		Collection:     domain.RuleCollection(row.Collection),
		Action:         domain.RuleAction(row.Action),
		ConditionType:  domain.RuleConditionType(row.ConditionType),
		Condition:      cond,
		UserOrGroupSID: row.UserOrGroupSid,
		GroupIDs:       groupIDs,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}, nil
}

func ruleFromCreateRow(row sqlc.CreateRuleRow, groupIDs []int64) (domain.Rule, error) {
	cond, err := unmarshalCondition(row.Condition)
	if err != nil {
		return domain.Rule{}, err
	}
	icon, err := unmarshalIcon(row.Icon)
	if err != nil {
		return domain.Rule{}, err
	}
	if groupIDs == nil {
		groupIDs = []int64{}
	}
	return domain.Rule{
		ID:             row.ID,
		WorkspaceID:    row.WorkspaceID,
		Name:           row.Name,
		Icon:           icon,
		IsActive:       row.IsActive,
		Schedule:       scheduleRefFromRow(row.ScheduleID, row.ClearSchedule),
		Collection:     domain.RuleCollection(row.Collection),
		Action:         domain.RuleAction(row.Action),
		ConditionType:  domain.RuleConditionType(row.ConditionType),
		Condition:      cond,
		UserOrGroupSID: row.UserOrGroupSid,
		GroupIDs:       groupIDs,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}, nil
}

func ruleFromUpdateRow(row sqlc.UpdateRuleRow, groupIDs []int64) (domain.Rule, error) {
	cond, err := unmarshalCondition(row.Condition)
	if err != nil {
		return domain.Rule{}, err
	}
	icon, err := unmarshalIcon(row.Icon)
	if err != nil {
		return domain.Rule{}, err
	}
	if groupIDs == nil {
		groupIDs = []int64{}
	}
	return domain.Rule{
		ID:             row.ID,
		WorkspaceID:    row.WorkspaceID,
		Name:           row.Name,
		Icon:           icon,
		IsActive:       row.IsActive,
		Schedule:       scheduleRefFromRow(row.ScheduleID, row.ClearSchedule),
		Collection:     domain.RuleCollection(row.Collection),
		Action:         domain.RuleAction(row.Action),
		ConditionType:  domain.RuleConditionType(row.ConditionType),
		Condition:      cond,
		UserOrGroupSID: row.UserOrGroupSid,
		GroupIDs:       groupIDs,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}, nil
}

func ruleFromVariableRefRow(row sqlc.ListRulesReferencingVariableRow) (domain.Rule, domain.VariableRefBlocker, error) {
	cond, err := unmarshalCondition(row.Condition)
	if err != nil {
		return domain.Rule{}, domain.VariableRefBlocker{}, err
	}
	icon, err := unmarshalIcon(row.Icon)
	if err != nil {
		return domain.Rule{}, domain.VariableRefBlocker{}, err
	}
	return domain.Rule{
		ID:             row.ID,
		WorkspaceID:    row.WorkspaceID,
		Name:           row.Name,
		Icon:           icon,
		IsActive:       row.IsActive,
		Schedule:       scheduleRefFromRow(row.ScheduleID, row.ClearSchedule),
		Collection:     domain.RuleCollection(row.Collection),
		Action:         domain.RuleAction(row.Action),
		ConditionType:  domain.RuleConditionType(row.ConditionType),
		Condition:      cond,
		UserOrGroupSID: row.UserOrGroupSid,
		CreatedAt:      row.CreatedAt,
		UpdatedAt:      row.UpdatedAt,
	}, domain.VariableRefBlocker{
		RuleID:     row.ID,
		RuleName:   row.Name,
		GroupNames: row.GroupNames,
	}, nil
}
