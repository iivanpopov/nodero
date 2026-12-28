package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"server/internal/core/apperr"
	"server/internal/core/domain"
	"strings"
	"unicode/utf8"
)

const (
	apiKeyPrefix           = "ndr_"
	apiKeyRandomBytes      = 32
	apiKeyDisplayPrefixLen = 12
)

func generateAPIKey() (rawKey string, keyHash []byte, keyPrefix string, err error) {
	buf := make([]byte, apiKeyRandomBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", nil, "", fmt.Errorf("read random bytes: %w", err)
	}

	rawKey = apiKeyPrefix + hex.EncodeToString(buf)
	sum := sha256.Sum256([]byte(rawKey))
	return rawKey, sum[:], rawKey[:apiKeyDisplayPrefixLen], nil
}

func (s *DeviceGroupsService) GetAPIKeys(ctx context.Context, workspaceID int64, groupID int64, userID int64) ([]domain.APIKey, error) {
	return s.repo.GetAPIKeysByDeviceGroupID(ctx, workspaceID, groupID, userID)
}

func (s *DeviceGroupsService) CreateAPIKey(ctx context.Context, workspaceID int64, groupID int64, userID int64, note string) (*domain.CreatedAPIKey, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > domain.MaxAPIKeyNoteLen {
		return nil, fmt.Errorf("note exceeds %d characters: %w", domain.MaxAPIKeyNoteLen, apperr.ErrInvalidArgument)
	}

	rawKey, keyHash, keyPrefix, err := generateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("generate api key: %w", err)
	}

	created, err := s.repo.CreateAPIKey(ctx, workspaceID, groupID, userID, keyHash, keyPrefix, note)
	if err != nil {
		return nil, err
	}

	return &domain.CreatedAPIKey{
		APIKey: *created,
		RawKey: rawKey,
	}, nil
}

func (s *DeviceGroupsService) AuthenticateAPIKey(ctx context.Context, token string) (*domain.APIKeyAuthContext, error) {
	keyHash := sha256.Sum256([]byte(token))

	authCtx, err := s.repo.GetAPIKeyByHash(ctx, keyHash[:])
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			return nil, fmt.Errorf("authenticate api key: %w", apperr.ErrUnauthorized)
		}

		return nil, fmt.Errorf("get api key: %w", err)
	}

	return authCtx, nil
}

func (s *DeviceGroupsService) DeleteAPIKey(ctx context.Context, workspaceID int64, groupID int64, keyID int64, userID int64) error {
	return s.repo.DeleteAPIKey(ctx, workspaceID, groupID, keyID, userID)
}
