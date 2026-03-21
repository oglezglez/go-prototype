package mongodbrepo

import (
	"context"
	"fmt"

	"go-prototype/internal/core/domain"
	config "go-prototype/pkg"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type collectionAPI interface {
	Find(ctx context.Context, filter interface{}, opts ...*options.FindOptions) (cursorAPI, error)
}

type cursorAPI interface {
	Next(ctx context.Context) bool
	Decode(val interface{}) error
	Err() error
	Close(ctx context.Context) error
}

type mongoCollection struct {
	collection *mongo.Collection
}

func (collection mongoCollection) Find(ctx context.Context, filter interface{}, opts ...*options.FindOptions) (cursorAPI, error) {
	cursor, err := collection.collection.Find(ctx, filter, opts...)
	if err != nil {
		return nil, err
	}
	return mongoCursor{cursor: cursor}, nil
}

type mongoCursor struct {
	cursor *mongo.Cursor
}

func (cursor mongoCursor) Next(ctx context.Context) bool {
	return cursor.cursor.Next(ctx)
}

func (cursor mongoCursor) Decode(val interface{}) error {
	return cursor.cursor.Decode(val)
}

func (cursor mongoCursor) Err() error {
	return cursor.cursor.Err()
}

func (cursor mongoCursor) Close(ctx context.Context) error {
	return cursor.cursor.Close(ctx)
}

type Repository struct {
	client     *mongo.Client
	collection collectionAPI
}

func NewRepository(mongoCfg config.MongoConfig) (*Repository, error) {
	connectContext, cancel := context.WithTimeout(context.Background(), mongoCfg.ConnectTimeout)
	defer cancel()

	client, err := mongo.Connect(connectContext, options.Client().ApplyURI(mongoCfg.URI))
	if err != nil {
		return nil, fmt.Errorf("connect mongodb: %w", err)
	}

	if err := client.Ping(connectContext, nil); err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("ping mongodb: %w", err)
	}

	collection := client.Database(mongoCfg.Database).Collection(mongoCfg.Collection)
	return &Repository{
		client:     client,
		collection: mongoCollection{collection: collection},
	}, nil
}

func (repository *Repository) ListItems(ctx context.Context) ([]domain.RepositoryItem, error) {
	cursor, err := repository.collection.Find(ctx, bson.D{}, options.Find().SetSort(bson.D{{Key: "id", Value: 1}}))
	if err != nil {
		return nil, fmt.Errorf("query repository items: %w", err)
	}
	defer func() {
		_ = cursor.Close(ctx)
	}()

	items := make([]domain.RepositoryItem, 0)
	for cursor.Next(ctx) {
		var document struct {
			ID    string `bson:"id"`
			Title string `bson:"title"`
		}
		if err := cursor.Decode(&document); err != nil {
			return nil, fmt.Errorf("decode repository item: %w", err)
		}
		items = append(items, domain.RepositoryItem{ID: document.ID, Title: document.Title})
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("iterate repository items: %w", err)
	}

	return items, nil
}

func (repository *Repository) Close() error {
	if repository.client == nil {
		return nil
	}
	return repository.client.Disconnect(context.Background())
}
