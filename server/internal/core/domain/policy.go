package domain

type PolicyScope struct {
	WorkspaceID   int64
	DeviceGroupID int64
	DeviceID      int64
}

type Override string

const (
	OverrideInherit Override = "inherit"
	OverrideOn      Override = "on"
	OverrideOff     Override = "off"
)

type Binding struct {
	Override Override
	Schedule *ScheduleRef
}

type Bindings struct {
	DeviceGroupRuleGroups map[int64]Binding
	DeviceGroupRules      map[int64]Binding
	DeviceRuleGroups      map[int64]Binding
	DeviceRules           map[int64]Binding
}

type PolicyReason string

const (
	PolicyActive         PolicyReason = "Active"
	PolicyNotAttached    PolicyReason = "Not attached"
	PolicyOffRuleGroup   PolicyReason = "Off: rule group"
	PolicyOffDeviceGroup PolicyReason = "Off: device group"
	PolicyOffDevice      PolicyReason = "Off: device"
	PolicyOffRule        PolicyReason = "Off: rule"
	PolicyOffSchedule    PolicyReason = "Off: schedule"
)

type PolicyState struct {
	Binding             Binding
	AssignedIfInherited bool
	Reason              PolicyReason
	ScheduleID          *int64
}

func (s PolicyState) Assigned() bool {
	if s.Binding.Override == OverrideInherit {
		return s.AssignedIfInherited
	}
	return s.Binding.Override == OverrideOn
}

func (s PolicyState) Active() bool {
	return s.Reason == PolicyActive
}

type GroupState struct {
	Group RuleGroup
	State PolicyState
}

type RuleState struct {
	GroupID int64
	Rule    Rule
	State   PolicyState
}

type Policy struct {
	Groups   []GroupState
	Rules    []RuleState
	Compiled []CompiledRule
}
