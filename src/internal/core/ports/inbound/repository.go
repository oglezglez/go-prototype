package inbound

import (
	"context"

	"go-prototype/internal/core/domain"
)

type RepositoryUseCase interface {
	ListRepositoryItems(ctx context.Context) ([]domain.RepositoryItem, error)
}
