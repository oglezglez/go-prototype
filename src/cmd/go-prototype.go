package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"go-prototype/internal/adapters/inbound/composite"
	"go-prototype/internal/adapters/inbound/grpcapi"
	"go-prototype/internal/adapters/inbound/httpapi"
	"go-prototype/internal/adapters/outbound/mockrepo"
	"go-prototype/internal/adapters/outbound/mongodbrepo"
	"go-prototype/internal/adapters/outbound/postgresrepo"
	inbound "go-prototype/internal/core/ports/inbound"
	outbound "go-prototype/internal/core/ports/outbound"
	"go-prototype/internal/core/service"
	config "go-prototype/pkg"

	"github.com/spf13/viper"
)

func main() {
	viperCfg := config.GetConfig()
	logger := config.GetLogging(viperCfg)
	inboundCfg := config.GetInboundConfig(viperCfg)
	outboundCfg := config.GetOutboundConfig(viperCfg)
	greetingCfg := config.GetGreetingConfig(viperCfg)

	greetingService := service.NewGreetingService(greetingCfg.AppName, greetingCfg.Message, greetingCfg.DefaultName)
	healthService := service.NewHealthService(greetingCfg.AppName)
	repositoryAdapter, cleanupRepository, err := buildRepository(outboundCfg, viperCfg, logger)
	if err != nil {
		logger.Error("unable to build outbound adapter", "error", err)
		os.Exit(1)
	}
	defer cleanupRepository()

	repositoryService := service.NewRepositoryService(repositoryAdapter)

	server, err := buildInboundServer(inboundCfg.Adapters, viperCfg, logger, greetingService, healthService, repositoryService)
	if err != nil {
		logger.Error("unable to build inbound adapter", "error", err)
		os.Exit(1)
	}

	signalContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := server.Run(signalContext); err != nil {
		logger.Error("inbound server stopped with error", "error", err)
		os.Exit(1)
	}
}

func buildInboundServer(
	adapters []string,
	viperCfg viper.Viper,
	logger *slog.Logger,
	greetingService service.GreetingService,
	healthService service.HealthService,
	repositoryService service.RepositoryService,
) (inbound.Server, error) {
	servers := make([]inbound.Server, 0, len(adapters))
	for _, adapter := range adapters {
		switch adapter {
		case "grpc":
			grpcCfg := config.GetGRPCConfig(viperCfg)
			logger.Info("starting grpc server", "address", grpcCfg.Address())
			servers = append(servers, grpcapi.NewServer(logger, grpcapi.ServerConfig{
				Address:         grpcCfg.Address(),
				ShutdownTimeout: grpcCfg.ShutdownTimeout,
			}, repositoryService))
		case "http":
			httpCfg := config.GetHTTPConfig(viperCfg)
			oauth2Cfg := config.GetOAuth2Config(viperCfg)
			handler := httpapi.NewHandler(logger, greetingService, healthService, repositoryService, oauth2Cfg)
			logger.Info("starting http server", "address", httpCfg.Address())
			servers = append(servers, httpapi.NewServer(httpapi.ServerConfig{
				Address:         httpCfg.Address(),
				ReadTimeout:     httpCfg.ReadTimeout,
				WriteTimeout:    httpCfg.WriteTimeout,
				IdleTimeout:     httpCfg.IdleTimeout,
				ShutdownTimeout: httpCfg.ShutdownTimeout,
			}, handler))
		default:
			return nil, fmt.Errorf("unsupported inbound adapter %q", adapter)
		}
	}

	if len(servers) == 1 {
		return servers[0], nil
	}

	logger.Info("starting composite inbound server", "adapters", adapters)
	return composite.NewServer(servers...), nil
}

func buildRepository(
	outboundCfg config.OutboundConfig,
	viperCfg viper.Viper,
	logger *slog.Logger,
) (outbound.Repository, func(), error) {
	switch outboundCfg.Adapter {
	case "mongodb":
		mongoCfg := config.GetMongoConfig(viperCfg)
		logger.Info("starting outbound adapter", "adapter", "mongodb", "uri", mongoCfg.URI, "database", mongoCfg.Database, "collection", mongoCfg.Collection)

		repository, err := mongodbrepo.NewRepository(mongoCfg)
		if err != nil {
			return nil, nil, err
		}

		cleanup := func() {
			if err := repository.Close(); err != nil {
				logger.Warn("unable to close mongodb repository", "error", err)
			}
		}
		return repository, cleanup, nil
	case "postgres":
		postgresCfg := config.GetPostgresConfig(viperCfg)
		logger.Info("starting outbound adapter", "adapter", "postgres", "host", postgresCfg.Host, "port", postgresCfg.Port, "database", postgresCfg.Database)

		repository, err := postgresrepo.NewRepository(postgresCfg)
		if err != nil {
			return nil, nil, err
		}

		cleanup := func() {
			if err := repository.Close(); err != nil {
				logger.Warn("unable to close postgres repository", "error", err)
			}
		}
		return repository, cleanup, nil
	case "mock", "":
		logger.Info("starting outbound adapter", "adapter", "mock")
		return mockrepo.NewRepository(), func() {}, nil
	default:
		return nil, nil, fmt.Errorf("unsupported outbound adapter %q", outboundCfg.Adapter)
	}
}
