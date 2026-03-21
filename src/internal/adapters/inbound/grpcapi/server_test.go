package grpcapi

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	repositoryv1 "go-prototype/internal/adapters/inbound/grpcapi/repositoryv1"
	"go-prototype/internal/adapters/outbound/mockrepo"
	"go-prototype/internal/core/service"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

func TestServerRunServesHealthCheck(t *testing.T) {
	address := getFreeAddress(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repositoryService := service.NewRepositoryService(mockrepo.NewRepository())
	server := NewServer(logger, ServerConfig{
		Address:         address,
		ShutdownTimeout: 2 * time.Second,
	}, repositoryService)

	runContext, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()

	errChan := make(chan error, 1)
	go func() {
		errChan <- server.Run(runContext)
	}()

	conn := dialGRPC(t, address)
	defer func() {
		_ = conn.Close()
	}()

	healthClient := healthpb.NewHealthClient(conn)
	requestContext, cancelRequest := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelRequest()

	response, err := healthClient.Check(requestContext, &healthpb.HealthCheckRequest{})
	if err != nil {
		t.Fatalf("expected grpc health check to succeed, got error %v", err)
	}

	if response.Status != healthpb.HealthCheckResponse_SERVING {
		t.Fatalf("expected grpc health status SERVING, got %s", response.Status)
	}

	cancelRun()

	select {
	case runErr := <-errChan:
		if runErr != nil {
			t.Fatalf("expected server shutdown without error, got %v", runErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("expected grpc server to stop after context cancellation")
	}
}

func TestServerRunServesRepositoryList(t *testing.T) {
	address := getFreeAddress(t)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	repositoryService := service.NewRepositoryService(mockrepo.NewRepository())
	server := NewServer(logger, ServerConfig{
		Address:         address,
		ShutdownTimeout: 2 * time.Second,
	}, repositoryService)

	runContext, cancelRun := context.WithCancel(context.Background())
	defer cancelRun()

	errChan := make(chan error, 1)
	go func() {
		errChan <- server.Run(runContext)
	}()

	conn := dialGRPC(t, address)
	defer func() {
		_ = conn.Close()
	}()

	requestContext, cancelRequest := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancelRequest()

	client := repositoryv1.NewRepositoryServiceClient(conn)
	response, err := client.ListItems(requestContext, &emptypb.Empty{})
	if err != nil {
		t.Fatalf("expected grpc repository list to succeed, got error %v", err)
	}

	if len(response.Values) != 2 {
		t.Fatalf("expected 2 repository items, got %d", len(response.Values))
	}

	firstItem := response.Values[0].GetStructValue()
	if firstItem == nil {
		t.Fatal("expected first item to be a struct payload")
	}

	if firstItem.Fields["id"].GetStringValue() != "1" {
		t.Fatalf("expected first item id 1, got %q", firstItem.Fields["id"].GetStringValue())
	}

	cancelRun()

	select {
	case runErr := <-errChan:
		if runErr != nil {
			t.Fatalf("expected server shutdown without error, got %v", runErr)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("expected grpc server to stop after context cancellation")
	}
}

func dialGRPC(t *testing.T, address string) *grpc.ClientConn {
	t.Helper()

	dialContext, cancelDial := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelDial()

	conn, err := grpc.DialContext(
		dialContext,
		address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("expected grpc dial to succeed, got error %v", err)
	}

	return conn
}

func getFreeAddress(t *testing.T) string {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("expected free local port, got error %v", err)
	}
	defer func() {
		_ = listener.Close()
	}()

	return fmt.Sprintf("127.0.0.1:%d", listener.Addr().(*net.TCPAddr).Port)
}
