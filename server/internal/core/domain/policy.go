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
	Override      Override
	ScheduleID    *int64
	ClearSchedule bool
}

type Bindings struct {
	Groups     map[int64]Binding
	GroupRules map[int64]Binding
	Devices    map[int64]Binding
	Rules      map[int64]Binding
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
	Active      bool
	InheritedOn bool
	Reason      PolicyReason
	ScheduleID  *int64
	Binding     Binding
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
