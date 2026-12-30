package service

import (
	"testing"

	"server/internal/core/domain"
)

func TestPolicyPrecedence(t *testing.T) {
	parent, on, off := int64(1), int64(20), int64(30)
	is_active := domain.Binding{Override: domain.OverrideOn}
	scheduled := domain.Binding{Override: domain.OverrideOn, Schedule: &domain.ScheduleRef{ID: &on}}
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
		{"device schedule beats group", domain.Binding{Override: domain.OverrideOn, Schedule: &domain.ScheduleRef{ID: &off}}, scheduled, none, domain.PolicyActive},
		{"device opt-out", scheduled, disable, none, domain.PolicyOffDevice},
		{"device overrides group default", disable, scheduled, none, domain.PolicyActive},
		{"explicit rule overrides device default", scheduled, disable, scheduled, domain.PolicyActive},
		{"direct rule", none, none, scheduled, domain.PolicyActive},
		{"rule opt-out", scheduled, none, disable, domain.PolicyOffDevice},
	} {
		t.Run(tt.name, func(t *testing.T) {
			groups := []domain.RuleGroup{{ID: 2, ParentID: &parent, IsActive: true, Schedule: &domain.ScheduleRef{ID: &off}}, {ID: parent, IsActive: true}}
			rules := []domain.Rule{{ID: 3, IsActive: true, GroupIDs: []int64{2}}}
			bindings := domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: tt.group},
				DeviceRuleGroups:      map[int64]domain.Binding{parent: tt.device},
				DeviceRules:           map[int64]domain.Binding{3: tt.rule},
			}
			resolver := policyResolver{bindings: bindings, forDevice: true, activeSchedules: map[int64]bool{on: true}}
			policy, selected := resolver.resolve(groups, rules)
			if len(policy.Rules) != 1 {
				t.Fatalf("expected one membership, got %d", len(policy.Rules))
			}
			state := policy.Rules[0].State
			if state.Reason != tt.reason || state.Active() != (tt.reason == domain.PolicyActive) {
				t.Fatalf("expected %s, got %+v", tt.reason, state)
			}
			if (len(selected) == 1) != state.Active() {
				t.Fatalf("unexpected selected rules: %+v", selected)
			}
		})
	}
}

func TestSharedMembership(t *testing.T) {
	groups := []domain.RuleGroup{{ID: 1, IsActive: false}, {ID: 2, IsActive: true}}
	rules := []domain.Rule{{ID: 3, IsActive: true, GroupIDs: []int64{1, 2}}, {ID: 4, IsActive: false, GroupIDs: []int64{2}}}
	is_active := domain.Binding{Override: domain.OverrideOn}
	bindings := domain.Bindings{DeviceGroupRuleGroups: map[int64]domain.Binding{1: is_active, 2: is_active}}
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
		DeviceGroupRuleGroups: map[int64]domain.Binding{groupID: {Override: domain.OverrideOn}},
		DeviceRuleGroups:      map[int64]domain.Binding{groupID: {Override: domain.OverrideOff}},
		DeviceRules:           map[int64]domain.Binding{2: {Override: domain.OverrideOff}},
	}}
	policy, selected := resolver.resolve([]domain.RuleGroup{{ID: groupID, IsActive: true}}, []domain.Rule{{ID: 2, GroupIDs: []int64{groupID}, IsActive: true}})
	if !policy.Groups[0].State.Active() || !policy.Rules[0].State.Active() || len(selected) != 1 {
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
		DeviceGroupRuleGroups: map[int64]domain.Binding{parent: on},
		DeviceRuleGroups:      map[int64]domain.Binding{parent: off},
		DeviceRules:           map[int64]domain.Binding{3: on},
	}}
	policy, selected := resolver.resolve(groups, rules)
	if len(selected) != 1 || selected[0].ID != 3 || policy.Rules[1].State.Active() {
		t.Fatalf("expected only the selected rule: %+v", policy.Rules)
	}
	if !policy.Groups[0].State.AssignedIfInherited || policy.Rules[0].State.AssignedIfInherited || policy.Rules[1].State.AssignedIfInherited {
		t.Fatalf("incorrect defaults: %+v", policy)
	}
	delete(resolver.bindings.DeviceRules, 3)
	if _, selected := resolver.resolve(groups, rules); len(selected) != 0 {
		t.Fatal("removing the override should restore the disabled group default")
	}
	resolver.bindings.DeviceRules[3] = on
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
	resolver := policyResolver{bindings: domain.Bindings{DeviceGroupRuleGroups: map[int64]domain.Binding{
		parent: {Override: domain.OverrideOff},
		2:      {Override: domain.OverrideOn},
	}}}
	for _, device := range []bool{false, true} {
		resolver.forDevice = device
		policy, _ := resolver.resolve(groups, nil)
		if !policy.Groups[1].State.Active() || policy.Groups[2].State.Active() || policy.Groups[1].State.AssignedIfInherited != device {
			t.Fatalf("invalid subgroup defaults for device=%v: %+v", device, policy)
		}
	}
}

