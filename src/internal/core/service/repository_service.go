package service

import (
	"context"

	"go-prototype/internal/core/domain"
	outbound "go-prototype/internal/core/ports/outbound"
)

type RepositoryService struct {
	repository outbound.Repository
}

func NewRepositoryService(repository outbound.Repository) RepositoryService {
	return RepositoryService{repository: repository}
}

func (service RepositoryService) ListRepositoryItems(ctx context.Context) ([]domain.RepositoryItem, error) {
	return service.repository.ListItems(ctx)
}
