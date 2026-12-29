package service

import (
	"testing"

	"server/internal/core/domain"
)

func TestPolicyPrecedence(t *testing.T) {
	parent, on, off := int64(1), int64(20), int64(30)
	is_active := domain.Binding{Override: domain.OverrideOn}
	scheduled := domain.Binding{Override: domain.OverrideOn, ScheduleID: &on}
	disable := domain.Binding{Override: domain.OverrideOff}
	none := domain.Binding{}
	for _, tt := range []struct {
		name                string
		group, device, rule domain.Binding
		reason              domain.PolicyReason
	}{
		{"unbound", none, none, none, domain.PolicyNotAttached},
		{"subtree", is_active, none, none, domain.PolicyOffSchedule},
		{"group schedule beats default", scheduled, none, none, domain.PolicyActive},
		{"device schedule beats group", domain.Binding{Override: domain.OverrideOn, ScheduleID: &off}, scheduled, none, domain.PolicyActive},
		{"device opt-out", scheduled, disable, none, domain.PolicyOffDevice},
		{"device overrides group default", disable, scheduled, none, domain.PolicyActive},
		{"explicit rule overrides device default", scheduled, disable, scheduled, domain.PolicyActive},
		{"direct rule", none, none, scheduled, domain.PolicyActive},
		{"rule opt-out", scheduled, none, disable, domain.PolicyOffDevice},
	} {
		t.Run(tt.name, func(t *testing.T) {
			groups := []domain.RuleGroup{{ID: 2, ParentID: &parent, IsActive: true, ScheduleID: &off}, {ID: parent, IsActive: true}}
			rules := []domain.Rule{{ID: 3, IsActive: true, GroupIDs: []int64{2}}}
			bindings := domain.Bindings{
				Groups:  map[int64]domain.Binding{parent: tt.group},
				Devices: map[int64]domain.Binding{parent: tt.device},
				Rules:   map[int64]domain.Binding{3: tt.rule},
			}
			resolver := policyResolver{bindings: bindings, forDevice: true, activeSchedules: map[int64]bool{on: true}}
			policy, selected := resolver.resolve(groups, rules)
			if len(policy.Rules) != 1 {
				t.Fatalf("expected one membership, got %d", len(policy.Rules))
			}
			state := policy.Rules[0].State
			if state.Reason != tt.reason || state.Active != (tt.reason == domain.PolicyActive) {
				t.Fatalf("expected %s, got %+v", tt.reason, state)
			}
			if (len(selected) == 1) != state.Active {
				t.Fatalf("unexpected selected rules: %+v", selected)
			}
		})
	}
}

func TestSharedMembership(t *testing.T) {
	groups := []domain.RuleGroup{{ID: 1, IsActive: false}, {ID: 2, IsActive: true}}
	rules := []domain.Rule{{ID: 3, IsActive: true, GroupIDs: []int64{1, 2}}, {ID: 4, IsActive: false, GroupIDs: []int64{2}}}
	is_active := domain.Binding{Override: domain.OverrideOn}
	bindings := domain.Bindings{Groups: map[int64]domain.Binding{1: is_active, 2: is_active}}
	resolver := policyResolver{bindings: bindings}
	policy, active := resolver.resolve(groups, rules)
	if len(active) != 1 || active[0].ID != 3 || policy.Rules[0].State.Reason != domain.PolicyOffRuleGroup || policy.Rules[2].State.Reason != domain.PolicyOffRule {
		t.Fatalf("unexpected membership states: %+v", policy.Rules)
	}
	groups[0].IsActive = true
	_, active = resolver.resolve(groups, rules)
	if len(active) != 1 {
		t.Fatal("shared rule selected twice")
	}
}

func TestDeviceGroupIgnoresDeviceOverrides(t *testing.T) {
	groupID := int64(1)
	resolver := policyResolver{bindings: domain.Bindings{
		Groups:  map[int64]domain.Binding{groupID: {Override: domain.OverrideOn}},
		Devices: map[int64]domain.Binding{groupID: {Override: domain.OverrideOff}},
		Rules:   map[int64]domain.Binding{2: {Override: domain.OverrideOff}},
	}}
	policy, selected := resolver.resolve([]domain.RuleGroup{{ID: groupID, IsActive: true}}, []domain.Rule{{ID: 2, GroupIDs: []int64{groupID}, IsActive: true}})
	if !policy.Groups[0].State.Active || !policy.Rules[0].State.Active || len(selected) != 1 {
		t.Fatal("device overrides affected device group policy")
	}
	if policy.Rules[0].State.Binding.Override != "inherit" {
		t.Fatal("device override leaked into group preview")
	}
}

func TestExplicitRuleUnderDisabledGroup(t *testing.T) {
	parent := int64(1)
	groups := []domain.RuleGroup{{ID: parent, IsActive: true}, {ID: 2, ParentID: &parent, IsActive: true}}
	rules := []domain.Rule{
		{ID: 3, GroupIDs: []int64{2}, IsActive: true},
		{ID: 4, GroupIDs: []int64{2}, IsActive: true},
	}
	on := domain.Binding{Override: domain.OverrideOn}
	off := domain.Binding{Override: domain.OverrideOff}
	resolver := policyResolver{forDevice: true, bindings: domain.Bindings{
		Groups:  map[int64]domain.Binding{parent: on},
		Devices: map[int64]domain.Binding{parent: off},
		Rules:   map[int64]domain.Binding{3: on},
	}}
	policy, selected := resolver.resolve(groups, rules)
	if len(selected) != 1 || selected[0].ID != 3 || policy.Rules[1].State.Active {
		t.Fatalf("expected only the selected rule: %+v", policy.Rules)
	}
	if !policy.Groups[0].State.InheritedOn || policy.Rules[0].State.InheritedOn || policy.Rules[1].State.InheritedOn {
		t.Fatalf("incorrect defaults: %+v", policy)
	}
	delete(resolver.bindings.Rules, 3)
	if _, selected := resolver.resolve(groups, rules); len(selected) != 0 {
		t.Fatal("removing the override should restore the disabled group default")
	}
	resolver.bindings.Rules[3] = on
	groups[0].IsActive = false
	if _, selected := resolver.resolve(groups, rules); len(selected) != 0 {
		t.Fatal("an assignment cannot enable a globally disabled group")
	}
}

func TestSubgroupOverrideLeavesSiblingOff(t *testing.T) {
	parent := int64(1)
	groups := []domain.RuleGroup{
		{ID: parent, IsActive: true},
		{ID: 2, ParentID: &parent, IsActive: true},
		{ID: 3, ParentID: &parent, IsActive: true},
	}
	resolver := policyResolver{bindings: domain.Bindings{Groups: map[int64]domain.Binding{
		parent: {Override: domain.OverrideOff},
		2:      {Override: domain.OverrideOn},
	}}}
	for _, device := range []bool{false, true} {
		resolver.forDevice = device
		policy, _ := resolver.resolve(groups, nil)
		if !policy.Groups[1].State.Active || policy.Groups[2].State.Active || policy.Groups[1].State.InheritedOn != device {
			t.Fatalf("invalid subgroup defaults for device=%v: %+v", device, policy)
		}
	}
}