func TestDeviceGroupRuleOverrides(t *testing.T) {
	parent, schedGroup, schedDevice := int64(1), int64(20), int64(30)
	on := domain.Binding{Override: domain.OverrideOn}
	off := domain.Binding{Override: domain.OverrideOff}
	onGroupSched := domain.Binding{Override: domain.OverrideOn, Schedule: &domain.ScheduleRef{ID: &schedGroup}}
	onDeviceSched := domain.Binding{Override: domain.OverrideOn, Schedule: &domain.ScheduleRef{ID: &schedDevice}}

	groups := []domain.RuleGroup{{ID: parent, IsActive: true}}
	rules := []domain.Rule{
		{ID: 10, GroupIDs: []int64{parent}, IsActive: true},
		{ID: 11, GroupIDs: []int64{parent}, IsActive: true},
	}

	for _, tt := range []struct {
		name           string
		forDevice      bool
		bindings       domain.Bindings
		wantRule10     domain.PolicyReason
		wantRule11     domain.PolicyReason
		wantSchedule10 *int64
		wantBinding10  domain.Override
	}{
		{
			name: "should allow a device group to disable a single rule inside an enabled rule group",
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: on},
				DeviceGroupRules:      map[int64]domain.Binding{10: off},
			},
			wantRule10:    domain.PolicyOffDeviceGroup,
			wantRule11:    domain.PolicyActive,
			wantBinding10: domain.OverrideOff,
		},
		{
			name: "should allow a device group to enable a single rule inside a disabled device-group binding",
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: off},
				DeviceGroupRules:      map[int64]domain.Binding{10: on},
			},
			wantRule10:    domain.PolicyActive,
			wantRule11:    domain.PolicyOffDeviceGroup,
			wantBinding10: domain.OverrideOn,
		},
		{
			name:      "should let a device rule override beat a device-group rule override (off over on)",
			forDevice: true,
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: on},
				DeviceGroupRules:      map[int64]domain.Binding{10: on},
				DeviceRules:           map[int64]domain.Binding{10: off},
			},
			wantRule10:    domain.PolicyOffDevice,
			wantRule11:    domain.PolicyActive,
			wantBinding10: domain.OverrideOff,
		},
		{
			name:      "should let a device rule override beat a device-group rule override (on over off)",
			forDevice: true,
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: on},
				DeviceGroupRules:      map[int64]domain.Binding{10: off},
				DeviceRules:           map[int64]domain.Binding{10: on},
			},
			wantRule10:    domain.PolicyActive,
			wantRule11:    domain.PolicyActive,
			wantBinding10: domain.OverrideOn,
		},
		{
			name:      "should let a device rule-group off override beat a device-group rule on override",
			forDevice: true,
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: on},
				DeviceRuleGroups:      map[int64]domain.Binding{parent: off},
				DeviceGroupRules:      map[int64]domain.Binding{10: on},
			},
			wantRule10:    domain.PolicyOffDevice,
			wantRule11:    domain.PolicyOffDevice,
			wantBinding10: domain.OverrideInherit,
		},
		{
			name:      "should let a device rule-group on override and schedule beat a device-group rule off override and schedule",
			forDevice: true,
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: off},
				DeviceRuleGroups:      map[int64]domain.Binding{parent: onDeviceSched},
				DeviceGroupRules:      map[int64]domain.Binding{10: onGroupSched, 11: off},
			},
			wantRule10:     domain.PolicyActive,
			wantRule11:     domain.PolicyActive,
			wantSchedule10: &schedDevice,
			wantBinding10:  domain.OverrideInherit,
		},
		{
			name: "should ignore device group and rule bindings when resolving device-group scope",
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: on},
				DeviceGroupRules:      map[int64]domain.Binding{10: on},
				DeviceRuleGroups:      map[int64]domain.Binding{parent: off},
				DeviceRules:           map[int64]domain.Binding{10: off, 11: off},
			},
			wantRule10:    domain.PolicyActive,
			wantRule11:    domain.PolicyActive,
			wantBinding10: domain.OverrideOn,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			resolver := policyResolver{
				bindings:        tt.bindings,
				forDevice:       tt.forDevice,
				activeSchedules: map[int64]bool{schedGroup: true, schedDevice: true},
			}
			policy, _ := resolver.resolve(groups, rules)
			if len(policy.Rules) != 2 {
				t.Fatalf("expected 2 rule states, got %d", len(policy.Rules))
			}

			r10, r11 := policy.Rules[0].State, policy.Rules[1].State
			if r10.Reason != tt.wantRule10 || r10.Active() != (tt.wantRule10 == domain.PolicyActive) {
				t.Fatalf("rule 10: expected %s, got %+v", tt.wantRule10, r10)
			}
			if r11.Reason != tt.wantRule11 || r11.Active() != (tt.wantRule11 == domain.PolicyActive) {
				t.Fatalf("rule 11: expected %s, got %+v", tt.wantRule11, r11)
			}
			if r10.Binding.Override != tt.wantBinding10 {
				t.Fatalf("rule 10 binding override: expected %s, got %s", tt.wantBinding10, r10.Binding.Override)
			}
			if !sameSchedule(r10.ScheduleID, tt.wantSchedule10) {
				t.Fatalf("rule 10 schedule: expected %v, got %v", scheduleValue(tt.wantSchedule10), scheduleValue(r10.ScheduleID))
			}
		})
	}
	t.Run("should allow direct device or device-group override on a rule with no groups", func(t *testing.T) {
		ungrouped := []domain.Rule{{ID: 99, IsActive: true}}
		for _, tt := range []struct {
			name      string
			forDevice bool
			bindings  domain.Bindings
			want      domain.PolicyReason
		}{
			{
				name:     "device-group on",
				bindings: domain.Bindings{DeviceGroupRules: map[int64]domain.Binding{99: on}},
				want:     domain.PolicyActive,
			},
			{
				name:      "device on beats device-group off",
				forDevice: true,
				bindings: domain.Bindings{
					DeviceGroupRules: map[int64]domain.Binding{99: off},
					DeviceRules:      map[int64]domain.Binding{99: on},
				},
				want: domain.PolicyActive,
			},
			{
				name: "unbound",
				want: domain.PolicyNotAttached,
			},
		} {
			t.Run(tt.name, func(t *testing.T) {
				resolver := policyResolver{bindings: tt.bindings, forDevice: tt.forDevice}
				policy, selected := resolver.resolve(groups, ungrouped)
				if len(policy.Rules) != 1 || policy.Rules[0].GroupID != 0 {
					t.Fatalf("expected single virtual-root state, got %+v", policy.Rules)
				}
				state := policy.Rules[0].State
				if state.Reason != tt.want || state.Active() != (tt.want == domain.PolicyActive) {
					t.Fatalf("expected %s, got %+v", tt.want, state)
				}
				if (len(selected) == 1) != state.Active() {
					t.Fatalf("unexpected selected rules: %+v", selected)
				}
			})
		}
	})
}

