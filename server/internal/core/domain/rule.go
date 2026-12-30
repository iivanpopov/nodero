package domain

import (
	"fmt"
	"strings"
	"time"

	"server/internal/core/apperr"

	"github.com/google/uuid"
)

type RuleCollection string

const (
	RuleCollectionExe    RuleCollection = "exe"
	RuleCollectionScript RuleCollection = "script"
	RuleCollectionMSI    RuleCollection = "msi"
	RuleCollectionAppx   RuleCollection = "appx"
)

type RuleAction string

const (
	RuleActionAllow RuleAction = "allow"
	RuleActionDeny  RuleAction = "deny"
)

type RuleConditionType string

const (
	RuleConditionPath      RuleConditionType = "path"
	RuleConditionPublisher RuleConditionType = "publisher"
	RuleConditionHash      RuleConditionType = "hash"
)

const (
	MaxTemplateFanOut   = 64
	MaxDeviceRules      = 2000
	MaxRuleGroupDepth   = 6
	MaxRuleNameLen      = 128
	MaxRuleGroupNameLen = 128
	MaxRuleSIDLen       = 64
	MaxVariableNameLen  = 64
	MaxVariableValueLen = 512
	DefaultRuleSID      = "S-1-1-0"
)

var BuiltinVariables = map[string]string{
	"os_drive":      "%OSDRIVE%",
	"windir":        "%WINDIR%",
	"system32":      "%SYSTEM32%",
	"program_files": "%PROGRAMFILES%",
	"removable":     "%REMOVABLE%",
	"hot":           "%HOT%",
	"local_appdata": `%OSDRIVE%\Users\*\AppData\Local`,
	"appdata":       `%OSDRIVE%\Users\*\AppData\Roaming`,
}

var BuiltinVariableOrder = []string{
	"os_drive",
	"windir",
	"system32",
	"program_files",
	"removable",
	"hot",
	"local_appdata",
	"appdata",
}

type RulePathCondition struct {
	Pattern string `json:"pattern"`
}

type RulePublisherCondition struct {
	Publisher  string `json:"publisher"`
	Product    string `json:"product"`
	Binary     string `json:"binary"`
	MinVersion string `json:"min_version"`
	MaxVersion string `json:"max_version"`
}

type RuleHashCondition struct {
	Algorithm  string `json:"algorithm"`
	Hash       string `json:"hash"`
	FileName   string `json:"file_name"`
	FileLength int64  `json:"file_length"`
}

type RuleCondition struct {
	Path      *RulePathCondition      `json:"path,omitempty"`
	Publisher *RulePublisherCondition `json:"publisher,omitempty"`
	Hash      *RuleHashCondition      `json:"hash,omitempty"`
}

type Variable struct {
	ID          int64
	WorkspaceID int64
	Name        string
	Values      []string
	RefCount    int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type VariableRefBlocker struct {
	RuleID     int64
	RuleName   string
	GroupNames []string
}

type RuleGroupNode struct {
	ID       int64
	ParentID *int64
}

type RuleGroup struct {
	ScheduleID    *int64
	ClearSchedule bool
	ID            int64
	WorkspaceID   int64
	ParentID      *int64
	Name          string
	Icon          *Icon
	IsActive      bool
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Rule struct {
	ID             int64
	WorkspaceID    int64
	Name           string
	Icon           *Icon
	IsActive       bool
	Collection     RuleCollection
	Action         RuleAction
	ConditionType  RuleConditionType
	Condition      RuleCondition
	UserOrGroupSID string
	GroupIDs       []int64
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type CompiledRule struct {
	UUID           uuid.UUID
	Collection     RuleCollection
	Action         RuleAction
	ConditionType  RuleConditionType
	Condition      RuleCondition
	UserOrGroupSID string
	SourceRuleID   int64
	CanonicalKey   string
}

var (
	ErrInvalidRuleGroupName      = fmt.Errorf("%w: invalid rule group name", apperr.ErrInvalidArgument)
	ErrRuleGroupMaxDepth         = fmt.Errorf("%w: rule group max depth exceeded", apperr.ErrInvalidArgument)
	ErrRuleGroupSelfParent       = fmt.Errorf("%w: rule group cannot be its own parent", apperr.ErrInvalidArgument)
	ErrRuleGroupDescendantParent = fmt.Errorf("%w: rule group cannot move inside its descendant", apperr.ErrInvalidArgument)
	ErrRuleGroupCycle            = fmt.Errorf("%w: rule group cycle detected", apperr.ErrInvalidArgument)
	ErrRuleGroupMissing          = fmt.Errorf("%w: one or more rule groups missing", apperr.ErrInvalidArgument)
	ErrInvalidGroupID            = fmt.Errorf("%w: invalid rule group id", apperr.ErrInvalidArgument)
)

type UnknownVariableError struct {
	Name string
}

func (e *UnknownVariableError) Error() string {
	return fmt.Sprintf("unknown variable {{%s}}", e.Name)
}

func (e *UnknownVariableError) Unwrap() error {
	return apperr.ErrInvalidArgument
}

type VariableInUseError struct {
	Name     string
	Blockers []VariableRefBlocker
}

func (e *VariableInUseError) Error() string {
	names := make([]string, 0, len(e.Blockers))
	for _, b := range e.Blockers {
		if len(b.GroupNames) > 0 {
			names = append(names, fmt.Sprintf("%s (%s)", b.RuleName, strings.Join(b.GroupNames, ", ")))
		} else {
			names = append(names, b.RuleName)
		}
	}
	return fmt.Sprintf("variable %q is still used by rules: %s", e.Name, strings.Join(names, "; "))
}

func (e *VariableInUseError) Unwrap() error {
	return apperr.ErrConflict
}
