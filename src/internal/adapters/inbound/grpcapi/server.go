package grpcapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"time"

	inbound "go-prototype/internal/core/ports/inbound"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"
)

type ServerConfig struct {
	Address         string
	ShutdownTimeout time.Duration
}

type Server struct {
	logger          *slog.Logger
	serverConfig    ServerConfig
	grpcServer      *grpc.Server
	shutdownTimeout time.Duration
}

func NewServer(logger *slog.Logger, serverConfig ServerConfig, repositoryUseCase inbound.RepositoryUseCase) *Server {
	grpcHealthServer := health.NewServer()
	grpcHealthServer.SetServingStatus("", healthpb.HealthCheckResponse_SERVING)

	grpcServer := grpc.NewServer()
	healthpb.RegisterHealthServer(grpcServer, grpcHealthServer)
	registerRepositoryService(grpcServer, repositoryUseCase)
	reflection.Register(grpcServer)

	return &Server{
		logger:          logger,
		serverConfig:    serverConfig,
		grpcServer:      grpcServer,
		shutdownTimeout: serverConfig.ShutdownTimeout,
	}
}

func (server *Server) Run(ctx context.Context) error {
	listener, err := net.Listen("tcp", server.serverConfig.Address)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}
	defer func() {
		_ = listener.Close()
	}()

	errChan := make(chan error, 1)
	go func() {
		if serveErr := server.grpcServer.Serve(listener); serveErr != nil && !errors.Is(serveErr, grpc.ErrServerStopped) {
			errChan <- serveErr
		}
	}()

	select {
	case serveErr := <-errChan:
		return serveErr
	case <-ctx.Done():
		done := make(chan struct{})
		go func() {
			server.grpcServer.GracefulStop()
			close(done)
		}()

		select {
		case <-done:
			return nil
		case <-time.After(server.shutdownTimeout):
			server.logger.Warn("forcing grpc server stop after shutdown timeout", "timeout", server.shutdownTimeout)
			server.grpcServer.Stop()
			return nil
		}
	}
}