func TestScheduleClearAndIsolation(t *testing.T) {
	parent, child, schedActive, schedInactive := int64(1), int64(2), int64(20), int64(30)
	on := domain.Binding{Override: domain.OverrideOn}
	onClear := domain.Binding{Override: domain.OverrideOn, Schedule: &domain.ScheduleRef{}}
	onInactive := domain.Binding{Override: domain.OverrideOn, Schedule: &domain.ScheduleRef{ID: &schedInactive}}
	onActive := domain.Binding{Override: domain.OverrideOn, Schedule: &domain.ScheduleRef{ID: &schedActive}}

	for _, tt := range []struct {
		name         string
		forDevice    bool
		groups       []domain.RuleGroup
		rules        []domain.Rule
		bindings     domain.Bindings
		wantReason   domain.PolicyReason
		wantSchedule *int64
	}{
		{
			name: "should inherit parent schedule when a child sets on with schedule_id nil and clear_schedule false",
			groups: []domain.RuleGroup{
				{ID: parent, IsActive: true},
				{ID: child, ParentID: &parent, IsActive: true},
			},
			rules: []domain.Rule{{ID: 10, GroupIDs: []int64{child}, IsActive: true}},
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{
					parent: onInactive,
					child:  on,
				},
			},
			wantReason:   domain.PolicyOffSchedule,
			wantSchedule: &schedInactive,
		},
		{
			name: "should clear an inherited same-layer schedule and run always-on when a child sets on with clear_schedule true",
			groups: []domain.RuleGroup{
				{ID: parent, IsActive: true},
				{ID: child, ParentID: &parent, IsActive: true},
			},
			rules: []domain.Rule{{ID: 10, GroupIDs: []int64{child}, IsActive: true}},
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{
					parent: onInactive,
					child:  onClear,
				},
			},
			wantReason:   domain.PolicyActive,
			wantSchedule: nil,
		},
		{
			name: "should clear a lower-layer rule-group schedule when device-group sets on with clear_schedule true",
			groups: []domain.RuleGroup{
				{ID: parent, IsActive: true, Schedule: &domain.ScheduleRef{ID: &schedInactive}},
			},
			rules: []domain.Rule{{ID: 10, GroupIDs: []int64{parent}, IsActive: true}},
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: onClear},
			},
			wantReason:   domain.PolicyActive,
			wantSchedule: nil,
		},
		{
			name:      "should clear a lower-layer rule-group schedule when device sets on with clear_schedule true",
			forDevice: true,
			groups: []domain.RuleGroup{
				{ID: parent, IsActive: true, Schedule: &domain.ScheduleRef{ID: &schedInactive}},
			},
			rules: []domain.Rule{{ID: 10, GroupIDs: []int64{parent}, IsActive: true}},
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: onInactive},
				DeviceRuleGroups:      map[int64]domain.Binding{parent: onClear},
			},
			wantReason:   domain.PolicyActive,
			wantSchedule: nil,
		},
		{
			name: "should allow a child rule group to clear its parent rule group global schedule via clear_schedule true",
			groups: []domain.RuleGroup{
				{ID: parent, IsActive: true, Schedule: &domain.ScheduleRef{ID: &schedInactive}},
				{ID: child, ParentID: &parent, IsActive: true, Schedule: &domain.ScheduleRef{}},
			},
			rules: []domain.Rule{{ID: 10, GroupIDs: []int64{child}, IsActive: true}},
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: on},
			},
			wantReason:   domain.PolicyActive,
			wantSchedule: nil,
		},
		{
			name: "should not leak any schedule to descendants from an off binding",
			groups: []domain.RuleGroup{
				{ID: parent, IsActive: true},
				{ID: child, ParentID: &parent, IsActive: true},
			},
			rules: []domain.Rule{{ID: 10, GroupIDs: []int64{child}, IsActive: true}},
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{
					parent: {Override: domain.OverrideOff, Schedule: &domain.ScheduleRef{ID: &schedInactive}},
					child:  on,
				},
			},
			wantReason:   domain.PolicyActive,
			wantSchedule: nil,
		},
		{
			name:      "should not leak any schedule from a device off binding to a child on binding",
			forDevice: true,
			groups: []domain.RuleGroup{
				{ID: parent, IsActive: true},
				{ID: child, ParentID: &parent, IsActive: true},
			},
			rules: []domain.Rule{{ID: 10, GroupIDs: []int64{child}, IsActive: true}},
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: onActive},
				DeviceRuleGroups:      map[int64]domain.Binding{parent: {Override: domain.OverrideOff, Schedule: &domain.ScheduleRef{ID: &schedInactive}}, child: on},
			},
			wantReason:   domain.PolicyActive,
			wantSchedule: &schedActive,
		},
		{
			name: "should restore a rule-group schedule on a grandchild after a child cleared it",
			groups: []domain.RuleGroup{
				{ID: parent, IsActive: true, Schedule: &domain.ScheduleRef{ID: &schedInactive}},
				{ID: child, ParentID: &parent, IsActive: true, Schedule: &domain.ScheduleRef{}},
				{ID: 3, ParentID: &child, IsActive: true, Schedule: &domain.ScheduleRef{ID: &schedActive}},
			},
			rules: []domain.Rule{{ID: 10, GroupIDs: []int64{3}, IsActive: true}},
			bindings: domain.Bindings{
				DeviceGroupRuleGroups: map[int64]domain.Binding{parent: on},
			},
			wantReason:   domain.PolicyActive,
			wantSchedule: &schedActive,
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			resolver := policyResolver{
				bindings:        tt.bindings,
				forDevice:       tt.forDevice,
				activeSchedules: map[int64]bool{schedActive: true},
			}
			policy, _ := resolver.resolve(tt.groups, tt.rules)
			if len(policy.Rules) != 1 {
				t.Fatalf("expected 1 rule state, got %d", len(policy.Rules))
			}

			state := policy.Rules[0].State
			if state.Reason != tt.wantReason || state.Active() != (tt.wantReason == domain.PolicyActive) {
				t.Fatalf("expected %s, got %+v", tt.wantReason, state)
			}
			if !sameSchedule(state.ScheduleID, tt.wantSchedule) {
				t.Fatalf("expected schedule %v, got %v", scheduleValue(tt.wantSchedule), scheduleValue(state.ScheduleID))
			}
		})
	}
}

