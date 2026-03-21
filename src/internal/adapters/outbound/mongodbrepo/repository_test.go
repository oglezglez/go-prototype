package mongodbrepo

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/mongo/options"
)

type fakeCollection struct {
	cursor cursorAPI
	err    error
}

func (collection fakeCollection) Find(_ context.Context, _ interface{}, _ ...*options.FindOptions) (cursorAPI, error) {
	if collection.err != nil {
		return nil, collection.err
	}
	return collection.cursor, nil
}

type fakeCursor struct {
	documents []struct {
		ID    string
		Title string
	}
	err   error
	index int
}

func (cursor *fakeCursor) Next(_ context.Context) bool {
	if cursor.index >= len(cursor.documents) {
		return false
	}
	cursor.index++
	return true
}

func (cursor *fakeCursor) Decode(val interface{}) error {
	target, ok := val.(*struct {
		ID    string `bson:"id"`
		Title string `bson:"title"`
	})
	if !ok {
		return errors.New("unexpected decode target")
	}

	document := cursor.documents[cursor.index-1]
	target.ID = document.ID
	target.Title = document.Title
	return nil
}

func (cursor *fakeCursor) Err() error {
	return cursor.err
}

func (cursor *fakeCursor) Close(_ context.Context) error {
	return nil
}

func TestRepositoryListItems(t *testing.T) {
	cursor := &fakeCursor{documents: []struct {
		ID    string
		Title string
	}{
		{ID: "1", Title: "First mongo item"},
		{ID: "2", Title: "Second mongo item"},
	}}
	repository := &Repository{collection: fakeCollection{cursor: cursor}}

	items, err := repository.ListItems(context.Background())
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	if items[0].ID != "1" || items[1].ID != "2" {
		t.Fatalf("unexpected items %+v", items)
	}
}

func TestRepositoryListItemsReturnsFindError(t *testing.T) {
	expectedErr := errors.New("find failed")
	repository := &Repository{collection: fakeCollection{err: expectedErr}}

	_, err := repository.ListItems(context.Background())
	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected error %v, got %v", expectedErr, err)
	}
}
