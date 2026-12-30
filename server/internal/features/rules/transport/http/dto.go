package http

import (
	"time"

	"server/internal/core/domain"

	"github.com/google/uuid"
)

type BuiltinVariableDTO struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type VariableDTO struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	Name        string    `json:"name"`
	Values      []string  `json:"values"`
	RefCount    int64     `json:"ref_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type IconDTO struct {
	Collection domain.IconCollection `json:"collection" enum:"logos,hugeicons"`
	Name       string                `json:"name" minLength:"1" maxLength:"64"`
	Color      *string               `json:"color,omitempty" minLength:"7" maxLength:"7"`
	Blend      *domain.IconBlendMode `json:"blend,omitempty" enum:"hard-light,color,multiply,screen,overlay,mask"`
}

func iconToDomain(dto *IconDTO) *domain.Icon {
	if dto == nil {
		return nil
	}
	return &domain.Icon{
		Collection: dto.Collection,
		Name:       dto.Name,
		Color:      dto.Color,
		Blend:      dto.Blend,
	}
}

func iconFromDomain(icon *domain.Icon) *IconDTO {
	if icon == nil {
		return nil
	}
	return &IconDTO{
		Collection: icon.Collection,
		Name:       icon.Name,
		Color:      icon.Color,
		Blend:      icon.Blend,
	}
}

type RuleGroupDTO struct {
	ScheduleID    *int64    `json:"schedule_id,omitempty"`
	ClearSchedule bool      `json:"clear_schedule,omitempty"`
	ID            int64     `json:"id"`
	WorkspaceID   int64     `json:"workspace_id"`
	ParentID      *int64    `json:"parent_id,omitempty"`
	Name          string    `json:"name"`
	Icon          *IconDTO  `json:"icon,omitempty"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type RulePathConditionDTO struct {
	Pattern string `json:"pattern"`
}

type RulePublisherConditionDTO struct {
	Publisher  string `json:"publisher"`
	Product    string `json:"product"`
	Binary     string `json:"binary"`
	MinVersion string `json:"min_version"`
	MaxVersion string `json:"max_version"`
}

type RuleHashConditionDTO struct {
	Algorithm  string `json:"algorithm"`
	Hash       string `json:"hash"`
	FileName   string `json:"file_name"`
	FileLength int64  `json:"file_length"`
}

type RuleConditionDTO struct {
	Path      *RulePathConditionDTO      `json:"path,omitempty"`
	Publisher *RulePublisherConditionDTO `json:"publisher,omitempty"`
	Hash      *RuleHashConditionDTO      `json:"hash,omitempty"`
}

type RuleDTO struct {
	ScheduleID     *int64                   `json:"schedule_id,omitempty"`
	ClearSchedule  bool                     `json:"clear_schedule,omitempty"`
	ID             int64                    `json:"id"`
	WorkspaceID    int64                    `json:"workspace_id"`
	Name           string                   `json:"name"`
	Icon           *IconDTO                 `json:"icon,omitempty"`
	IsActive       bool                     `json:"is_active"`
	Collection     domain.RuleCollection    `json:"collection" enum:"exe,script,msi,appx"`
	Action         domain.RuleAction        `json:"action" enum:"allow,deny"`
	ConditionType  domain.RuleConditionType `json:"condition_type" enum:"path,publisher,hash"`
	Condition      RuleConditionDTO         `json:"condition"`
	UserOrGroupSID string                   `json:"user_or_group_sid"`
	GroupIDs       []int64                  `json:"group_ids"`
	CreatedAt      time.Time                `json:"created_at"`
	UpdatedAt      time.Time                `json:"updated_at"`
}

type CompiledRuleDTO struct {
	UUID           uuid.UUID                `json:"uuid" format:"uuid"`
	Collection     domain.RuleCollection    `json:"collection" enum:"exe,script,msi,appx"`
	Action         domain.RuleAction        `json:"action" enum:"allow,deny"`
	ConditionType  domain.RuleConditionType `json:"condition_type" enum:"path,publisher,hash"`
	Condition      RuleConditionDTO         `json:"condition"`
	UserOrGroupSID string                   `json:"user_or_group_sid"`
	CanonicalKey   string                   `json:"canonical_key"`
}

