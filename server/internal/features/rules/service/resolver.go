package service

import (
	"cmp"

	"server/internal/core/domain"
)

// Each scope inherits its assignment and schedule independently.
type policyPath struct {
	globalOff       domain.PolicyReason
	defaultSchedule *domain.ScheduleRef
	group, device   domain.Binding
}

type policyResolver struct {
	bindings        domain.Bindings
	forDevice       bool
	activeSchedules map[int64]bool
}

func inheritBinding(parent, local domain.Binding) domain.Binding {
	switch local.Override {
	case domain.OverrideOn:
		local.Schedule = cmp.Or(local.Schedule, parent.Schedule)
		return local
	case domain.OverrideOff:
		return domain.Binding{Override: domain.OverrideOff, Schedule: parent.Schedule}
	default:
		return parent
	}
}

// Return the path for descendants and the state for this node. On a device,
// inheritance includes this node's device-group setting and the parent device override.
func (r policyResolver) resolveNode(parent policyPath, group, device domain.Binding) (policyPath, domain.PolicyState) {
	path := parent
	path.group = inheritBinding(parent.group, group)
	state := domain.PolicyState{
		Binding:             group,
		AssignedIfInherited: parent.group.Override == domain.OverrideOn,
	}
	if r.forDevice {
		state.Binding = device
		state.AssignedIfInherited = cmp.Or(parent.device.Override, path.group.Override) == domain.OverrideOn
		path.device = inheritBinding(parent.device, device)
	}
	if state.Binding.Override == "" {
		state.Binding.Override = domain.OverrideInherit
	}
	schedule := cmp.Or(path.device.Schedule, path.group.Schedule, path.defaultSchedule)
	state.ScheduleID = schedule.ScheduleID()
	state.Reason = r.policyReason(path, state)
	return path, state
}

func (r policyResolver) policyReason(path policyPath, state domain.PolicyState) domain.PolicyReason {
	switch {
	case path.globalOff != "":
		return path.globalOff
	case path.device.Override == domain.OverrideOff:
		return domain.PolicyOffDevice
	case !state.Assigned() && path.group.Override == domain.OverrideOff:
		return domain.PolicyOffDeviceGroup
	case !state.Assigned():
		return domain.PolicyNotAttached
	case state.ScheduleID != nil && !r.activeSchedules[*state.ScheduleID]:
		return domain.PolicyOffSchedule
	default:
		return domain.PolicyActive
	}
}

func (r policyResolver) resolve(groups []domain.RuleGroup, rules []domain.Rule) (domain.Policy, []domain.Rule) {
	groupStates, paths := r.resolveGroups(groups)
	ruleStates, selected := r.resolveRules(rules, paths)
	return domain.Policy{Groups: groupStates, Rules: ruleStates}, selected
}

func (r policyResolver) resolveGroups(groups []domain.RuleGroup) ([]domain.GroupState, map[int64]policyPath) {
	children := map[int64][]domain.RuleGroup{}
	for _, group := range groups {
		var parentID int64
		if group.ParentID != nil {
			parentID = *group.ParentID
		}
		children[parentID] = append(children[parentID], group)
	}

	states := make([]domain.GroupState, 0, len(groups))
	paths := map[int64]policyPath{0: {}}

	var walk func(int64)
	walk = func(parentID int64) {
		for _, group := range children[parentID] {
			parent := paths[parentID]
			if group.IsActive {
				parent.defaultSchedule = cmp.Or(group.Schedule, parent.defaultSchedule)
			} else {
				parent.globalOff = domain.PolicyOffRuleGroup
			}
			path, state := r.resolveNode(parent, r.bindings.DeviceGroupRuleGroups[group.ID], r.bindings.DeviceRuleGroups[group.ID])
			paths[group.ID] = path
			states = append(states, domain.GroupState{Group: group, State: state})

			walk(group.ID)
		}
	}
	walk(0)

	return states, paths
}

// Show every membership, but compile a shared rule only once if any path is active.
func (r policyResolver) resolveRules(rules []domain.Rule, paths map[int64]policyPath) ([]domain.RuleState, []domain.Rule) {
	states := make([]domain.RuleState, 0, len(rules))
	var selected []domain.Rule

	for _, rule := range rules {
		groupIDs := rule.GroupIDs
		if len(groupIDs) == 0 {
			groupIDs = []int64{0}
		}

		active := false
		for _, groupID := range groupIDs {
			parent, ok := paths[groupID]
			if !ok {
				continue
			}
			parent.defaultSchedule = cmp.Or(rule.Schedule, parent.defaultSchedule)
			if !rule.IsActive {
				parent.globalOff = domain.PolicyOffRule
			}
			_, state := r.resolveNode(parent, r.bindings.DeviceGroupRules[rule.ID], r.bindings.DeviceRules[rule.ID])
			states = append(states, domain.RuleState{GroupID: groupID, Rule: rule, State: state})
			active = active || state.Active()
		}

		if active {
			selected = append(selected, rule)
		}
	}

	return states, selected
}
