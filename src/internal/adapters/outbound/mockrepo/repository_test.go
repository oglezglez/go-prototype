package mockrepo

import (
	"context"
	"testing"
)

func TestRepositoryListItemsReturnsMockData(t *testing.T) {
	repository := NewRepository()

	items, err := repository.ListItems(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	if items[0].ID != "1" {
		t.Fatalf("expected first item id 1, got %q", items[0].ID)
	}
}
