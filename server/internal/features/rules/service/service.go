package service

import (
	"strings"

	rulespostgres "server/internal/features/rules/repository/postgres"
)

type RulesService struct {
	repo *rulespostgres.RulesRepository
}

func NewRulesService(repo *rulespostgres.RulesRepository) *RulesService {
	return &RulesService{repo: repo}
}

func normalizeOptionalIcon(icon *string) *string {
	if icon == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*icon)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}
