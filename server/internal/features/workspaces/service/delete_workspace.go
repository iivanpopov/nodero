package service

import "context"

func (s *WorkspacesService) DeleteWorkspace(ctx context.Context, workspaceID int64, userID int64) error {
	return s.workspacesRepository.DeleteWorkspace(ctx, workspaceID, userID)
}
