package outbound

import (
	"context"

	"go-prototype/internal/core/domain"
)

type Repository interface {
	ListItems(ctx context.Context) ([]domain.RepositoryItem, error)
}
