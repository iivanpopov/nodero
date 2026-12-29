package service

import (
	"cmp"

	"server/internal/core/domain"
)

// Keep the nearest schedule at each level separately: a child group default
// must not replace a device schedule inherited from a parent.
type policyPath struct {
	groupOverride         domain.Override
	deviceOverride        domain.Override
	globalOff             domain.PolicyReason
	ruleGroupScheduleID   *int64
	deviceGroupScheduleID *int64
	deviceScheduleID      *int64
}

// Each scope inherits its nearest explicit choice. A device choice overrides the group default.
func (p policyPath) selected() bool {
	return cmp.Or(p.deviceOverride, p.groupOverride) == domain.OverrideOn
}

func (p *policyPath) apply(binding domain.Binding, device bool) {
	if binding.Override == "" || binding.Override == domain.OverrideInherit {
		return
	}

	if device {
		p.deviceOverride = binding.Override
		p.deviceScheduleID = cmp.Or(binding.ScheduleID, p.deviceScheduleID)
	} else {
		p.groupOverride = binding.Override
		p.deviceGroupScheduleID = cmp.Or(binding.ScheduleID, p.deviceGroupScheduleID)
	}
}

func (p *policyPath) resolve(binding domain.Binding, device bool, activeSchedules map[int64]bool) domain.PolicyState {
	if binding.Override == "" {
		binding.Override = domain.OverrideInherit
	}

	inheritedOn := p.selected()
	p.apply(binding, device)

	state := domain.PolicyState{
		InheritedOn: inheritedOn,
		ScheduleID:  cmp.Or(p.deviceScheduleID, p.deviceGroupScheduleID, p.ruleGroupScheduleID),
		Binding:     binding,
	}

	switch {
	case p.globalOff != "":
		state.Reason = p.globalOff
	case p.deviceOverride == domain.OverrideOff:
		state.Reason = domain.PolicyOffDevice
	case p.deviceOverride == "" && p.groupOverride == domain.OverrideOff:
		state.Reason = domain.PolicyOffDeviceGroup
	case !p.selected():
		state.Reason = domain.PolicyNotAttached
	case state.ScheduleID != nil && !activeSchedules[*state.ScheduleID]:
		state.Reason = domain.PolicyOffSchedule
	default:
		state.Active = true
		state.Reason = domain.PolicyActive
	}

	return state
}

type policyResolver struct {
	bindings        domain.Bindings
	forDevice       bool
	activeSchedules map[int64]bool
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
			path := paths[parentID]
			path.ruleGroupScheduleID = cmp.Or(group.ScheduleID, path.ruleGroupScheduleID)
			if !group.IsActive && path.globalOff == "" {
				path.globalOff = domain.PolicyOffRuleGroup
			}

			binding := r.bindings.Groups[group.ID]
			if r.forDevice {
				path.apply(binding, false)
				binding = r.bindings.Devices[group.ID]
			}

			state := path.resolve(binding, r.forDevice, r.activeSchedules)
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

		var binding domain.Binding
		if r.forDevice {
			binding = r.bindings.Rules[rule.ID]
		}

		active := false
		for _, groupID := range groupIDs {
			path, ok := paths[groupID]
			if !ok {
				continue
			}

			if !rule.IsActive {
				path.globalOff = domain.PolicyOffRule
			}

			state := path.resolve(binding, r.forDevice, r.activeSchedules)
			states = append(states, domain.RuleState{GroupID: groupID, Rule: rule, State: state})
			active = active || state.Active
		}

		if active {
			selected = append(selected, rule)
		}
	}

	return states, selected
}