func builtinVariablesDTO() []BuiltinVariableDTO {
	out := make([]BuiltinVariableDTO, 0, len(domain.BuiltinVariableOrder))
	for _, name := range domain.BuiltinVariableOrder {
		out = append(out, BuiltinVariableDTO{
			Name:  name,
			Value: domain.BuiltinVariables[name],
		})
	}
	return out
}

func variableDTOFromDomain(v domain.Variable) VariableDTO {
	vals := v.Values
	if vals == nil {
		vals = []string{}
	}
	return VariableDTO{
		ID:          v.ID,
		WorkspaceID: v.WorkspaceID,
		Name:        v.Name,
		Values:      vals,
		RefCount:    v.RefCount,
		CreatedAt:   v.CreatedAt,
		UpdatedAt:   v.UpdatedAt,
	}
}

func ruleGroupDTOFromDomain(g domain.RuleGroup) RuleGroupDTO {
	return RuleGroupDTO{
		ID:            g.ID,
		WorkspaceID:   g.WorkspaceID,
		ParentID:      g.ParentID,
		ScheduleID:    g.Schedule.ScheduleID(),
		ClearSchedule: g.Schedule.AlwaysOn(),
		Name:          g.Name,
		Icon:          iconFromDomain(g.Icon),
		IsActive:      g.IsActive,
		CreatedAt:     g.CreatedAt,
		UpdatedAt:     g.UpdatedAt,
	}
}

func conditionToDomain(dto RuleConditionDTO) domain.RuleCondition {
	var c domain.RuleCondition
	if dto.Path != nil {
		c.Path = &domain.RulePathCondition{Pattern: dto.Path.Pattern}
	}
	if dto.Publisher != nil {
		c.Publisher = &domain.RulePublisherCondition{
			Publisher:  dto.Publisher.Publisher,
			Product:    dto.Publisher.Product,
			Binary:     dto.Publisher.Binary,
			MinVersion: dto.Publisher.MinVersion,
			MaxVersion: dto.Publisher.MaxVersion,
		}
	}
	if dto.Hash != nil {
		c.Hash = &domain.RuleHashCondition{
			Algorithm:  dto.Hash.Algorithm,
			Hash:       dto.Hash.Hash,
			FileName:   dto.Hash.FileName,
			FileLength: dto.Hash.FileLength,
		}
	}
	return c
}

func conditionFromDomain(c domain.RuleCondition) RuleConditionDTO {
	var dto RuleConditionDTO
	if c.Path != nil {
		dto.Path = &RulePathConditionDTO{Pattern: c.Path.Pattern}
	}
	if c.Publisher != nil {
		dto.Publisher = &RulePublisherConditionDTO{
			Publisher:  c.Publisher.Publisher,
			Product:    c.Publisher.Product,
			Binary:     c.Publisher.Binary,
			MinVersion: c.Publisher.MinVersion,
			MaxVersion: c.Publisher.MaxVersion,
		}
	}
	if c.Hash != nil {
		dto.Hash = &RuleHashConditionDTO{
			Algorithm:  c.Hash.Algorithm,
			Hash:       c.Hash.Hash,
			FileName:   c.Hash.FileName,
			FileLength: c.Hash.FileLength,
		}
	}
	return dto
}

func ruleDTOFromDomain(r domain.Rule) RuleDTO {
	gids := r.GroupIDs
	if gids == nil {
		gids = []int64{}
	}
	return RuleDTO{
		ScheduleID:     r.Schedule.ScheduleID(),
		ClearSchedule:  r.Schedule.AlwaysOn(),
		ID:             r.ID,
		WorkspaceID:    r.WorkspaceID,
		Name:           r.Name,
		Icon:           iconFromDomain(r.Icon),
		IsActive:       r.IsActive,
		Collection:     r.Collection,
		Action:         r.Action,
		ConditionType:  r.ConditionType,
		Condition:      conditionFromDomain(r.Condition),
		UserOrGroupSID: r.UserOrGroupSID,
		GroupIDs:       gids,
		CreatedAt:      r.CreatedAt,
		UpdatedAt:      r.UpdatedAt,
	}
}

func compiledRuleDTOFromDomain(cr domain.CompiledRule) CompiledRuleDTO {
	return CompiledRuleDTO{
		UUID:           cr.UUID,
		Collection:     cr.Collection,
		Action:         cr.Action,
		ConditionType:  cr.ConditionType,
		Condition:      conditionFromDomain(cr.Condition),
		UserOrGroupSID: cr.UserOrGroupSID,
		CanonicalKey:   cr.CanonicalKey,
	}
}
