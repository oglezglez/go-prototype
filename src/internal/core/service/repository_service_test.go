package service

import (
	"context"
	"errors"
	"testing"

	"go-prototype/internal/core/domain"
)

type fakeRepository struct {
	items []domain.RepositoryItem
	err   error
}

func (repository fakeRepository) ListItems(_ context.Context) ([]domain.RepositoryItem, error) {
	if repository.err != nil {
		return nil, repository.err
	}
	return repository.items, nil
}

func TestRepositoryServiceListRepositoryItems(t *testing.T) {
	service := NewRepositoryService(fakeRepository{
		items: []domain.RepositoryItem{{ID: "1", Title: "demo"}},
	})

	items, err := service.ListRepositoryItems(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
}

func TestRepositoryServiceListRepositoryItemsReturnsError(t *testing.T) {
	expectedErr := errors.New("repository unavailable")
	service := NewRepositoryService(fakeRepository{err: expectedErr})

	_, err := service.ListRepositoryItems(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}
}
