package postgresrepo

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"go-prototype/internal/core/domain"
	config "go-prototype/pkg"

	_ "github.com/jackc/pgx/v5/stdlib"
)

const listItemsQuery = `SELECT id, title FROM repository_items ORDER BY id`

type Repository struct {
	db *sql.DB
}

func NewRepository(postgresConfig config.PostgresConfig) (*Repository, error) {
	db, err := sql.Open("pgx", postgresConfig.ConnectionString())
	if err != nil {
		return nil, fmt.Errorf("open postgres connection: %w", err)
	}

	db.SetMaxOpenConns(postgresConfig.MaxOpenConns)
	db.SetMaxIdleConns(postgresConfig.MaxIdleConns)
	db.SetConnMaxLifetime(postgresConfig.ConnMaxLifetime)

	pingContext, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := db.PingContext(pingContext); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}

	return &Repository{db: db}, nil
}

func (repository *Repository) ListItems(ctx context.Context) ([]domain.RepositoryItem, error) {
	rows, err := repository.db.QueryContext(ctx, listItemsQuery)
	if err != nil {
		return nil, fmt.Errorf("query repository items: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	items := make([]domain.RepositoryItem, 0)
	for rows.Next() {
		var item domain.RepositoryItem
		if err := rows.Scan(&item.ID, &item.Title); err != nil {
			return nil, fmt.Errorf("scan repository item: %w", err)
		}
		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate repository items: %w", err)
	}

	return items, nil
}

func (repository *Repository) Close() error {
	return repository.db.Close()
}