func sameSchedule(a, b *int64) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func scheduleValue(id *int64) any {
	if id == nil {
		return nil
	}
	return *id
}

func TestRuleScheduleOnEveryMembership(t *testing.T) {
	active, inactive := int64(10), int64(11)
	groups := []domain.RuleGroup{{ID: 1, IsActive: true, Schedule: &domain.ScheduleRef{ID: &inactive}}, {ID: 2, IsActive: true, Schedule: &domain.ScheduleRef{ID: &active}}}
	rule := domain.Rule{ID: 3, IsActive: true, GroupIDs: []int64{1, 2}, Schedule: &domain.ScheduleRef{ID: &inactive}}
	on := domain.Binding{Override: domain.OverrideOn}
	r := policyResolver{bindings: domain.Bindings{DeviceGroupRuleGroups: map[int64]domain.Binding{1: on, 2: on}}, forDevice: true, activeSchedules: map[int64]bool{active: true}}
	check := func(id *int64, enabled bool) {
		t.Helper()
		policy, selected := r.resolve(groups, []domain.Rule{rule})
		if len(policy.Rules) != 2 || (len(selected) == 1) != enabled || len(selected) > 1 {
			t.Fatalf("unexpected selection %+v", policy)
		}
		for _, entry := range policy.Rules {
			if entry.State.Active() != enabled || !sameSchedule(entry.State.ScheduleID, id) {
				t.Fatalf("unexpected schedule %+v", entry.State)
			}
		}
	}
	check(&inactive, false)
	rule.Schedule = &domain.ScheduleRef{}
	check(nil, true)
	r.bindings.DeviceGroupRules = map[int64]domain.Binding{3: {Override: domain.OverrideOn, Schedule: &domain.ScheduleRef{ID: &inactive}}}
	check(&inactive, false)
	r.bindings.DeviceRules = map[int64]domain.Binding{3: {Override: domain.OverrideOn, Schedule: &domain.ScheduleRef{ID: &active}}}
	check(&active, true)
	rule.IsActive = false
	check(&active, false)
}

