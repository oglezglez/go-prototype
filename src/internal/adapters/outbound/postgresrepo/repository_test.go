package postgresrepo

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestRepositoryListItems(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("expected sqlmock setup without error, got %v", err)
	}
	defer func() {
		_ = db.Close()
	}()

	repository := &Repository{db: db}

	rows := sqlmock.NewRows([]string{"id", "title"}).
		AddRow("1", "First mock item").
		AddRow("2", "Second mock item")
	mock.ExpectQuery("SELECT id, title FROM repository_items ORDER BY id").WillReturnRows(rows)

	items, err := repository.ListItems(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	if items[0].ID != "1" || items[1].ID != "2" {
		t.Fatalf("unexpected item ids %+v", items)
	}

	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("expected sql expectations to be met, got %v", err)
	}
}

func TestRepositoryListItemsReturnsQueryError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("expected sqlmock setup without error, got %v", err)
	}
	defer func() {
		_ = db.Close()
	}()

	repository := &Repository{db: db}
	mock.ExpectQuery("SELECT id, title FROM repository_items ORDER BY id").WillReturnError(context.DeadlineExceeded)

	if _, err := repository.ListItems(context.Background()); err == nil {
		t.Fatal("expected query error, got nil")
	}
}
