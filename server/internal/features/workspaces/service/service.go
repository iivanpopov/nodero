package service

import (
	"context"
	"server/internal/core/domain"
)

type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type WorkspacesRepository interface {
	LockUserForWorkspaceCreate(ctx context.Context, userID int64) error
	CreateWorkspace(ctx context.Context, name string) (*domain.Workspace, error)
	CreateWorkspaceMember(ctx context.Context, workspaceID int64, userID int64, role string) (*domain.WorkspaceMember, error)
	GetWorkspacesByUserID(ctx context.Context, userID int64) ([]domain.Workspace, error)
	CountWorkspacesByUserID(ctx context.Context, userID int64) (int64, error)
	UpdateWorkspace(ctx context.Context, workspaceID int64, userID int64, name string) (*domain.Workspace, error)
	DeleteWorkspace(ctx context.Context, workspaceID int64, userID int64) error
}

type WorkspacesService struct {
	txManager            TxManager
	workspacesRepository WorkspacesRepository
}

func NewWorkspacesService(txManager TxManager, workspacesRepository WorkspacesRepository) *WorkspacesService {
	return &WorkspacesService{
		txManager:            txManager,
		workspacesRepository: workspacesRepository,
	}
}
