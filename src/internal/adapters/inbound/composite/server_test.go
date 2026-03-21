package composite

import (
	"context"
	"errors"
	"testing"
	"time"
)

type fakeServer struct {
	runFn func(ctx context.Context) error
}

func (server fakeServer) Run(ctx context.Context) error {
	return server.runFn(ctx)
}

func TestRunReturnsErrorWhenNoServersConfigured(t *testing.T) {
	server := NewServer()

	err := server.Run(context.Background())
	if err == nil {
		t.Fatal("expected error when no inbound servers are configured")
	}
}

func TestRunStopsAllServersWhenOneFails(t *testing.T) {
	expectedErr := errors.New("boom")
	failingServer := fakeServer{runFn: func(_ context.Context) error {
		return expectedErr
	}}
	blockingServer := fakeServer{runFn: func(ctx context.Context) error {
		<-ctx.Done()
		return nil
	}}

	server := NewServer(failingServer, blockingServer)
	err := server.Run(context.Background())

	if err == nil {
		t.Fatal("expected composite server to return an error")
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected wrapped error %v, got %v", expectedErr, err)
	}
}

func TestRunReturnsNilWhenContextIsCancelled(t *testing.T) {
	blockingServer := fakeServer{runFn: func(ctx context.Context) error {
		<-ctx.Done()
		return nil
	}}

	server := NewServer(blockingServer, blockingServer)

	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	if err := server.Run(ctx); err != nil {
		t.Fatalf("expected nil error on context cancellation, got %v", err)
	}
}