func TestSharedScheduledRuleStaysInactiveWhenGroupIsUnassigned(t *testing.T) {
	groups := []domain.RuleGroup{{ID: 1, IsActive: true}, {ID: 2, IsActive: true}}
	rules := []domain.Rule{{ID: 7, IsActive: true, GroupIDs: []int64{1, 2}}}
	on := domain.Binding{Override: domain.OverrideOn}
	scheduleID := int64(4)
	r := policyResolver{bindings: domain.Bindings{
		DeviceGroupRuleGroups: map[int64]domain.Binding{1: on, 2: on},
		DeviceGroupRules:      map[int64]domain.Binding{7: {Override: domain.OverrideOn, Schedule: &domain.ScheduleRef{ID: &scheduleID}}},
	}}
	for _, attached := range []bool{true, false} {
		if !attached {
			delete(r.bindings.DeviceGroupRuleGroups, 1)
		}
		policy, selected := r.resolve(groups, rules)
		if len(selected) != 0 || len(policy.Rules) != 2 || policy.Groups[0].State.Assigned() != attached {
			t.Fatalf("unexpected selection: %+v", policy)
		}
		for _, entry := range policy.Rules {
			state := entry.State
			if !state.Assigned() || state.Active() || state.Binding.Override == domain.OverrideInherit || state.Reason != domain.PolicyOffSchedule || !sameSchedule(state.ScheduleID, &scheduleID) {
				t.Fatalf("lost shared assignment: %+v", state)
			}
		}
	}
	r.forDevice = true
	policy, _ := r.resolve(groups, rules)
	for _, entry := range policy.Rules {
		if entry.State.Binding.Override != domain.OverrideInherit || !entry.State.Assigned() || entry.State.Active() {
			t.Fatalf("expected inherited but inactive rule: %+v", entry.State)
		}
	}
}
