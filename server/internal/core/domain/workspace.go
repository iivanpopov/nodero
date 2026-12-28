package domain

import (
	"fmt"
	"server/internal/core/apperr"
	"time"
)

const (
	MaxWorkspaceNameLen  = 128
	MaxWorkspacesPerUser = 3
)

type Workspace struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}

type WorkspaceMemberRole string

const (
	WorkspaceMemberRoleOwner  WorkspaceMemberRole = "owner"
	WorkspaceMemberRoleMember WorkspaceMemberRole = "member"
)

type WorkspaceMember struct {
	ID          int64
	WorkspaceID int64
	UserID      int64
	Role        WorkspaceMemberRole
}

func (m *WorkspaceMember) Validate() error {
	if m.Role != WorkspaceMemberRoleOwner && m.Role != WorkspaceMemberRoleMember {
		return fmt.Errorf("%w: invalid member role %v", apperr.ErrInvalidArgument, m.Role)
	}

	return nil
}
