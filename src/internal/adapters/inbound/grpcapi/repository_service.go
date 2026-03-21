package grpcapi

import (
	"context"

	repositoryv1 "go-prototype/internal/adapters/inbound/grpcapi/repositoryv1"
	inbound "go-prototype/internal/core/ports/inbound"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/structpb"
)

type repositoryService struct {
	repositoryv1.UnimplementedRepositoryServiceServer
	repositoryUseCase inbound.RepositoryUseCase
}

func registerRepositoryService(grpcServer *grpc.Server, repositoryUseCase inbound.RepositoryUseCase) {
	repositoryv1.RegisterRepositoryServiceServer(grpcServer, repositoryService{repositoryUseCase: repositoryUseCase})
}

func (service repositoryService) ListItems(ctx context.Context, _ *emptypb.Empty) (*structpb.ListValue, error) {
	items, err := service.repositoryUseCase.ListRepositoryItems(ctx)
	if err != nil {
		return nil, status.Error(codes.Internal, "repository unavailable")
	}

	values := make([]*structpb.Value, 0, len(items))
	for _, item := range items {
		value, structErr := structpb.NewValue(map[string]any{
			"id":    item.ID,
			"title": item.Title,
		})
		if structErr != nil {
			return nil, status.Error(codes.Internal, "invalid repository payload")
		}
		values = append(values, value)
	}

	return &structpb.ListValue{Values: values}, nil
}
