package mockrepo

import (
	"context"

	"go-prototype/internal/core/domain"
)

type Repository struct{}

func NewRepository() Repository {
	return Repository{}
}

func (repository Repository) ListItems(_ context.Context) ([]domain.RepositoryItem, error) {
	return []domain.RepositoryItem{
		{ID: "1", Title: "First mock item"},
		{ID: "2", Title: "Second mock item"},
	}, nil
}
