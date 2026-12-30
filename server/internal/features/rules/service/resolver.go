package service

import (
	"cmp"

	"server/internal/core/domain"
)

// scheduleLayer represents one layer's 3-state schedule choice:
// unset (zero value), assigned (id != nil), or explicitly cleared (cleared == true).
type scheduleLayer struct {
	cleared bool
	id      *int64
}

func (l *scheduleLayer) apply(scheduleID *int64, clear bool) {
	if clear {
		l.cleared = true
		l.id = nil
		return
	}

	if scheduleID != nil {
		l.cleared = false
		l.id = scheduleID
	}
}

// Keep enabled state and schedule layers separate across rule-group depth so
// each axis inherits independently and a higher layer's clear stops lower layers.
type policyPath struct {
	globalOff         domain.PolicyReason
	groupOverride     domain.Override
	deviceOverride    domain.Override
	ruleGroupSchedule scheduleLayer
	groupSchedule     scheduleLayer
	deviceSchedule    scheduleLayer
}

func (p *policyPath) applyOverride(binding domain.Binding, device bool) {
	if binding.Override == "" || binding.Override == domain.OverrideInherit {
		return
	}

	if device {
		p.deviceOverride = binding.Override
	} else {
		p.groupOverride = binding.Override
	}
}

func (p *policyPath) applySchedule(binding domain.Binding, device bool) {
	if binding.Override != domain.OverrideOn {
		return
	}

	if device {
		p.deviceSchedule.apply(binding.ScheduleID, binding.ClearSchedule)
	} else {
		p.groupSchedule.apply(binding.ScheduleID, binding.ClearSchedule)
	}
}

func (p *policyPath) applyBinding(binding domain.Binding, device bool) {
	p.applyOverride(binding, device)
	p.applySchedule(binding, device)
}

func (p policyPath) selected() bool {
	return cmp.Or(p.deviceOverride, p.groupOverride) == domain.OverrideOn
}

func (p policyPath) effectiveScheduleID() *int64 {
	for _, layer := range []scheduleLayer{p.deviceSchedule, p.groupSchedule, p.ruleGroupSchedule} {
		if layer.cleared {
			return nil
		}
		if layer.id != nil {
			return layer.id
		}
	}

	return nil
}

func (p policyPath) resolveEnabledReason() domain.PolicyReason {
	switch {
	case p.globalOff != "":
		return p.globalOff
	case p.deviceOverride == domain.OverrideOff:
		return domain.PolicyOffDevice
	case p.deviceOverride == "" && p.groupOverride == domain.OverrideOff:
		return domain.PolicyOffDeviceGroup
	case !p.selected():
		return domain.PolicyNotAttached
	default:
		return ""
	}
}

func (p *policyPath) resolve(binding domain.Binding, device bool, activeSchedules map[int64]bool) domain.PolicyState {
	if binding.Override == "" {
		binding.Override = domain.OverrideInherit
	}

	inheritedOn := p.selected()
	p.applyBinding(binding, device)

	scheduleID := p.effectiveScheduleID()
	enabledReason := p.resolveEnabledReason()

	state := domain.PolicyState{
		InheritedOn: inheritedOn,
		ScheduleID:  scheduleID,
		Binding:     binding,
	}

	switch {
	case enabledReason != "":
		state.Reason = enabledReason
	case scheduleID != nil && !activeSchedules[*scheduleID]:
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

			if group.IsActive {
				path.ruleGroupSchedule.apply(group.ScheduleID, group.ClearSchedule)
			} else if path.globalOff == "" {
				path.globalOff = domain.PolicyOffRuleGroup
			}

			binding := r.bindings.Groups[group.ID]
			if r.forDevice {
				path.applyBinding(binding, false)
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

		groupBinding := r.bindings.GroupRules[rule.ID]
		var deviceBinding domain.Binding
		if r.forDevice {
			deviceBinding = r.bindings.Rules[rule.ID]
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

			binding := groupBinding
			if r.forDevice {
				path.applyBinding(groupBinding, false)
				binding = deviceBinding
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
